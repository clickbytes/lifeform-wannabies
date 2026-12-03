package chamber_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

func stepTo(t *testing.T, c *chamber.Chamber, step int) {
	t.Helper()
	for c.StepIndex() < step {
		if !c.Step() {
			t.Fatalf("Step stopped at %d before %d", c.StepIndex(), step)
		}
	}
}

func TestStepwiseRunEqualsRun(t *testing.T) {
	p := chamber.DefaultParams()
	want, err := chamber.Run(p)
	if err != nil {
		t.Fatal(err)
	}
	c, err := chamber.New(p)
	if err != nil {
		t.Fatal(err)
	}
	if c.StepIndex() != 0 || len(c.Frames()) != 1 {
		t.Fatalf("new chamber: step %d with %d frames", c.StepIndex(), len(c.Frames()))
	}
	first := c.Frames()[0]
	if first.Step != 0 || first.Free != chamber.Total || first.Ions != p.Ions || first.Shear != p.Shear ||
		first.Particles == nil || len(first.Particles) != 0 || first.Contrast != nil || first.Excess != nil {
		t.Errorf("frame 0 is not the empty bath: %+v", first)
	}
	if got := c.Summary(); got != (chamber.Summary{}) {
		t.Errorf("summary of the empty bath: %+v", got)
	}
	if c.Params() != p {
		t.Errorf("Params: got %+v, want %+v", c.Params(), p)
	}
	// Each frame is serialised when it is recorded, to show that later steps leave it alone.
	recorded := []string{}
	for {
		frame, err := json.Marshal(c.Frames()[c.StepIndex()])
		if err != nil {
			t.Fatal(err)
		}
		recorded = append(recorded, string(frame))
		// The summary at any step reads the latest frame.
		f, s := c.Frames()[c.StepIndex()], c.Summary()
		if s.EligibleA != f.EligibleA || s.EligibleB != f.EligibleB || (s.Eligible == 1) != (f.Excess != nil) ||
			s.BoundFraction != (chamber.Total-f.Free)/chamber.Total {
			t.Fatalf("step %d: summary %+v does not describe the frame", c.StepIndex(), s)
		}
		if f.Excess != nil && (s.QualifiedExcess != *f.Excess || s.QualifiedContrast != *f.Contrast || s.PassiveReference != *f.Passive) {
			t.Fatalf("step %d: summary %+v does not carry the frame's comparison", c.StepIndex(), s)
		}
		if !c.Step() {
			break
		}
	}
	if c.StepIndex() != chamber.Steps || c.Step() || c.StepIndex() != chamber.Steps || len(c.Frames()) != chamber.Steps+1 {
		t.Fatalf("the chamber did not stop at %d", chamber.Steps)
	}
	if !reflect.DeepEqual(c.Result(), want) {
		t.Error("stepping to the end differs from Run")
	}
	for i, frame := range c.Frames() {
		now, _ := json.Marshal(frame)
		if string(now) != recorded[i] {
			t.Fatalf("frame %d changed after it was recorded", i)
		}
	}
	if len(c.Schedule()) != 0 {
		t.Errorf("a reference run has schedule %v", c.Schedule())
	}
}

func TestEmptyListsMarshalAsArrays(t *testing.T) {
	p := chamber.DefaultParams()
	p.Ions = 0 // nothing ever assembles
	c, err := chamber.New(p)
	if err != nil {
		t.Fatal(err)
	}
	check := func(what string, v any, wants ...string) {
		t.Helper()
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(string(raw), want) {
				t.Errorf("%s: %s lacks %s", what, raw, want)
			}
		}
		if strings.Contains(string(raw), `"particles":null`) || strings.Contains(string(raw), `"frames":null`) ||
			strings.Contains(string(raw), `"events":null`) {
			t.Errorf("%s: a list marshals as null", what)
		}
	}
	check("new chamber", c.Result(), `"particles":[]`, `"events":[]`, `"founder_packing":[null,null]`)
	if c.Frames() == nil || c.Events() == nil || c.Schedule() == nil {
		t.Error("Frames, Events and Schedule must not be nil")
	}
	result, err := chamber.Run(p)
	if err != nil {
		t.Fatal(err)
	}
	check("empty run", result, `"particles":[]`, `"events":[]`)
}

