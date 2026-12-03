package chamber

import (
	"errors"
	"fmt"
	"math"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/pyrand"
)

// The arithmetic in this file follows model.py expression by expression, in
// the same operation order. Where Python computes a*b + c, the product is
// wrapped in float64(...) so that no compiler may fuse it into one rounding;
// the results then do not depend on the CPU architecture.

// packingSeedMask separates the founder preparation draws from the chamber draws.
const packingSeedMask = 0x4D455348

// Chamber is a run that advances one step at a time. New records frame 0
// (the empty bath). After k calls to Step the chamber holds frames 0..k.
// Running all Steps reproduces chamber(..., record=True) in model.py.
type Chamber struct {
	params Params
	// cond holds the conditions in force for the next step. It equals the
	// creation inputs until SetConditions is called.
	cond Conditions

	rng        *pyrand.Rand
	packingRNG *pyrand.Rand

	founderPacking [2]*float64
	free           float64
	particles      []Particle
	families       [2]int
	nextID         int
	nextFamily     int
	splits         int

	frames   []Frame
	events   []Event
	schedule []ScheduleEntry
}

// validateConditions applies model.py's range test to the four continuous
// inputs, in the Python order. The test is written so that NaN fails it, as
// Python's `not 0 <= value <= 1` does; infinities fail it by range.
func validateConditions(c Conditions) error {
	for _, v := range []struct {
		name  string
		value float64
	}{{"ions", c.Ions}, {"shear", c.Shear}, {"exchange", c.Exchange}, {"feedback", c.Feedback}} {
		if !(v.value >= 0 && v.value <= 1) {
			return fmt.Errorf("%s must be a number from 0 to 1", v.name)
		}
	}
	return nil
}

func validate(p Params) error {
	if err := validateConditions(Conditions{p.Ions, p.Shear, p.Exchange, p.Feedback}); err != nil {
		return err
	}
	if p.Profile < 0 || p.Profile >= len(Profiles) {
		return errors.New("unknown chamber forcing profile")
	}
	if p.Founders != 0 && p.Founders != 1 {
		return errors.New("founders must be 0 or 1")
	}
	if p.Seed < 0 || p.Seed > 1_000_000 {
		return errors.New("seed must be an integer from 0 to 1000000")
	}
	switch p.Cooperativity {
	case 1, 2, 4, 8:
	default:
		return errors.New("recruitment exponent must be 1, 2, 4 or 8")
	}
	return nil
}

// New validates the inputs like model.py's chamber() and returns a chamber at step 0.
func New(p Params) (*Chamber, error) {
	if err := validate(p); err != nil {
		return nil, err
	}
	c := &Chamber{
		params:     p,
		cond:       Conditions{Ions: p.Ions, Shear: p.Shear, Exchange: p.Exchange, Feedback: p.Feedback},
		rng:        pyrand.New(uint64(p.Seed)),
		packingRNG: pyrand.New(uint64(p.Seed ^ packingSeedMask)),
		free:       Total,
		families:   [2]int{0, 1},
		nextID:     1,
		nextFamily: 2,
		particles:  []Particle{},
		frames:     make([]Frame, 0, Steps+1),
		events:     []Event{},
		schedule:   []ScheduleEntry{},
	}
	bridges, flow := StepConditions(0, c.cond.Ions, c.cond.Shear, p.Profile)
	c.record(0, bridges, flow)
	return c, nil
}

