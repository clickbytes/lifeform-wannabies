package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/analysis"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// MinBlobs is the protocol's smallest gel.
const MinBlobs = 8

// plan says how long a run lasts and when it is looked at.
type plan struct {
	Seconds  float64 // simulated duration
	Observe  float64 // seconds between tracker observations
	MinBlobs int     // smallest gel
	// BathNeutral makes a gel that nucleated from the bath neutral in mergers
	// (lineage.Tracker.SetBathNeutral). The default follows the protocol literally.
	BathNeutral bool
	// Trace, when set, receives the state at time zero and then every
	// TraceEvery seconds.
	Trace      func(s *network.Snapshot) error
	TraceEvery float64
}

// eventCounts counts the events of a run by kind.
type eventCounts struct {
	Assembly    int `json:"assembly"`
	Split       int `json:"split"`
	Merge       int `json:"merge"`
	Dissolution int `json:"dissolution"`
}

func countEvents(events []lineage.Event) eventCounts {
	var c eventCounts
	for _, e := range events {
		switch e.Kind {
		case lineage.Assembly:
			c.Assembly++
		case lineage.Split:
			c.Split++
		case lineage.Merge:
			c.Merge++
		case lineage.Dissolution:
			c.Dissolution++
		}
	}
	return c
}

// gelSummary describes the gels of the last observation.
type gelSummary struct {
	Gels     int    `json:"gels"`
	ByFamily [4]int `json:"by_family"` // A, B, new, mixed
	// MedianBlobs and LargestBlobs are gel sizes, and InGels the share of all
	// blobs that are in a gel.
	MedianBlobs  float64 `json:"median_blobs"`
	LargestBlobs int     `json:"largest_blobs"`
	InGels       float64 `json:"share_of_blobs_in_gels"`
	// MaxGeneration is the largest number of splits in any living lineage.
	MaxGeneration int `json:"max_generation"`
	// DilutedDescendants counts the living gels that descend from a founder,
	// through mergers too, have at least two splits in their lineage and hold
	// at most 10% founder blobs: the tuning criterion of the protocol.
	// Eligible gels are those among them without mixed ancestry.
	DilutedDescendants int `json:"diluted_founder_descendants"`
}

func summarizeGels(t *lineage.Tracker, blobs int) gelSummary {
	gels := t.Gels()
	s := gelSummary{Gels: len(gels)}
	sizes := make([]float64, len(gels))
	inGels := 0
	for i, g := range gels {
		n := len(g.Blobs)
		sizes[i] = float64(n)
		inGels += n
		s.LargestBlobs = max(s.LargestBlobs, n)
		s.MaxGeneration = max(s.MaxGeneration, g.Generation)
		if g.Family >= 0 && g.Family < len(s.ByFamily) {
			s.ByFamily[g.Family]++
		}
		founded := t.Descends(g.ID, lineage.FamilyA) || t.Descends(g.ID, lineage.FamilyB)
		if founded && g.Generation >= analysis.MinSplits && 10*analysis.FounderBlobs(g) <= n {
			s.DilutedDescendants++
		}
	}
	s.MedianBlobs = analysis.Median(sizes)
	if blobs > 0 {
		s.InGels = float64(inGels) / float64(blobs)
	}
	return s
}

// outcome holds the protocol's records for one run.
type outcome struct {
	Family     analysis.FamilyResult   `json:"family_contrast"`
	Depth      []analysis.DepthRecord  `json:"retention_by_position"`
	Partitions []analysis.Partition    `json:"partition_at_splits"`
	Sisters    []analysis.SisterRecord `json:"core_poor_sisters"`
	// Mergers counts the mergers by the families of their source gels, and
	// EligibleGenerations lists the splits in the lineage (Gel.Generation) of
	// every eligible gel at the last observation, ascending. Foreign counts
	// the founder blobs held by gels of the other founder family at that time.
	Mergers             analysis.MergerKinds `json:"mergers_by_kind"`
	EligibleGenerations []int                `json:"eligible_generations"`
	Foreign             analysis.Foreign     `json:"foreign_founder_material"`
}

// result is everything one run leaves behind.
type result struct {
	Params       network.Params
	Steps        int64
	Observations int
	Tracker      *lineage.Tracker
	Final        network.Snapshot
	Events       eventCounts
	Gels         gelSummary
	Outcome      outcome
	Wall         time.Duration
}

