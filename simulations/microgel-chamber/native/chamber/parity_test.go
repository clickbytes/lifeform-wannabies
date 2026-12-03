package chamber_test

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/internal/fixture"
)

// tolerance is the largest accepted float difference: absolute for values near
// zero, relative otherwise.
const tolerance = 1e-9

// diff compares a Go run with a reference run. Integers, event lists, nil-ness
// and particle order must be equal. Floats are collected so that the caller
// can both enforce the tolerance and report how close the two runs are.
type diff struct {
	errors    []string
	floats    int
	different int // floats that are not bit-identical
	maxAbs    float64
	maxAt     string
	byField   map[string]int
}

func (d *diff) errorf(format string, args ...any) {
	if len(d.errors) < 20 {
		d.errors = append(d.errors, fmt.Sprintf(format, args...))
	}
}

func (d *diff) float(where, field string, got, want float64) {
	d.floats++
	if math.Float64bits(got) == math.Float64bits(want) {
		return
	}
	d.different++
	if d.byField == nil {
		d.byField = map[string]int{}
	}
	d.byField[field]++
	abs := math.Abs(got - want)
	if abs > d.maxAbs || math.IsNaN(abs) {
		d.maxAbs, d.maxAt = abs, where+"."+field
	}
	limit := tolerance * math.Max(1, math.Abs(want))
	if !(abs <= limit) {
		d.errorf("%s.%s: got %v, want %v", where, field, got, want)
	}
}

func (d *diff) optional(where, field string, got, want *float64) {
	if (got == nil) != (want == nil) {
		d.errorf("%s.%s: got nil %t, want nil %t", where, field, got == nil, want == nil)
		return
	}
	if got != nil {
		d.float(where, field, *got, *want)
	}
}

func (d *diff) integer(where, field string, got, want int) {
	if got != want {
		d.errorf("%s.%s: got %d, want %d", where, field, got, want)
	}
}

func (d *diff) particle(where string, got, want chamber.Particle) {
	d.integer(where, "id", got.ID, want.ID)
	d.integer(where, "family", got.Family, want.Family)
	d.integer(where, "generation", got.Generation, want.Generation)
	d.integer(where, "born", got.Born, want.Born)
	if (got.Parent == nil) != (want.Parent == nil) {
		d.errorf("%s.parent: got nil %t, want nil %t", where, got.Parent == nil, want.Parent == nil)
	} else if got.Parent != nil {
		d.integer(where, "parent", *got.Parent, *want.Parent)
	}
	for _, f := range []struct {
		name      string
		got, want float64
	}{
		{"mass", got.Mass, want.Mass}, {"tracer", got.Tracer, want.Tracer},
		{"packing", got.Packing, want.Packing}, {"passive", got.Passive, want.Passive},
		{"core_mass", got.CoreMass, want.CoreMass}, {"fast_founder", got.FastFounder, want.FastFounder},
		{"fast_packing", got.FastPacking, want.FastPacking}, {"founder_q", got.FounderQ, want.FounderQ},
		{"incoming", got.Incoming, want.Incoming}, {"water", got.Water, want.Water},
		{"x", got.X, want.X}, {"y", got.Y, want.Y}, {"fresh_mass", got.FreshMass, want.FreshMass},
	} {
		d.float(where, f.name, f.got, f.want)
	}
}