// Step advances one step and records its frame. It returns false, and does
// nothing, when the chamber is already at Steps.
func (c *Chamber) Step() bool {
	if c.StepIndex() >= Steps {
		return false
	}
	t := c.StepIndex() + 1
	profile := c.params.Profile
	exchange, feedback := c.cond.Exchange, c.cond.Feedback
	exponent := c.params.Cooperativity
	bridges, flow := StepConditions(t, c.cond.Ions, c.cond.Shear, profile)
	bath := 0.30 + float64(0.30*bridges)

	// Only the two original nuclei carry the imposed contrasting packing states.
	// The live families are read once, before either slot can nucleate.
	live := familySet(c.particles)
	for slot, family := range c.families {
		// The draw is consumed only when the family is absent and the pool suffices.
		if live[family] || c.free < 8 || c.rng.Random() >= 0.22*bridges {
			continue
		}
		x := 0.25 + float64(float64(slot)*0.5)
		local := WaterPacking(t, x, bath, profile)
		initial := local
		if family < 2 {
			initial = [2]float64{0.8, 0.2}[family]
			if c.params.Founders != 0 {
				// Matched common-bath preparation precedes local exposure in every
				// profile. All eight draws are always taken.
				hits := 0
				for i := 0; i < 8; i++ {
					if c.packingRNG.Random() < bath {
						hits++
					}
				}
				initial = float64(hits) / 8
			}
			v := initial
			c.founderPacking[family] = &v
		}
		c.particles = append(c.particles, Particle{
			ID: c.nextID, Family: family, Parent: nil, Generation: 0, Born: t,
			Mass: 8, Tracer: 8, Packing: initial, Passive: initial,
			CoreMass: .4, FastFounder: 7.6, FastPacking: initial, FounderQ: initial,
			Incoming: initial, Water: local, X: x, Y: c.rng.Uniform(0.25, 0.75),
		})
		c.events = append(c.events, Event{Step: t, Kind: Assembly, ID: c.nextID, Family: family})
		c.nextID++
		c.free -= 8
	}

	// All particles draw from the same unlabelled reservoir at the start of the
	// step. The count includes nuclei assembled in this step.
	gain := float64((0.3+float64(0.9*bridges))*bridges*c.free) / Total
	if share := c.free / float64(max(1, len(c.particles))); share < gain {
		gain = share
	}
	lossRate := 0.003 + float64(0.14*powInt(1-bridges, 3))

	before := familySet(c.particles)
	updated := make([]Particle, 0, len(c.particles)+2)
	for _, p := range c.particles {
		mass := p.Mass
		loss := float64(mass * lossRate)
		retained := mass - loss
		replaced := float64(retained * 0.10 * exchange)
		remaining := retained - replaced
		newMass := retained + gain
		c.free += loss - gain
		q := p.Packing
		qn := powInt(q, exponent)
		bias := qn / (qn + powInt(1-q, exponent))
		local := WaterPacking(t, p.X, bath, profile)
		incoming := float64((1-feedback)*local) + float64(feedback*bias)
		fresh := gain + replaced
		p.Incoming, p.Water, p.FreshMass = incoming, local, fresh
		updateCore(&p, remaining, fresh, local)
		p.Packing = (float64(remaining*q) + float64(fresh*incoming)) / newMass
		p.Passive = (float64(remaining*p.Passive) + float64(fresh*local)) / newMass
		p.Tracer *= remaining / mass
		p.Mass = newMass
		// Draw order: x jitter, then y jitter. The drift in x uses the old y.
		p.X = pyMod1(p.X + float64(0.010*flow*sin(2*math.Pi*p.Y)) + c.rng.Uniform(-0.006, 0.006))
		p.Y = pyMod1(p.Y + c.rng.Uniform(-0.008, 0.008))
		switch {
		case newMass < 0.7:
			c.free += newMass
			c.events = append(c.events, Event{Step: t, Kind: Dissolution, ID: p.ID, Family: p.Family})
		// The split draw is consumed only by a particle that is heavy and old enough.
		case newMass >= 6 && t-p.Born >= 8 && c.rng.Random() < 0.10*flow*pyMin(2, newMass/9):
			fraction := c.rng.Uniform(0.40, 0.60)
			angle := c.rng.Uniform(0, 2*math.Pi)
			c.events = append(c.events, Event{Step: t, Kind: Split, ID: p.ID, Family: p.Family,
				Children: []int{c.nextID, c.nextID + 1}})
			for _, half := range []struct{ part, sign float64 }{{fraction, -1}, {1 - fraction, 1}} {
				// A child inherits every field it does not override here.
				child := p
				parent := p.ID
				child.ID, child.Parent, child.Born, child.Generation = c.nextID, &parent, t, p.Generation+1
				child.Mass = newMass * half.part
				child.Tracer = p.Tracer * half.part
				child.CoreMass = p.CoreMass * half.part
				child.FastFounder = p.FastFounder * half.part
				child.FreshMass = p.FreshMass * half.part
				child.X = pyMod1(p.X + float64(half.sign*.025*cos(angle)))
				child.Y = pyMod1(p.Y + float64(half.sign*.025*sin(angle)))
				updated = append(updated, child)
				c.nextID++
			}
			c.splits++
		default:
			updated = append(updated, p)
		}
	}
	after := familySet(updated)
	for slot, family := range c.families {
		if before[family] && !after[family] {
			c.families[slot] = c.nextFamily
			c.nextFamily++
		}
	}
	c.particles = updated
	c.record(t, bridges, flow)
	return true
}