func TestReplayWithoutScheduleEqualsRun(t *testing.T) {
	for _, p := range []chamber.Params{
		chamber.DefaultParams(),
		{Ions: 0.75, Shear: 0.65, Exchange: 0.65, Feedback: 0.85, Founders: 1, Profile: 4, Seed: 2, Cooperativity: 2},
	} {
		want, err := chamber.Run(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, schedule := range [][]chamber.ScheduleEntry{nil, {}} {
			c, err := chamber.Replay(p, schedule, chamber.Steps)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(c.Result(), want) {
				t.Errorf("%+v: Replay to the end differs from Run", p)
			}
			if len(c.Schedule()) != 0 {
				t.Errorf("%+v: replayed schedule %v, want none", p, c.Schedule())
			}
		}
		// A shorter replay is a prefix of the run.
		c, err := chamber.Replay(p, nil, 70)
		if err != nil {
			t.Fatal(err)
		}
		if c.StepIndex() != 70 || !reflect.DeepEqual(c.Frames(), want.Frames[:71]) {
			t.Errorf("%+v: Replay to step 70 is not the first 71 frames of Run", p)
		}
	}
	if _, err := chamber.Replay(chamber.DefaultParams(), nil, chamber.Steps+1); err == nil {
		t.Error("Replay accepted a step beyond the run")
	}
	if _, err := chamber.Replay(chamber.DefaultParams(), nil, -1); err == nil {
		t.Error("Replay accepted a negative step")
	}
	bad := chamber.DefaultParams()
	bad.Founders = 3
	if _, err := chamber.Replay(bad, nil, 10); err == nil || err.Error() != "founders must be 0 or 1" {
		t.Errorf("Replay with invalid inputs: %v", err)
	}
}

func TestSetConditionsMidRun(t *testing.T) {
	p := chamber.DefaultParams()
	reference, err := chamber.Run(p)
	if err != nil {
		t.Fatal(err)
	}
	c, err := chamber.New(p)
	if err != nil {
		t.Fatal(err)
	}
	const at = 60
	stepTo(t, c, at)
	if got, want := c.Conditions(), (chamber.Conditions{Ions: p.Ions, Shear: p.Shear, Exchange: p.Exchange, Feedback: p.Feedback}); got != want {
		t.Errorf("conditions before the change: got %+v, want %+v", got, want)
	}

	// A rejected change leaves the chamber as it was.
	for _, bad := range []chamber.Conditions{
		{Ions: nan(), Shear: 0.5, Exchange: 0.5, Feedback: 0.5},
		{Ions: 0.5, Shear: 1.5, Exchange: 0.5, Feedback: 0.5},
		{Ions: 0.5, Shear: 0.5, Exchange: -0.1, Feedback: 0.5},
	} {
		if err := c.SetConditions(bad); err == nil {
			t.Errorf("SetConditions accepted %+v", bad)
		}
	}
	if err := c.SetConditions(chamber.Conditions{Ions: 0.5, Shear: 0.5, Exchange: 0.5, Feedback: nan()}); err == nil ||
		err.Error() != "feedback must be a number from 0 to 1" {
		t.Errorf("SetConditions with NaN feedback: %v", err)
	}
	if len(c.Schedule()) != 0 {
		t.Fatalf("rejected changes were recorded: %v", c.Schedule())
	}

	next := chamber.Conditions{Ions: 0.30, Shear: 1.0, Exchange: 0.20, Feedback: 0.10}
	if err := c.SetConditions(next); err != nil {
		t.Fatal(err)
	}
	if c.Conditions() != next {
		t.Errorf("conditions after the change: got %+v, want %+v", c.Conditions(), next)
	}
	want := []chamber.ScheduleEntry{{Step: at, Conditions: next}}
	if !reflect.DeepEqual(c.Schedule(), want) {
		t.Fatalf("schedule: got %+v, want %+v", c.Schedule(), want)
	}
	// The change does not rewrite history, and the frame already recorded at
	// the step of the change keeps the old conditions.
	if !reflect.DeepEqual(c.Frames(), reference.Frames[:at+1]) {
		t.Error("the change altered frames recorded before it")
	}
	stepTo(t, c, chamber.Steps)
	live := c.Result()
	if !reflect.DeepEqual(live.Frames[:at+1], reference.Frames[:at+1]) {
		t.Error("frames up to the change differ from the reference")
	}
	for i := at + 1; i <= chamber.Steps; i++ {
		f := live.Frames[i]
		if f.Ions != next.Ions || f.Shear != next.Shear {
			t.Fatalf("frame %d: ions %v and shear %v, want %v and %v", i, f.Ions, f.Shear, next.Ions, next.Shear)
		}
		if reflect.DeepEqual(f, reference.Frames[i]) {
			t.Fatalf("frame %d equals the reference after the change", i)
		}
	}
	if !reflect.DeepEqual(c.Schedule(), want) {
		t.Errorf("schedule after the run: got %+v, want %+v", c.Schedule(), want)
	}
	if c.Params() != p {
		t.Error("SetConditions changed the creation inputs")
	}

	replayed, err := chamber.Replay(p, c.Schedule(), chamber.Steps)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.Result(), live) {
		t.Error("Replay with the schedule differs from the live run")
	}
	if !reflect.DeepEqual(replayed.Schedule(), want) {
		t.Errorf("replayed schedule: got %+v, want %+v", replayed.Schedule(), want)
	}
	// Replay to an intermediate step is a prefix of the live run, on either side of the change.
	for _, steps := range []int{at - 1, at, at + 1, 120} {
		part, err := chamber.Replay(p, want, steps)
		if err != nil {
			t.Fatal(err)
		}
		if part.StepIndex() != steps || !reflect.DeepEqual(part.Frames(), live.Frames[:steps+1]) {
			t.Errorf("Replay to step %d is not a prefix of the live run", steps)
		}
		if applied := len(part.Schedule()); (steps >= at) != (applied == 1) {
			t.Errorf("Replay to step %d applied %d entries", steps, applied)
		}
		// Continuing the replayed chamber reaches the same end.
		stepTo(t, part, chamber.Steps)
		if steps >= at && !reflect.DeepEqual(part.Result(), live) {
			t.Errorf("continuing from a replay to step %d differs from the live run", steps)
		}
	}
}

