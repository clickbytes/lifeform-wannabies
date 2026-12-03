package netui

import (
	"errors"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/analysis"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// DefaultInterval is the simulated time between two lineage observations, in seconds.
const DefaultInterval = 1.0

// sliceBudget is the most wall-clock time the model computes before it hands
// a new state to the window and looks at the controls again.
const sliceBudget = 8 * time.Millisecond

// ContrastPoint is the family comparison at one observation.
type ContrastPoint struct {
	Time     float64
	Contrast analysis.Contrast
}

// EventCounts are the lineage events since the start of a run.
type EventCounts struct {
	Assemblies, Splits, Mergers, Dissolutions int
}

func (c *EventCounts) add(events []lineage.Event) {
	for _, e := range events {
		switch e.Kind {
		case lineage.Assembly:
			c.Assemblies++
		case lineage.Split:
			c.Splits++
		case lineage.Merge:
			c.Mergers++
		case lineage.Dissolution:
			c.Dissolutions++
		}
	}
}

// Observed is what the lineage side knows after its latest observation. The
// slices are replaced, never changed, so a copy of the struct stays valid.
type Observed struct {
	Version uint64 // rises with each observation
	Time    float64
	Gels    []lineage.Gel
	Events  EventCounts
	// HasEvents is false for a state without a history, where the counts
	// are not known.
	HasEvents bool
	History   []ContrastPoint
	// Founder is the tight fraction of the founder blobs of A and of B at
	// the start. HasFounder is false when it could not be measured.
	Founder    [2]float64
	HasFounder bool
}

// Status is the state of the stepping.
type Status struct {
	Live     bool // a model is attached and can advance
	Paused   bool
	Speed    float64 // requested multiple of real time
	Achieved float64 // reached multiple of real time
	HasSpeed bool
	StepCost time.Duration // wall-clock time of one time step
	HasCost  bool
	Step     int64
	Time     float64
}

// Sim owns one run of the model and its lineage tracker. The world is
// advanced on a goroutine of its own, so drawing stays smooth while the model
// computes. The window reads the state only through Sync, Observed and Status.
//
// A Sim without a world shows one fixed state: the synthetic scene or a
// snapshot read from a file.
type Sim struct {
	params   network.Params
	interval int64 // time steps between observations

	// worldMu guards world, which is not safe for concurrent use: the
	// stepping goroutine holds it for one slice, and SetConditions takes it
	// between slices.
	worldMu sync.Mutex
	world   *network.World
	back    network.Snapshot // written by the stepping side only
	nextObs int64            // step of the next observation

	// trackMu guards the tracker: Observe on the stepping side, ancestry
	// queries from the window.
	trackMu  sync.Mutex
	tracker  *lineage.Tracker
	ancestry map[int][]int      // made-up chains of the synthetic state
	fixed    network.Conditions // conditions of a fixed state

	// mu guards everything below. It is held only to swap or copy.
	mu       sync.Mutex
	shared   network.Snapshot
	version  uint64 // rises with each state handed over
	taken    uint64 // version the window last took
	observed Observed
	status   Status
	steps    int // single steps asked for while paused
	sched    Scheduler
	meter    SpeedMeter

	wake chan struct{}
	quit chan struct{}
	done chan struct{}
}

// NewSim creates a world and observes its first state. interval is the
// simulated time between lineage observations.
//
// A merger with a gel that nucleated from bath polymer keeps the family of the
// founder line, as in the protocol's comparison. Use NewSimRule to read bath
// gels as a family of their own.
func NewSim(p network.Params, interval float64) (*Sim, error) {
	return NewSimRule(p, interval, false)
}

// NewSimRule is NewSim with the choice of how a merger treats a bath gel:
// literal reads a bath gel as a family like any other, so that a merger of a
// founder's descendant with it is mixed.
func NewSimRule(p network.Params, interval float64, literal bool) (*Sim, error) {
	w, err := network.New(p)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, errors.New("the engine returned no world")
	}
	if !(p.Dt > 0) {
		return nil, errors.New("the time step must be positive")
	}
	if !(interval > 0) {
		interval = DefaultInterval
	}
	tracker := lineage.NewTracker(scene.DefaultMinBlobs)
	tracker.SetBathNeutral(!literal)
	s := &Sim{
		params:   p,
		interval: max(1, int64(math.Round(interval/p.Dt))),
		world:    w,
		tracker:  tracker,
		sched:    Scheduler{Dt: p.Dt, Budget: sliceBudget},
		wake:     make(chan struct{}, 1),
	}
	s.status = Status{Live: true, Paused: true, Speed: 1}
	first := w.Snapshot()
	s.observed.Founder, s.observed.HasFounder = analysis.FounderPacking(first), true
	s.observed.HasEvents = true
	s.observe(first)
	s.nextObs = s.interval
	w.Fill(&s.back)
	s.publish()
	return s, nil
}