// record appends the frame for step t. The particles are copied, so later
// steps never change a recorded frame.
func (c *Chamber) record(t int, bridges, flow float64) {
	countA, countB, observed, passive := Compare(c.particles)
	var excess *float64
	a, b := c.founderPacking[0], c.founderPacking[1]
	if observed != nil && a != nil && b != nil && *a != *b {
		direction := -1.0
		if *a > *b {
			direction = 1
		}
		v := direction * (*observed - *passive)
		excess = &v
	}
	particles := make([]Particle, len(c.particles))
	copy(particles, c.particles)
	c.frames = append(c.frames, Frame{Step: t, Free: c.free, Ions: bridges, Shear: flow,
		Contrast: observed, Passive: passive, Excess: excess,
		EligibleA: countA, EligibleB: countB, Particles: particles})
}

// updateCore is model.py's update_core: the alternative passive world, whose
// protected pool turns over 25 times more slowly. p.Mass is still the mass at
// the start of the step.
func updateCore(p *Particle, remaining, fresh, bath float64) {
	mass, slow := p.Mass, p.CoreMass
	kept := pyMin(remaining, slow*(1-float64(0.04*(1-remaining/mass))))
	fastKept := remaining - kept
	p.FastFounder *= fastKept / (mass - slow)
	p.FastPacking = (float64(fastKept*p.FastPacking) + float64(fresh*bath)) / (fastKept + fresh)
	p.CoreMass = kept
}

func familySet(particles []Particle) map[int]bool {
	set := make(map[int]bool, 4)
	for i := range particles {
		set[particles[i].Family] = true
	}
	return set
}

// StepIndex is the index of the latest recorded frame, from 0 to Steps.
func (c *Chamber) StepIndex() int { return len(c.frames) - 1 }

// Params returns the inputs the chamber was created with.
func (c *Chamber) Params() Params { return c.params }

// Frames returns every recorded frame, 0..StepIndex. The caller must not modify it.
func (c *Chamber) Frames() []Frame { return c.frames[:len(c.frames):len(c.frames)] }

// Events returns every event so far, in order. The caller must not modify it.
func (c *Chamber) Events() []Event { return c.events[:len(c.events):len(c.events)] }

// FounderPacking returns the initial packing of founders A and B, nil until each assembles.
func (c *Chamber) FounderPacking() [2]*float64 {
	var out [2]*float64
	for i, v := range c.founderPacking {
		if v != nil {
			copied := *v
			out[i] = &copied
		}
	}
	return out
}

// Summary computes the model outputs from the latest frame. At StepIndex == Steps
// it equals the Python summary.
func (c *Chamber) Summary() Summary {
	f := &c.frames[len(c.frames)-1]
	s := Summary{EligibleA: f.EligibleA, EligibleB: f.EligibleB,
		BoundFraction: (Total - c.free) / Total, Splits: c.splits}
	if f.Excess != nil {
		s.Eligible = 1
		s.QualifiedExcess = *f.Excess
		s.QualifiedContrast = *f.Contrast
		s.PassiveReference = *f.Passive
	}
	return s
}

// Result returns the run recorded so far.
func (c *Chamber) Result() Result {
	return Result{Summary: c.Summary(), FounderPacking: c.FounderPacking(), Frames: c.Frames(), Events: c.Events()}
}

