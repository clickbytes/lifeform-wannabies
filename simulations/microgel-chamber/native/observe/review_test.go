package observe_test

// Tests added by the independent review (worker A5). Both pass. They close a
// gap that mutations of observe.go showed: turning the strict comparisons of
// the camera into non-strict ones, or sorting the exported spots by x alone,
// passed every existing test. The expected values were printed by
// observation.py (CPython 3.14) for the same particles.

import (
	"reflect"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

func reviewDisk(id int, x, y float64) chamber.Particle {
	return chamber.Particle{ID: id, X: x, Y: y, Mass: 8.0}
}

func reviewIDs(found []observe.Detection) []int {
	ids := []int{}
	for _, d := range found {
		ids = append(ids, d.ID)
	}
	return ids
}

// A reference size of 10 µm gives a radius of exactly 5 µm at mass 8, and the
// coordinates below are exact in binary, so contact is exact.
func TestReviewExactContactIsResolved(t *testing.T) {
	const size, floor = 10.0, 0.1
	for _, c := range []struct {
		name      string
		particles []chamber.Particle
		want      []int
	}{
		// Centres 10 µm apart: hypot == r1 + r2 is not an overlap.
		{"touching disks", []chamber.Particle{reviewDisk(1, 0.25, 0.5), reviewDisk(2, 0.375, 0.5)}, []int{1, 2}},
		{"disks closer by one ulp", []chamber.Particle{reviewDisk(1, 0.25, 0.5), reviewDisk(2, 0.37499999999999994, 0.5)}, []int{}},
		// The margin equals the radius: the disk lies inside the field.
		{"touching the left edge", []chamber.Particle{reviewDisk(1, 0.0625, 0.5)}, []int{1}},
		{"touching the right edge", []chamber.Particle{reviewDisk(1, 0.9375, 0.5)}, []int{1}},
		{"touching the lower edge", []chamber.Particle{reviewDisk(1, 0.5, 0.1)}, []int{1}},
		{"touching the upper edge", []chamber.Particle{reviewDisk(1, 0.5, 0.9)}, []int{1}},
		{"one ulp across the left edge", []chamber.Particle{reviewDisk(1, 0.062499999999999993, 0.5)}, []int{}},
	} {
		if got := reviewIDs(observe.ResolvedSpots(c.particles, size, floor)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: resolved %v, want %v", c.name, got, c.want)
		}
	}
	// A diameter equal to the floor is resolved.
	if got := reviewIDs(observe.ResolvedSpots([]chamber.Particle{reviewDisk(1, 0.5, 0.5)}, size, 10.0)); !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("diameter equal to the floor: resolved %v, want [1]", got)
	}
}

// Exported spots are sorted by (x_um, y_um). Two spots in one column must come
// out by y, whatever the particle order.
func TestReviewExportedSpotsBreakTiesByY(t *testing.T) {
	run := chamber.Result{
		Frames: []chamber.Frame{{Step: 0, Particles: []chamber.Particle{
			reviewDisk(1, 0.5, 0.75), reviewDisk(2, 0.5, 0.25), reviewDisk(3, 0.25, 0.5),
		}}},
		Events: []chamber.Event{},
	}
	got, err := observe.Observe(run, observe.DefaultInstrument())
	if err != nil {
		t.Fatal(err)
	}
	want := []observe.Spot{
		{XUM: 20.0, YUM: 25.0, DiameterUM: 6.5},
		{XUM: 40.0, YUM: 12.5, DiameterUM: 6.5},
		{XUM: 40.0, YUM: 37.5, DiameterUM: 6.5},
	}
	if !reflect.DeepEqual(got.Frames[0].Spots, want) {
		t.Errorf("spots %+v, want %+v", got.Frames[0].Spots, want)
	}
}
