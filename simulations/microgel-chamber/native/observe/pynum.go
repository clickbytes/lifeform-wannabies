package observe

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// pySum accumulates floats like CPython's built-in sum() since 3.12: Neumaier
// compensation, with the correction added once at the end.
type pySum struct {
	hi, lo float64
}

func (s *pySum) add(x float64) {
	t := s.hi + x
	if math.Abs(s.hi) >= math.Abs(x) {
		s.lo += (s.hi - t) + x
	} else {
		s.lo += (x - t) + s.hi
	}
	s.hi = t
}

func (s *pySum) value() float64 {
	// CPython skips a zero correction to keep the sign of a negative zero, and
	// a non-finite one so an overflowed sum does not turn into NaN.
	if s.lo != 0 && !math.IsInf(s.lo, 0) && !math.IsNaN(s.lo) {
		return s.hi + s.lo
	}
	return s.hi
}

// pyMean is statistics.mean for floats: the exact rational sum divided by the
// count, rounded once to the nearest float64. The caller passes at least one value.
func pyMean(values []float64) float64 {
	const mantissaBits = 53
	type term struct {
		mantissa int64
		exponent int
	}
	terms := make([]term, 0, len(values))
	lowest := 0
	special, hasSpecial := 0.0, false
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			// statistics._sum adds non-finite values as floats and returns that total.
			special += v
			hasSpecial = true
			continue
		}
		if v == 0 {
			continue
		}
		fraction, exponent := math.Frexp(v)
		t := term{int64(math.Ldexp(fraction, mantissaBits)), exponent - mantissaBits}
		if len(terms) == 0 || t.exponent < lowest {
			lowest = t.exponent
		}
		terms = append(terms, t)
	}
	if hasSpecial {
		return special / float64(len(values))
	}
	numerator := new(big.Int)
	shifted := new(big.Int)
	for _, t := range terms {
		shifted.SetInt64(t.mantissa)
		shifted.Lsh(shifted, uint(t.exponent-lowest))
		numerator.Add(numerator, shifted)
	}
	denominator := big.NewInt(int64(len(values)))
	if lowest >= 0 {
		numerator.Lsh(numerator, uint(lowest))
	} else {
		denominator.Lsh(denominator, uint(-lowest))
	}
	mean, _ := new(big.Rat).SetFrac(numerator, denominator).Float64()
	return mean
}

// pyRepr formats a float like Python's repr: the shortest digits that round
// trip, fixed notation for exponents from -4 to 15, and a trailing ".0" on
// whole numbers.
func pyRepr(v float64) string {
	switch {
	case math.IsNaN(v):
		return "nan"
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	}
	if a := math.Abs(v); a != 0 && (a < 1e-4 || a >= 1e16) {
		return strconv.FormatFloat(v, 'e', -1, 64)
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}
