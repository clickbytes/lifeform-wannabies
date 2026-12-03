package pyrand_test

import (
	"math"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/internal/fixture"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/pyrand"
)

// TestMatchesCPython draws in the order the fixture records: eight random(),
// four uniform(0.40, 0.60), four uniform(-0.006, 0.006), from one generator.
func TestMatchesCPython(t *testing.T) {
	rows, err := fixture.LoadRNG()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("no generator vectors")
	}
	same := func(seed uint64, what string, i int, got, want float64) {
		t.Helper()
		if math.Float64bits(got) != math.Float64bits(want) {
			t.Errorf("seed %d %s[%d]: got %v (%#x), want %v (%#x)", seed, what, i,
				got, math.Float64bits(got), want, math.Float64bits(want))
		}
	}
	var multiword bool
	for _, row := range rows {
		multiword = multiword || row.Seed >= 1<<32
		r := pyrand.New(row.Seed)
		for i, want := range row.Random {
			same(row.Seed, "random", i, r.Random(), want)
		}
		for i, want := range row.Uniform46 {
			same(row.Seed, "uniform(0.40, 0.60)", i, r.Uniform(0.40, 0.60), want)
		}
		for i, want := range row.UniformPos {
			same(row.Seed, "uniform(-0.006, 0.006)", i, r.Uniform(-0.006, 0.006), want)
		}
	}
	if !multiword {
		t.Error("the vectors contain no seed of 2^32 or more")
	}
}
