package chamber

import (
	"math"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/pyrand"
)

func TestPySumMatchesPython(t *testing.T) {
	// Expected values printed by CPython 3.14. A plain left-to-right loop
	// gives 0.9999999999999999, 0.0, 0.0 and 0.6000000000000001 for the first four.
	for _, c := range []struct {
		items []float64
		want  float64
	}{
		{[]float64{0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1}, 1.0},
		{[]float64{1e100, 1.0, -1e100}, 1.0},
		{[]float64{1.0, 1e100, 1.0, -1e100}, 2.0},
		{[]float64{0.1, 0.2, 0.3}, 0.6},
		{[]float64{0.3, 0.2, 0.1, 1e-17, 7.7}, 8.3},
		{[]float64{math.Copysign(0, -1)}, 0},
	} {
		var s pySum
		for _, x := range c.items {
			s.add(x)
		}
		if got := s.value(); math.Float64bits(got) != math.Float64bits(c.want) {
			t.Errorf("sum(%v): got %v, want %v", c.items, got, c.want)
		}
	}
}

func TestPyMod1MatchesPython(t *testing.T) {
	for _, c := range []struct{ x, want float64 }{
		{-1e-20, 1.0}, {-0.25, 0.75}, {1.25, 0.25}, {math.Copysign(0, -1), 0},
		{2.0, 0}, {-3.0, 0}, {0.9999999999999999, 0.9999999999999999},
	} {
		if got := pyMod1(c.x); math.Float64bits(got) != math.Float64bits(c.want) {
			t.Errorf("%v %% 1: got %v, want %v", c.x, got, c.want)
		}
	}
}

func TestPowIntIsCorrectlyRounded(t *testing.T) {
	// Spot values printed by CPython 3.14 for x**n.
	for _, c := range []struct {
		x    float64
		n    int
		want float64
	}{
		{0.3, 3, 0.026999999999999996}, {0.7, 4, 0.24009999999999995},
		{0.123456789, 8, 5.3965948844821654e-08}, {0.35, 3, 0.04287499999999999},
		{1 - 0.45, 3, 0.16637500000000005}, {0.25, 3, 0.015625}, {0.5, 8, 0.00390625},
		{0.8, 1, 0.8}, {0, 4, 0}, {1, 8, 1},
	} {
		if got := powInt(c.x, c.n); got != c.want {
			t.Errorf("%v**%d: got %v, want %v", c.x, c.n, got, c.want)
		}
	}
	// The fast path must agree with exact arithmetic everywhere.
	r := pyrand.New(20261202)
	for i := 0; i < 200000; i++ {
		x := r.Random()
		switch i % 4 {
		case 1:
			x = 1 - x/1024 // close to one, like a saturated packing
		case 2:
			x = r.Uniform(-3, 3)
		case 3:
			x /= 1 << 20
		}
		for _, n := range []int{1, 2, 3, 4, 8} {
			if got, want := powInt(x, n), powExact(x, n); math.Float64bits(got) != math.Float64bits(want) {
				t.Fatalf("%v**%d: got %v, want %v", x, n, got, want)
			}
		}
	}
	for _, x := range []float64{0x1p-200, 0x1p-150, 0x1.fffffffffffffp-140, 3e-320, 0x1p120} {
		for _, n := range []int{3, 4, 8} {
			if got, want := powInt(x, n), powExact(x, n); math.Float64bits(got) != math.Float64bits(want) {
				t.Errorf("%v**%d: got %v, want %v", x, n, got, want)
			}
		}
	}
	if !math.IsNaN(powInt(math.NaN(), 4)) || !math.IsInf(powInt(math.Inf(1), 3), 1) {
		t.Error("NaN and Inf must pass through like pow")
	}
}
