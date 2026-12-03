package chamber

import (
	"math"
	"math/rand/v2"
	"runtime"
	"testing"
)

// On the default amd64 build the standard library's sine and cosine are the
// same kernels without fused operations, so the local copies must agree bit
// for bit. Other builds fuse inside the standard functions, so the comparison
// is skipped there and fixed values are checked instead.
func TestTrigMatchesStandardLibrary(t *testing.T) {
	if runtime.GOARCH != "amd64" || math.Cos(3.7150682192789355) != -0.8400203674146156 || math.Float64bits(math.Sin(1)) != 0x3feaed548f090cee {
		t.Skip("the standard functions are fused on this build")
	}
	rng := rand.New(rand.NewPCG(1, 2))
	check := func(x float64) {
		if a, b := sin(x), math.Sin(x); math.Float64bits(a) != math.Float64bits(b) {
			t.Fatalf("sin(%v) = %v, math.Sin gives %v", x, a, b)
		}
		if a, b := cos(x), math.Cos(x); math.Float64bits(a) != math.Float64bits(b) {
			t.Fatalf("cos(%v) = %v, math.Cos gives %v", x, a, b)
		}
	}
	for _, x := range []float64{0, math.Copysign(0, -1), math.Pi / 4, math.Pi / 2, math.Pi, 3 * math.Pi / 2, 2 * math.Pi, 1e-300, 1e9, 1 << 29, -1 << 29} {
		check(x)
		check(-x)
	}
	for i := 0; i < 2_000_000; i++ {
		check(rng.Float64() * 2 * math.Pi)
	}
	for i := 0; i < 200_000; i++ {
		check((rng.Float64() - 0.5) * 1e6)
	}
}

// These values hold on every architecture.
func TestTrigFixedValues(t *testing.T) {
	cases := []struct {
		got  float64
		want uint64
	}{
		{sin(math.Pi / 2), 0x3ff0000000000000},
		{sin(1), 0x3feaed548f090cee},
		{cos(1), 0x3fe14a280fb5068c},
		{sin(2 * math.Pi * 0.25), 0x3ff0000000000000},
		{sin(2 * math.Pi * 0.75), 0xbff0000000000000},
	}
	for i, c := range cases {
		if math.Float64bits(c.got) != c.want {
			t.Errorf("case %d: got %v (%#x), want %#x", i, c.got, math.Float64bits(c.got), c.want)
		}
	}
}