func (d *diff) frames(got, want []chamber.Frame) {
	if got == nil {
		d.errorf("frames is nil")
	}
	if len(got) != len(want) {
		d.errorf("frames: got %d, want %d", len(got), len(want))
		return
	}
	for i := range want {
		g, w := got[i], want[i]
		where := fmt.Sprintf("frame[%d]", i)
		d.integer(where, "step", g.Step, w.Step)
		d.integer(where, "eligible_a", g.EligibleA, w.EligibleA)
		d.integer(where, "eligible_b", g.EligibleB, w.EligibleB)
		d.float(where, "free", g.Free, w.Free)
		d.float(where, "ions", g.Ions, w.Ions)
		d.float(where, "shear", g.Shear, w.Shear)
		d.optional(where, "contrast", g.Contrast, w.Contrast)
		d.optional(where, "frame_passive", g.Passive, w.Passive)
		d.optional(where, "excess", g.Excess, w.Excess)
		if g.Particles == nil {
			d.errorf("%s.particles is nil", where)
		}
		if len(g.Particles) != len(w.Particles) {
			d.errorf("%s.particles: got %d, want %d", where, len(g.Particles), len(w.Particles))
			continue
		}
		for j := range w.Particles {
			d.particle(fmt.Sprintf("%s.particle[%d]", where, j), g.Particles[j], w.Particles[j])
		}
	}
}

func (d *diff) result(got, want chamber.Result) {
	d.integer("summary", "eligible", got.Summary.Eligible, want.Summary.Eligible)
	d.integer("summary", "eligible_a", got.Summary.EligibleA, want.Summary.EligibleA)
	d.integer("summary", "eligible_b", got.Summary.EligibleB, want.Summary.EligibleB)
	d.integer("summary", "splits", got.Summary.Splits, want.Summary.Splits)
	d.float("summary", "qualified_excess", got.Summary.QualifiedExcess, want.Summary.QualifiedExcess)
	d.float("summary", "qualified_contrast", got.Summary.QualifiedContrast, want.Summary.QualifiedContrast)
	d.float("summary", "passive_reference", got.Summary.PassiveReference, want.Summary.PassiveReference)
	d.float("summary", "bound_fraction", got.Summary.BoundFraction, want.Summary.BoundFraction)
	for i := range want.FounderPacking {
		g, w := got.FounderPacking[i], want.FounderPacking[i]
		// The founder states are assigned or counted, never accumulated: they must be equal.
		if (g == nil) != (w == nil) || (g != nil && *g != *w) {
			d.errorf("founder_packing[%d]: got %v, want %v", i, show(g), show(w))
		}
	}
	if got.Events == nil {
		d.errorf("events is nil")
	}
	if len(got.Events) != len(want.Events) {
		d.errorf("events: got %d, want %d", len(got.Events), len(want.Events))
	} else {
		for i := range want.Events {
			if !reflect.DeepEqual(got.Events[i], want.Events[i]) {
				d.errorf("event[%d]: got %+v, want %+v", i, got.Events[i], want.Events[i])
			}
		}
	}
	d.frames(got.Frames, want.Frames)
}

func show(v *float64) string {
	if v == nil {
		return "nil"
	}
	return fmt.Sprint(*v)
}

func (d *diff) fields() string {
	names := make([]string, 0, len(d.byField))
	for name := range d.byField {
		names = append(names, name)
	}
	sort.Strings(names)
	out := ""
	for _, name := range names {
		out += fmt.Sprintf(" %s=%d", name, d.byField[name])
	}
	return out
}

// TestReferenceRuns runs every recorded Python case and compares the whole run.
func TestReferenceRuns(t *testing.T) {
	manifest, err := fixture.LoadManifest()
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.FullCases) == 0 {
		t.Fatal("the manifest names no full case")
	}
	var total diff
	for _, name := range manifest.FullCases {
		c, err := fixture.Load(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := chamber.Run(c.Inputs)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var d diff
		d.result(got, c.Run)
		for _, e := range d.errors {
			t.Errorf("%s: %s", name, e)
		}
		t.Logf("%s: %d floats, %d not bit-identical, largest absolute deviation %.3g at %s;%s",
			name, d.floats, d.different, d.maxAbs, d.maxAt, d.fields())
		total.floats += d.floats
		total.different += d.different
		if d.maxAbs > total.maxAbs {
			total.maxAbs, total.maxAt = d.maxAbs, name+" "+d.maxAt
		}
	}
	t.Logf("all cases: %d floats, %d not bit-identical, largest absolute deviation %.3g at %s",
		total.floats, total.different, total.maxAbs, total.maxAt)
}
