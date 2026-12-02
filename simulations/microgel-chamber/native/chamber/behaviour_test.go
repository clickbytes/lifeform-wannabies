package chamber_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

// These three tests port tests/test_microgel_chamber.py.

func run(t *testing.T, change func(*chamber.Params)) chamber.Result {
	t.Helper()
	p := chamber.DefaultParams()
	if change != nil {
		change(&p)
	}
	result, err := chamber.Run(p)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func last(r chamber.Result) chamber.Frame { return r.Frames[len(r.Frames)-1] }

// almostEqual is unittest's assertAlmostEqual at its default seven places.
func almostEqual(a, b float64) bool { return math.Abs(a-b) < 5e-8 }

func TestPairedPhysicsTracerAndAncestry(t *testing.T) {
	trial := run(t, nil)
	control := run(t, func(p *chamber.Params) { p.Feedback = 0 })
	if !reflect.DeepEqual(trial.Events, control.Events) {
		t.Fatal("feedback changed the events")
	}
	if trial.Summary.Eligible != 1 {
		t.Errorf("trial eligible: got %d, want 1", trial.Summary.Eligible)
	}
	if control.Summary.QualifiedExcess != 0 {
		t.Errorf("control excess: got %v, want 0", control.Summary.QualifiedExcess)
	}
	if !(trial.Summary.QualifiedExcess > .2) {
		t.Errorf("trial excess: got %v, want above 0.2", trial.Summary.QualifiedExcess)
	}
	if again := run(t, nil); !reflect.DeepEqual(trial, again) {
		t.Error("two runs with the same inputs differ")
	}
	if len(trial.Frames) != chamber.Steps+1 || len(control.Frames) != chamber.Steps+1 {
		t.Fatalf("frames: got %d and %d, want %d", len(trial.Frames), len(control.Frames), chamber.Steps+1)
	}
	ancestry := map[int]int{}
	for i, frame := range trial.Frames {
		passive := control.Frames[i]
		total := frame.Free
		for _, p := range frame.Particles {
			total += p.Mass
		}
		if !almostEqual(total, 100) {
			t.Errorf("frame %d: polymer total %v, want 100", i, total)
		}
		if len(frame.Particles) != len(passive.Particles) {
			t.Fatalf("frame %d: %d particles with feedback, %d without", i, len(frame.Particles), len(passive.Particles))
		}
		for j, p := range frame.Particles {
			q := passive.Particles[j]
			if p.ID != q.ID || p.Mass != q.Mass || p.Passive != q.Packing {
				t.Errorf("frame %d particle %d: (%d, %v, %v) against the passive run's (%d, %v, %v)",
					i, j, p.ID, p.Mass, p.Passive, q.ID, q.Mass, q.Packing)
			}
			if !(0 <= p.Tracer && p.Tracer <= p.Mass) {
				t.Errorf("frame %d particle %d: tracer %v outside [0, %v]", i, p.ID, p.Tracer, p.Mass)
			}
			if !(0 <= p.Packing && p.Packing <= 1) {
				t.Errorf("frame %d particle %d: packing %v outside [0, 1]", i, p.ID, p.Packing)
			}
			ancestry[p.ID] = p.Generation
			if p.Parent != nil {
				parent, seen := ancestry[*p.Parent]
				if !seen || parent+1 != p.Generation {
					t.Errorf("frame %d particle %d: generation %d, parent %d generation %d (seen %t)",
						i, p.ID, p.Generation, *p.Parent, parent, seen)
				}
			}
		}
	}
}

func TestMissingHistoriesAndNewNuclei(t *testing.T) {
	empty := run(t, func(p *chamber.Params) { p.Ions = 0 })
	if empty.Events == nil || len(empty.Events) != 0 {
		t.Errorf("without ions: got events %v, want an empty list", empty.Events)
	}
	if last(empty).Excess != nil {
		t.Error("without ions: excess must be unavailable")
	}
	if still := run(t, func(p *chamber.Params) { p.Shear = 0 }); still.Summary.Splits != 0 {
		t.Errorf("without shear: got %d splits, want 0", still.Summary.Splits)
	}
	washed := run(t, func(p *chamber.Params) { p.Profile = 1 })
	if washed.Summary.Eligible != 0 {
		t.Errorf("ion withdrawal: eligible %d, want 0", washed.Summary.Eligible)
	}
	replaced := false
	for _, p := range last(washed).Particles {
		replaced = replaced || p.Family >= 2
	}
	if !replaced {
		t.Error("ion withdrawal: no particle of a new family at the end")
	}
	if got := washed.Frames[84].Ions; got != 0 {
		t.Errorf("ion withdrawal: ions at step 84 are %v, want 0", got)
	}
	if got, want := washed.Frames[85].Ions, chamber.DefaultParams().Ions; got != want {
		t.Errorf("ion withdrawal: ions at step 85 are %v, want %v", got, want)
	}
}

func TestCommonBathPreparationAndTiedFounders(t *testing.T) {
	var ineligible, exceeded bool
	for seed := 1; seed <= 12; seed++ {
		result := run(t, func(p *chamber.Params) { p.Founders, p.Seed = 1, seed })
		a, b := result.FounderPacking[0], result.FounderPacking[1]
		f := last(result)
		switch {
		case (a == nil) != (b == nil):
			// The Python test cannot order a number against None.
			t.Errorf("seed %d: only one founder assembled", seed)
		case a == nil || *a == *b:
			if f.Excess != nil {
				t.Errorf("seed %d: tied founders report excess %v", seed, *f.Excess)
			}
			if result.Summary.Eligible != 0 {
				t.Errorf("seed %d: tied founders are eligible", seed)
			}
		case f.Excess == nil || f.Contrast == nil || f.Passive == nil:
			t.Errorf("seed %d: founders %v and %v differ but the comparison is unavailable", seed, *a, *b)
		default:
			direction := -1.0
			if *a > *b {
				direction = 1
			}
			if want := direction * (*f.Contrast - *f.Passive); !almostEqual(*f.Excess, want) {
				t.Errorf("seed %d: excess %v, want %v", seed, *f.Excess, want)
			}
		}
		ineligible = ineligible || result.Summary.Eligible == 0
		exceeded = exceeded || result.Summary.QualifiedExcess > .2
	}
	if !ineligible {
		t.Error("no seed gave an unavailable comparison")
	}
	if !exceeded {
		t.Error("no seed exceeded 0.2")
	}
}

func TestInputValidation(t *testing.T) {
	type change = func(*chamber.Params)
	for _, c := range []struct {
		name   string
		change change
		want   string
	}{
		{"nan ions", func(p *chamber.Params) { p.Ions = math.NaN() }, "ions must be a number from 0 to 1"},
		{"infinite shear", func(p *chamber.Params) { p.Shear = math.Inf(1) }, "shear must be a number from 0 to 1"},
		{"negative infinite exchange", func(p *chamber.Params) { p.Exchange = math.Inf(-1) }, "exchange must be a number from 0 to 1"},
		{"feedback above one", func(p *chamber.Params) { p.Feedback = 1.0000001 }, "feedback must be a number from 0 to 1"},
		{"negative ions", func(p *chamber.Params) { p.Ions = -1e-9 }, "ions must be a number from 0 to 1"},
		{"first failure wins", func(p *chamber.Params) { p.Shear, p.Profile = math.NaN(), 9 }, "shear must be a number from 0 to 1"},
		{"profile", func(p *chamber.Params) { p.Profile = 5 }, "unknown chamber forcing profile"},
		{"negative profile", func(p *chamber.Params) { p.Profile = -1 }, "unknown chamber forcing profile"},
		{"founders", func(p *chamber.Params) { p.Founders = 2 }, "founders must be 0 or 1"},
		{"seed", func(p *chamber.Params) { p.Seed = 1_000_001 }, "seed must be an integer from 0 to 1000000"},
		{"negative seed", func(p *chamber.Params) { p.Seed = -1 }, "seed must be an integer from 0 to 1000000"},
		{"exponent", func(p *chamber.Params) { p.Cooperativity = 3 }, "recruitment exponent must be 1, 2, 4 or 8"},
		{"zero exponent", func(p *chamber.Params) { p.Cooperativity = 0 }, "recruitment exponent must be 1, 2, 4 or 8"},
	} {
		p := chamber.DefaultParams()
		c.change(&p)
		if _, err := chamber.Run(p); err == nil || err.Error() != c.want {
			t.Errorf("%s: got error %v, want %q", c.name, err, c.want)
		}
		if made, err := chamber.New(p); err == nil || made != nil {
			t.Errorf("%s: New returned a chamber", c.name)
		}
	}
	for _, change := range []change{
		func(p *chamber.Params) { p.Ions, p.Shear, p.Exchange, p.Feedback = 0, 0, 0, 0 },
		func(p *chamber.Params) { p.Ions, p.Shear, p.Exchange, p.Feedback = 1, 1, 1, 1 },
		func(p *chamber.Params) { p.Seed, p.Cooperativity, p.Profile = 1_000_000, 8, 4 },
		func(p *chamber.Params) { p.Seed, p.Cooperativity, p.Founders = 0, 1, 1 },
	} {
		p := chamber.DefaultParams()
		change(&p)
		if _, err := chamber.Run(p); err != nil {
			t.Errorf("%+v: %v", p, err)
		}
	}
}

func nan() float64 { return math.NaN() }