// stepsFor converts a duration to a whole number of time steps.
func stepsFor(seconds, dt float64) (int64, error) {
	steps := math.Round(seconds / dt)
	if !(steps >= 0) || steps > 1e15 {
		return 0, fmt.Errorf("%v s is not a usable number of %v s time steps", seconds, dt)
	}
	return int64(steps), nil
}

// simulate runs one world and observes it as the plan says. The tracker sees
// the state at time zero, then every Observe seconds, and at the end.
func simulate(p network.Params, pl plan, world factory) (*result, error) {
	if !(pl.Seconds >= 0) || math.IsInf(pl.Seconds, 0) {
		return nil, fmt.Errorf("the duration must be a number of seconds, zero or more, got %v", pl.Seconds)
	}
	if !(pl.Observe > 0) || math.IsInf(pl.Observe, 0) {
		return nil, fmt.Errorf("the observation interval must be positive, got %v", pl.Observe)
	}
	if pl.MinBlobs < 2 {
		return nil, fmt.Errorf("a gel needs at least two blobs, got a minimum of %d", pl.MinBlobs)
	}
	if pl.Trace != nil && (!(pl.TraceEvery > 0) || math.IsInf(pl.TraceEvery, 0)) {
		return nil, fmt.Errorf("the trace interval must be positive, got %v", pl.TraceEvery)
	}
	started := time.Now()
	w, err := world(p)
	if err != nil {
		return nil, err
	}
	p = w.Params()
	if !(p.Dt > 0) {
		return nil, fmt.Errorf("the world reports a time step of %v s", p.Dt)
	}
	total, err := stepsFor(pl.Seconds, p.Dt)
	if err != nil {
		return nil, err
	}
	every, _ := stepsFor(pl.Observe, p.Dt)
	every = max(every, 1)
	trace := int64(math.MaxInt64)
	if pl.Trace != nil {
		trace, _ = stepsFor(pl.TraceEvery, p.Dt)
		trace = max(trace, 1)
	}

	tracker := lineage.NewTracker(pl.MinBlobs)
	tracker.SetBathNeutral(pl.BathNeutral)
	depth := analysis.NewDepthObserver()
	sisters := analysis.NewSisterObserver(analysis.MinParentFounder)
	var snap network.Snapshot
	observe := func() {
		events := tracker.Observe(snap)
		depth.Observe(snap, tracker, events)
		sisters.Observe(snap, tracker, events)
	}

	w.Fill(&snap)
	founders := analysis.FounderPacking(snap)
	observe()
	if pl.Trace != nil {
		if err := pl.Trace(&snap); err != nil {
			return nil, err
		}
	}
	nextObserve, nextTrace := every, trace
	for done := int64(0); done < total; {
		next := min(total, nextObserve, nextTrace)
		for done < next {
			chunk := int(min(next-done, 1<<30))
			w.Advance(chunk)
			done += int64(chunk)
		}
		w.Fill(&snap)
		if done == nextObserve || done == total {
			observe()
		}
		if done == nextObserve {
			nextObserve += every
		}
		if done == nextTrace {
			if err := pl.Trace(&snap); err != nil {
				return nil, err
			}
			nextTrace += trace
		}
	}

	family := func(id int) int {
		g, _ := tracker.Gel(id)
		return g.Family
	}
	return &result{
		Params:       p,
		Steps:        total,
		Observations: tracker.Observations(),
		Tracker:      tracker,
		Final:        snap,
		Events:       countEvents(tracker.Events()),
		Gels:         summarizeGels(tracker, len(snap.Blobs)),
		Outcome: outcome{
			Family:     analysis.Family(founders, tracker),
			Depth:      depth.Records(),
			Partitions: analysis.SplitPartitions(tracker.Events(), family, analysis.MinParentFounder),
			Sisters:    sisters.Records(),

			Mergers:             analysis.CountMergers(tracker.Events(), family),
			EligibleGenerations: analysis.EligibleGenerations(tracker.Gels()),
			Foreign:             analysis.ForeignFounder(tracker.Gels()),
		},
		Wall: time.Since(started),
	}, nil
}

// gelRecord is a gel in the run document. The blob indices are left out unless asked for.
type gelRecord struct {
	ID         int     `json:"id"`
	Parents    []int   `json:"parents"`
	Family     int     `json:"family"`
	Generation int     `json:"generation"`
	Born       float64 `json:"born_s"`
	Size       int     `json:"blob_count"`
	Tight      float64 `json:"tight"`
	Founder    [2]int  `json:"founder"`
	CX         float64 `json:"cx"`
	CY         float64 `json:"cy"`
	Rg         float64 `json:"rg"`
	Eligible   bool    `json:"eligible"`
	Blobs      []int32 `json:"blobs,omitempty"`
}

