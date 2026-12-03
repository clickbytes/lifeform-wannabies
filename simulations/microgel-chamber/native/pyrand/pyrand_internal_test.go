package pyrand

import "testing"

// Values printed by CPython 3.14: random.Random(seed).random(). They keep this
// package testable when the shared fixture package cannot be built.
func TestKnownFirstDraws(t *testing.T) {
	for _, c := range []struct {
		seed uint64
		want [2]float64
	}{
		{0, [2]float64{0.8444218515250481, 0.7579544029403025}},
		{1, [2]float64{0.13436424411240122, 0.8474337369372327}},
		{7, [2]float64{0.32383276483316237, 0.15084917392450192}},
	} {
		r := New(c.seed)
		for i, want := range c.want {
			if got := r.Random(); got != want {
				t.Errorf("seed %d draw %d: got %v, want %v", c.seed, i, got, want)
			}
		}
	}
}

func TestKeyWords(t *testing.T) {
	// A seed of exactly 2^32 has a zero low word and must still use two words.
	a, b := New(1<<32), New(0)
	if a.Random() == b.Random() {
		t.Fatal("seed 2^32 produced the sequence of seed 0")
	}
}

func TestCloneIsIndependent(t *testing.T) {
	r := New(7)
	for i := 0; i < 700; i++ { // cross one state regeneration
		r.Random()
	}
	c := r.Clone()
	want := []float64{r.Random(), r.Random(), r.Uniform(-1, 3)}
	got := []float64{c.Random(), c.Random(), c.Uniform(-1, 3)}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("clone draw %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestRandomRange(t *testing.T) {
	r := New(123456789)
	for i := 0; i < 5000; i++ {
		if v := r.Random(); v < 0 || v >= 1 {
			t.Fatalf("draw %d out of [0, 1): %v", i, v)
		}
	}
}