// NewStatic shows one fixed state. gels may come from a tracker or from the
// synthetic generator. ancestry gives the chain of IDs for each gel, or is
// nil when no history is known.
func NewStatic(snap network.Snapshot, gels []lineage.Gel, ancestry map[int][]int) *Sim {
	s := &Sim{params: network.DefaultParams(), ancestry: ancestry, shared: snap, version: 1, fixed: snap.Conditions}
	s.params.Width, s.params.Height = snap.Width, snap.Height
	s.status = Status{Paused: true, Step: snap.Step, Time: snap.Time}
	s.observed = Observed{Version: 1, Time: snap.Time, Gels: gels}
	return s
}

// NewFromSnapshot shows a snapshot written by the headless command. The
// tracker sees the one state, so the gels have IDs and families but no history.
func NewFromSnapshot(snap network.Snapshot) *Sim {
	tracker := lineage.NewTracker(scene.DefaultMinBlobs)
	tracker.Observe(snap)
	s := NewStatic(snap, copyGels(tracker.Gels()), nil)
	s.tracker = tracker
	return s
}

// FamilyRule says in one line how a merger with a bath gel is read, or is
// empty for a state without a run.
func (s *Sim) FamilyRule() string {
	if s.world == nil || s.tracker == nil {
		return ""
	}
	if s.tracker.BathNeutral() {
		return "Families: bath gels neutral, only A with B is mixed"
	}
	return "Families: literal, a bath gel counts as a family"
}

// Params returns the inputs of the run.
func (s *Sim) Params() network.Params { return s.params }

// observe feeds one state to the tracker and stores what it reports. The
// caller must not hold mu.
func (s *Sim) observe(snap network.Snapshot) {
	s.trackMu.Lock()
	events := s.tracker.Observe(snap)
	gels := copyGels(s.tracker.Gels())
	s.trackMu.Unlock()
	point := ContrastPoint{Time: snap.Time, Contrast: analysis.FamilyContrast(gels)}

	s.mu.Lock()
	o := &s.observed
	o.Version++
	o.Time, o.Gels = snap.Time, gels
	o.Events.add(events)
	// Points are only ever added, so a reader that holds the slice from an
	// earlier call keeps a consistent view of its own length.
	o.History = append(o.History, point)
	if len(o.History) > maxHistory {
		o.History = thin(o.History)
	}
	s.mu.Unlock()
}

// maxHistory bounds the chart's memory. A longer history keeps every other point.
const maxHistory = 4096

func thin(h []ContrastPoint) []ContrastPoint {
	out := make([]ContrastPoint, 0, len(h)/2+1)
	for i := 0; i < len(h); i += 2 {
		out = append(out, h[i])
	}
	return out
}

// copyGels makes the gel records independent of the tracker's storage.
func copyGels(gels []lineage.Gel) []lineage.Gel {
	out := make([]lineage.Gel, len(gels))
	for i, g := range gels {
		g.Parents, g.Blobs = slices.Clone(g.Parents), slices.Clone(g.Blobs)
		out[i] = g
	}
	return out
}

// publish hands the state in back to the window. The caller holds worldMu or
// is the only user of the world.
func (s *Sim) publish() {
	step, t := s.world.Step(), s.world.Time()
	s.mu.Lock()
	s.back, s.shared = s.shared, s.back
	s.version++
	s.status.Step, s.status.Time = step, t
	s.mu.Unlock()
}

// advance computes n time steps, stopping at each observation on the way.
func (s *Sim) advance(n int) {
	for n > 0 {
		s.worldMu.Lock()
		k := int(min(int64(n), max(s.nextObs-s.world.Step(), 1)))
		start := time.Now()
		s.world.Advance(k)
		took := time.Since(start)
		s.world.Fill(&s.back)
		var snap network.Snapshot
		due := s.world.Step() >= s.nextObs
		if due {
			// The tracker gets a copy of its own: it may keep what it is given.
			snap = s.world.Snapshot()
			s.nextObs += s.interval
		}
		s.publish()
		s.worldMu.Unlock()

		s.mu.Lock()
		s.sched.Record(k, took)
		s.mu.Unlock()
		if due {
			s.observe(snap)
		}
		n -= k
	}
}

// AdvanceTo computes the run up to a simulated time before the window opens.
// It must not be called after Start.
func (s *Sim) AdvanceTo(seconds float64) {
	if s.world == nil {
		return
	}
	for {
		remaining := int64(math.Ceil((seconds-s.world.Time())/s.params.Dt - 1e-9))
		if remaining <= 0 {
			return
		}
		before := s.world.Step()
		s.advance(int(min(remaining, 1<<20)))
		if s.world.Step() == before {
			return // the engine does not advance
		}
	}
}