// SetConditions changes ions, shear, exchange and feedback for every later
// step and appends a ScheduleEntry at the current step. It validates like New.
// A chamber that never calls it stays identical to the Python reference.
func (c *Chamber) SetConditions(next Conditions) error {
	if err := validateConditions(next); err != nil {
		return err
	}
	c.cond = next
	c.schedule = append(c.schedule, ScheduleEntry{Step: c.StepIndex(), Conditions: next})
	return nil
}

// Conditions returns the ions, shear, exchange and feedback that the next step
// will use: the creation inputs, or the latest SetConditions.
func (c *Chamber) Conditions() Conditions { return c.cond }

// Schedule returns the live changes applied so far. Empty for a reference run.
func (c *Chamber) Schedule() []ScheduleEntry {
	out := make([]ScheduleEntry, len(c.schedule))
	copy(out, c.schedule)
	return out
}

// Replay rebuilds a chamber deterministically: it starts from New(p), applies
// each schedule entry once the chamber reaches that entry's Step, and stops at
// the given step index. An empty schedule and steps == Steps equals Run.
//
// Entries that share a Step apply in slice order, so the last one decides the
// conditions. Entries at the final step index are applied too: they change no
// recorded frame, but the replayed chamber then continues as the original
// would. Entries beyond the final step index are never reached and are left out.
func Replay(p Params, schedule []ScheduleEntry, steps int) (*Chamber, error) {
	if steps < 0 || steps > Steps {
		return nil, fmt.Errorf("replay step must be from 0 to %d", Steps)
	}
	for _, e := range schedule {
		if e.Step < 0 || e.Step > Steps {
			return nil, fmt.Errorf("schedule step must be from 0 to %d", Steps)
		}
		if err := validateConditions(e.Conditions); err != nil {
			return nil, err
		}
	}
	c, err := New(p)
	if err != nil {
		return nil, err
	}
	for {
		for _, e := range schedule {
			if e.Step == c.StepIndex() {
				if err := c.SetConditions(e.Conditions); err != nil {
					return nil, err
				}
			}
		}
		if c.StepIndex() >= steps {
			return c, nil
		}
		c.Step()
	}
}

// Run executes all Steps and returns the recorded run.
func Run(p Params) (Result, error) {
	c, err := New(p)
	if err != nil {
		return Result{}, err
	}
	for c.Step() {
	}
	return c.Result(), nil
}

// WaterPacking is model.py's water_packing: the packing favoured by the local water.
func WaterPacking(step int, x, bath float64, profile int) float64 {
	if profile < 3 {
		return bath
	}
	sign := 1.0
	if profile == 4 && step >= 80 {
		sign = -1
	}
	return bath + float64(sign*.25*sin(2*math.Pi*x))
}

// StepConditions is model.py's conditions(): the ions and shear in force at
// step t under the forcing profile.
func StepConditions(t int, ions, shear float64, profile int) (float64, float64) {
	if 45 <= t && t < 85 {
		switch profile {
		case 1:
			ions = 0
		case 2:
			shear = 1
		}
	}
	return ions, shear
}

// Compare is model.py's compare(): counts of eligible descendants of families A
// and B and their mean packing and passive contrasts, nil when either group is empty.
func Compare(particles []Particle) (countA, countB int, contrast, passive *float64) {
	var packing, reference [2]pySum
	var count [2]int
	for i := range particles {
		p := &particles[i]
		if p.Family >= 0 && p.Family < 2 && p.Generation >= 2 && p.Tracer <= 0.10*p.Mass {
			packing[p.Family].add(p.Packing)
			reference[p.Family].add(p.Passive)
			count[p.Family]++
		}
	}
	if count[0] == 0 || count[1] == 0 {
		return count[0], count[1], nil, nil
	}
	observed := packing[0].value()/float64(count[0]) - packing[1].value()/float64(count[1])
	base := reference[0].value()/float64(count[0]) - reference[1].value()/float64(count[1])
	return count[0], count[1], &observed, &base
}