// runDocument is what "network-run run" prints.
type runDocument struct {
	Params       network.Params   `json:"params"`
	Seconds      float64          `json:"seconds"`
	Observe      float64          `json:"observe_s"`
	MinBlobs     int              `json:"min_blobs"`
	BathNeutral  bool             `json:"bath_neutral"`
	Steps        int64            `json:"steps"`
	Observations int              `json:"observations"`
	EventCounts  eventCounts      `json:"event_counts"`
	GelSummary   gelSummary       `json:"gel_summary"`
	Outcome      outcome          `json:"outcome"`
	Counters     network.Counters `json:"counters"`
	Gels         []gelRecord      `json:"gels"`
	Events       []lineage.Event  `json:"events"`
	Wall         float64          `json:"wall_seconds"`
	Rate         float64          `json:"steps_per_second"`
}

func document(r *result, pl plan, withBlobs bool) runDocument {
	doc := runDocument{
		Params: r.Params, Seconds: pl.Seconds, Observe: pl.Observe, MinBlobs: pl.MinBlobs, BathNeutral: pl.BathNeutral,
		Steps: r.Steps, Observations: r.Observations,
		EventCounts: r.Events, GelSummary: r.Gels, Outcome: r.Outcome, Counters: r.Final.Counters,
		Gels: []gelRecord{}, Events: r.Tracker.Events(),
		Wall: r.Wall.Seconds(),
	}
	if doc.Events == nil {
		doc.Events = []lineage.Event{}
	}
	if doc.Wall > 0 {
		doc.Rate = float64(r.Steps) / doc.Wall
	}
	for _, g := range r.Tracker.Gels() {
		rec := gelRecord{
			ID: g.ID, Parents: g.Parents, Family: g.Family, Generation: g.Generation, Born: g.Born,
			Size: len(g.Blobs), Tight: g.Tight, Founder: g.Founder, CX: g.CX, CY: g.CY, Rg: g.Rg,
			Eligible: analysis.Eligible(g),
		}
		if withBlobs {
			rec.Blobs = g.Blobs
		}
		doc.Gels = append(doc.Gels, rec)
	}
	return doc
}

// writeSnapshot writes a snapshot as one JSON document.
func writeSnapshot(path string, s *network.Snapshot) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := writeJSON(f, s); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// traceTo returns a trace function that writes snapshot-<step>.json files
// into a directory, which it creates. The names sort in time order.
func traceTo(dir string) (func(*network.Snapshot) error, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return func(s *network.Snapshot) error {
		return writeSnapshot(filepath.Join(dir, fmt.Sprintf("snapshot-%012d.json", s.Step)), s)
	}, nil
}

func runCommand(args []string, stdout, stderr io.Writer, world factory) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	p := network.DefaultParams()
	paramFlags(fs, &p)
	pl := plan{MinBlobs: MinBlobs}
	fs.Float64Var(&pl.Seconds, "seconds", 600, "simulated duration, s")
	fs.Float64Var(&pl.Observe, "observe", 1, "seconds between observations of the gels")
	fs.IntVar(&pl.MinBlobs, "min-blobs", pl.MinBlobs, "smallest connected component that counts as a gel")
	fs.BoolVar(&pl.BathNeutral, "bath-neutral", false, "a gel nucleated from the bath does not make a merger mixed (default: it does, as the protocol reads)")
	withBlobs := fs.Bool("blobs", false, "list the blob indices of every final gel")
	snapshot := fs.String("snapshot", "", "write the final state to this JSON `file`")
	trace := fs.String("trace", "", "write the state every -trace-every seconds into this `directory`")
	fs.Float64Var(&pl.TraceEvery, "trace-every", 1, "seconds between the states written by -trace")
	if code, ok := parseFlags(fs, args); !ok {
		return code
	}
	if *trace != "" {
		write, err := traceTo(*trace)
		if err != nil {
			return fail(stderr, err)
		}
		pl.Trace = write
	}
	r, err := simulate(p, pl, world)
	if err != nil {
		return fail(stderr, err)
	}
	if *snapshot != "" {
		if err := writeSnapshot(*snapshot, &r.Final); err != nil {
			return fail(stderr, err)
		}
	}
	if err := writeJSON(stdout, document(r, pl, *withBlobs)); err != nil {
		return fail(stderr, errors.Join(errors.New("writing the result"), err))
	}
	return 0
}