// Start begins stepping on a goroutine. It does nothing for a fixed state.
func (s *Sim) Start() {
	if s.world == nil || s.quit != nil {
		return
	}
	s.quit, s.done = make(chan struct{}), make(chan struct{})
	go s.run()
}

// Stop ends the stepping and waits for it. The state stays readable.
func (s *Sim) Stop() {
	if s.quit == nil {
		return
	}
	close(s.quit)
	<-s.done
	s.quit = nil
}

func (s *Sim) run() {
	defer close(s.done)
	last := time.Now()
	for {
		select {
		case <-s.quit:
			return
		default:
		}
		now := time.Now()
		s.mu.Lock()
		n := s.steps
		s.steps = 0
		paused := s.status.Paused
		if paused {
			s.sched.Rest()
			s.meter.Reset()
			s.status.HasSpeed = false
		} else {
			n += s.sched.Plan(s.status.Speed, now.Sub(last))
		}
		s.mu.Unlock()
		last = now

		if n == 0 {
			if paused {
				select {
				case <-s.quit:
					return
				case <-s.wake:
				}
				last = time.Now()
			} else {
				time.Sleep(time.Millisecond)
			}
			continue
		}
		s.advance(n)

		s.mu.Lock()
		if !paused {
			s.meter.Add(time.Now(), s.status.Time)
			s.status.Achieved, s.status.HasSpeed = s.meter.Speed()
		}
		s.status.StepCost, s.status.HasCost = s.sched.Cost()
		s.mu.Unlock()
	}
}

func (s *Sim) nudge() {
	if s.wake == nil {
		return
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// SetPaused pauses or resumes the stepping.
func (s *Sim) SetPaused(paused bool) {
	s.mu.Lock()
	s.status.Paused = paused || s.world == nil
	s.mu.Unlock()
	s.nudge()
}

// SetSpeed sets the requested speed as a multiple of real time.
func (s *Sim) SetSpeed(speed float64) {
	s.mu.Lock()
	s.status.Speed = speed
	s.mu.Unlock()
}

// StepOnce asks for a number of time steps while paused.
func (s *Sim) StepOnce(steps int) {
	s.mu.Lock()
	if s.status.Paused && s.world != nil {
		s.steps += steps
	}
	s.mu.Unlock()
	s.nudge()
}

// ErrStatic is returned when a control is used on a fixed state.
var ErrStatic = errors.New("this is a fixed state: no model is attached")

// SetConditions changes ions, shear rate and feedback for all later steps.
func (s *Sim) SetConditions(c network.Conditions) error {
	if s.world == nil {
		return ErrStatic
	}
	s.worldMu.Lock()
	defer s.worldMu.Unlock()
	return s.world.SetConditions(c)
}

// Conditions returns the conditions in force for the next step.
func (s *Sim) Conditions() network.Conditions {
	if s.world == nil {
		return s.fixed
	}
	s.worldMu.Lock()
	defer s.worldMu.Unlock()
	return s.world.Conditions()
}

// Sync brings the window's copy of the state up to date by swapping buffers
// and reports whether it changed. front belongs to the caller between calls.
func (s *Sim) Sync(front *network.Snapshot) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.taken == s.version {
		return false
	}
	*front, s.shared = s.shared, *front
	s.taken = s.version
	if s.world == nil {
		// A fixed state is handed over once and kept by the window.
		s.shared = network.Snapshot{}
	}
	return true
}

// Observed returns what the lineage side knows.
func (s *Sim) Observed() Observed {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.observed
}

// Status returns the state of the stepping.
func (s *Sim) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// Ancestry returns the chain of gel IDs from the earliest ancestor to id, or
// nil when no history is known.
func (s *Sim) Ancestry(id int) []int {
	if s.ancestry != nil {
		return s.ancestry[id]
	}
	if s.tracker == nil {
		return nil
	}
	s.trackMu.Lock()
	defer s.trackMu.Unlock()
	return slices.Clone(s.tracker.Ancestry(id))
}

// Gel returns the latest record of a gel, living or gone.
func (s *Sim) Gel(id int) (lineage.Gel, bool) {
	for _, g := range s.Observed().Gels {
		if g.ID == id {
			return g, true
		}
	}
	if s.tracker == nil {
		return lineage.Gel{}, false
	}
	s.trackMu.Lock()
	defer s.trackMu.Unlock()
	g, ok := s.tracker.Gel(id)
	if ok {
		g.Parents, g.Blobs = slices.Clone(g.Parents), slices.Clone(g.Blobs)
	}
	return g, ok
}
