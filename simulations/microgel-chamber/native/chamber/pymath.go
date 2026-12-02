package chamber

import (
	"math"
	"math/big"
)

// Python arithmetic that Go's operators and math package do not reproduce as written.

// powInt stands for Python's x**n with a float x and a small positive int n,
// which CPython evaluates with the C library's pow(x, n). It returns the
// correctly rounded power: the float64 nearest to the exact x^n, ties to even.
//
// math.Pow is not used. For an integer exponent it multiplies rounded
// squares, and for the exponents this model uses (3, 4, 8) that differs in
// the last bit from the reference platform's pow in roughly a quarter to
// three quarters of calls. The correctly rounded power differs in about 0.2%
// of calls, and it is the same on every architecture.
func powInt(x float64, n int) float64 {
	switch {
	case n < 1 || math.IsNaN(x) || math.IsInf(x, 0):
		return math.Pow(x, float64(n))
	case n == 1 || x == 1:
		return x
	case x == 0:
		if n%2 == 1 {
			return x // keeps the sign of a zero, like pow
		}
		return 0
	case n == 2:
		return x * x // one multiplication is already correctly rounded
	}
	if a := math.Abs(x); a < 0x1p-100 || a > 0x1p100 || n > 8 {
		return powExact(x, n)
	}
	// hi+lo carries x^k to about 100 bits. math.FMA is an exact fused
	// operation on every architecture, so p plus the FMA result is the exact
	// product hi*x.
	hi, lo := x, 0.0
	for k := 1; k < n; k++ {
		// The conversion keeps p a rounded product, so no later sum can fuse with it.
		p := float64(hi * x)
		e := math.FMA(hi, x, -p) + float64(lo*x)
		hi = p + e
		lo = e - (hi - p)
	}
	if lo == 0 {
		return hi
	}
	// hi is the float64 nearest to hi+lo. It is also nearest to the exact
	// power unless hi+lo lies within the accumulated error of the midpoint
	// between two floats. That case, and a power of two where the spacing
	// changes, goes to exact arithmetic.
	a := math.Abs(hi)
	half := float64((math.Nextafter(a, math.Inf(1)) - a) / 2)
	if math.Float64bits(a)&(1<<52-1) == 0 || math.Abs(math.Abs(lo)-half) <= a*0x1p-90 {
		return powExact(x, n)
	}
	return hi
}

// powExact computes x^n exactly and rounds once. x must be finite and n positive.
func powExact(x float64, n int) float64 {
	prec := uint(53 * n)
	base := new(big.Float).SetPrec(prec).SetFloat64(x)
	power := new(big.Float).SetPrec(prec).SetFloat64(x)
	for k := 1; k < n; k++ {
		power.Mul(power, base)
	}
	f, _ := power.Float64()
	return f
}

// sin and cos are in trig.go. They can differ in the last bit from the C
// library used by the Python reference. Only particle positions, and the patch
// profiles that read them, depend on these two functions.

// pyMod1 is Python's x % 1 for floats. The result is never negative: a
// negative remainder from fmod moves up by one (and may then round to 1.0,
// as it does in Python), and a zero remainder is +0.
func pyMod1(x float64) float64 {
	m := math.Mod(x, 1)
	if m == 0 {
		return 0
	}
	if m < 0 {
		m += 1
	}
	return m
}

// pyMin is Python's min(a, b) for two floats: a unless b is smaller.
func pyMin(a, b float64) float64 {
	if b < a {
		return b
	}
	return a
}

// pySum is Python's sum() over floats (3.12 and later): the first item is
// added to the integer start 0, the rest go through Neumaier's compensated
// summation, and the compensation is applied once at the end.
type pySum struct {
	started bool
	total   float64
	c       float64
}

func (s *pySum) add(x float64) {
	if !s.started {
		s.started = true
		s.total = 0 + x
		return
	}
	t := s.total + x
	if math.Abs(s.total) >= math.Abs(x) {
		s.c += (s.total - t) + x
	} else {
		s.c += (x - t) + s.total
	}
	s.total = t
}

func (s *pySum) value() float64 {
	if s.c != 0 && !math.IsInf(s.c, 0) && !math.IsNaN(s.c) {
		return s.total + s.c
	}
	return s.total
}