func TestReplayAppliesSeveralEntries(t *testing.T) {
	p := chamber.DefaultParams()
	p.Profile = 2
	a := chamber.Conditions{Ions: 1, Shear: 0.2, Exchange: 1, Feedback: 0}
	b := chamber.Conditions{Ions: 0.6, Shear: 0.9, Exchange: 0.1, Feedback: 1}
	c, err := chamber.New(p)
	if err != nil {
		t.Fatal(err)
	}
	// A change at step 0 applies from the first step. Two changes at one step: the later one decides.
	for _, change := range []struct {
		step int
		next chamber.Conditions
	}{{0, a}, {30, b}, {30, a}, {90, b}} {
		stepTo(t, c, change.step)
		if err := c.SetConditions(change.next); err != nil {
			t.Fatal(err)
		}
	}
	stepTo(t, c, chamber.Steps)
	if got := c.Frames()[1]; got.Ions != a.Ions || got.Shear != a.Shear {
		t.Errorf("frame 1 after a change at step 0: ions %v, shear %v", got.Ions, got.Shear)
	}
	// The shear pulse of the profile still overrides the live shear in its window.
	if got := c.Frames()[50].Shear; got != 1 {
		t.Errorf("shear in the pulse: got %v, want 1", got)
	}
	schedule := c.Schedule()
	if len(schedule) != 4 {
		t.Fatalf("schedule has %d entries, want 4", len(schedule))
	}
	replayed, err := chamber.Replay(p, schedule, chamber.Steps)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.Result(), c.Result()) || !reflect.DeepEqual(replayed.Schedule(), schedule) {
		t.Error("Replay with four entries differs from the live run")
	}
	// The returned schedule is a copy.
	schedule[0].Ions = 0
	if c.Schedule()[0].Ions != a.Ions {
		t.Error("Schedule exposes the chamber's own slice")
	}
	if _, err := chamber.Replay(p, []chamber.ScheduleEntry{{Step: 10, Conditions: chamber.Conditions{Ions: 2}}}, 20); err == nil {
		t.Error("Replay accepted an invalid schedule entry")
	}
	if _, err := chamber.Replay(p, []chamber.ScheduleEntry{{Step: -1, Conditions: a}}, 20); err == nil {
		t.Error("Replay accepted a negative schedule step")
	}
}
