package analysis

import (
	"math"
	"sort"
)

// Interval is a two-sided interval. OK is false when it could not be computed.
type Interval struct {
	Low  float64 `json:"low"`
	High float64 `json:"high"`
	OK   bool    `json:"ok"`
}

// Overlaps reports whether two computed intervals share a point.
func (a Interval) Overlaps(b Interval) bool {
	return a.OK && b.OK && a.Low <= b.High && b.Low <= a.High
}

// Wilson is the Wilson score interval for hits out of n at z = 1.96, the
// interval the chamber's accuracy audit uses (accuracy.py). It is not
// computed for n = 0.
func Wilson(hits, n int) Interval {
	if n <= 0 || hits < 0 || hits > n {
		return Interval{}
	}
	const z = 1.96
	p, m := float64(hits)/float64(n), float64(n)
	centre := p + z*z/(2*m)
	width := z * math.Sqrt(p*(1-p)/m+z*z/(4*m*m))
	return Interval{
		Low:  math.Max(0, (centre-width)/(1+z*z/m)),
		High: math.Min(1, (centre+width)/(1+z*z/m)),
		OK:   true,
	}
}

// logChoose is the logarithm of the binomial coefficient.
func logChoose(n, k int) float64 {
	a, _ := math.Lgamma(float64(n + 1))
	b, _ := math.Lgamma(float64(k + 1))
	c, _ := math.Lgamma(float64(n - k + 1))
	return a - b - c
}

// binomialPMF is the probability of k successes in n trials at probability p.
func binomialPMF(k, n int, p float64) float64 {
	switch {
	case k < 0 || k > n:
		return 0
	case p <= 0:
		if k == 0 {
			return 1
		}
		return 0
	case p >= 1:
		if k == n {
			return 1
		}
		return 0
	}
	return math.Exp(logChoose(n, k) + float64(k)*math.Log(p) + float64(n-k)*math.Log1p(-p))
}

// BinomialCDF is the probability of at most k successes in n trials at probability p.
func BinomialCDF(k, n int, p float64) float64 {
	if k < 0 {
		return 0
	}
	if k >= n {
		return 1
	}
	sum := 0.0
	for i := 0; i <= k; i++ {
		sum += binomialPMF(i, n, p)
	}
	return math.Min(1, sum)
}

// ClopperPearson is the exact binomial interval for hits out of n at the given
// confidence (0.95 for the protocol's sign tests). The lower limit is the
// probability at which hits or more has probability (1 − confidence)/2, and
// the upper limit the one at which hits or fewer has that probability. They
// are found by bisection, to about 1e-12.
func ClopperPearson(hits, n int, confidence float64) Interval {
	if n <= 0 || hits < 0 || hits > n || !(confidence > 0 && confidence < 1) {
		return Interval{}
	}
	alpha := (1 - confidence) / 2
	out := Interval{Low: 0, High: 1, OK: true}
	if hits > 0 {
		// P(X >= hits) rises with p.
		lo, hi := 0.0, 1.0
		for i := 0; i < 60; i++ {
			mid := (lo + hi) / 2
			if 1-BinomialCDF(hits-1, n, mid) < alpha {
				lo = mid
			} else {
				hi = mid
			}
		}
		out.Low = (lo + hi) / 2
	}
	if hits < n {
		// P(X <= hits) falls with p.
		lo, hi := 0.0, 1.0
		for i := 0; i < 60; i++ {
			mid := (lo + hi) / 2
			if BinomialCDF(hits, n, mid) > alpha {
				lo = mid
			} else {
				hi = mid
			}
		}
		out.High = (lo + hi) / 2
	}
	return out
}

// SignTest is a two-sided sign test with its exact binomial interval.
type SignTest struct {
	Positive int `json:"positive"`
	Negative int `json:"negative"`
	Ties     int `json:"ties"` // left out of the test
	// P is the two-sided probability, under equal chances, of a count at
	// least as far from half as the one seen. It is 1 with nothing to test.
	P float64 `json:"p"`
	// Share is Positive / (Positive + Negative) and Interval its 95%
	// Clopper–Pearson interval.
	Share    float64  `json:"share"`
	Interval Interval `json:"interval"`
	// ExcludesHalf is true when the interval lies wholly above or wholly below one half.
	ExcludesHalf bool `json:"excludes_half"`
}

// Sign runs the sign test on counts of positive, negative and tied units.
func Sign(positive, negative, ties int) SignTest {
	out := SignTest{Positive: positive, Negative: negative, Ties: ties, P: 1}
	n := positive + negative
	if n <= 0 || positive < 0 || negative < 0 {
		return out
	}
	low := BinomialCDF(min(positive, negative), n, 0.5)
	out.P = math.Min(1, 2*low)
	out.Share = float64(positive) / float64(n)
	out.Interval = ClopperPearson(positive, n, 0.95)
	out.ExcludesHalf = out.Interval.Low > 0.5 || out.Interval.High < 0.5
	return out
}

// HypergeometricMean is the expected number of marked items among n drawn
// without replacement from total items of which marked are marked.
func HypergeometricMean(total, marked, n int) float64 {
	if total <= 0 {
		return 0
	}
	return float64(n) * float64(marked) / float64(total)
}

// HypergeometricVariance is the variance of that number.
func HypergeometricVariance(total, marked, n int) float64 {
	if total <= 1 {
		return 0
	}
	t, k, d := float64(total), float64(marked), float64(n)
	return d * (k / t) * (1 - k/t) * (t - d) / (t - 1)
}

// source is SplitMix64, written out here so that a bootstrap seed gives the
// same resamples with every Go release.
type source struct{ state uint64 }

func (s *source) next() uint64 {
	s.state += 0x9e3779b97f4a7c15
	z := s.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// below returns a uniform integer in [0, n) without modulo bias.
func (s *source) below(n int) int {
	bound := uint64(n)
	limit := -bound % bound // 2^64 mod n
	for {
		if v := s.next(); v >= limit {
			return int(v % bound)
		}
	}
}

// Resamples is the number of bootstrap resamples the summaries use by default.
const Resamples = 10000

// bootstrap resamples units with replacement and returns the 2.5th and 97.5th
// percentiles of the statistic. The statistic receives the indices of the
// resampled units and reports false when it is undefined for them. Such
// resamples are left out. The interval is not computed for fewer than two units.
func bootstrap(units int, seed uint64, resamples int, statistic func(pick []int) (float64, bool)) Interval {
	if units < 2 || resamples < 1 {
		return Interval{}
	}
	rng := source{state: seed}
	pick := make([]int, units)
	values := make([]float64, 0, resamples)
	for r := 0; r < resamples; r++ {
		for i := range pick {
			pick[i] = rng.below(units)
		}
		if v, ok := statistic(pick); ok {
			values = append(values, v)
		}
	}
	if len(values) == 0 {
		return Interval{}
	}
	sort.Float64s(values)
	return Interval{Low: quantile(values, 0.025), High: quantile(values, 0.975), OK: true}
}

// quantile interpolates linearly between the order statistics of sorted values.
func quantile(sorted []float64, q float64) float64 {
	at := q * float64(len(sorted)-1)
	lo := int(math.Floor(at))
	hi := min(lo+1, len(sorted)-1)
	return sorted[lo] + (at-float64(lo))*(sorted[hi]-sorted[lo])
}

// Median returns the median of the values, or 0 for none.
func Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	return quantile(sorted, 0.5)
}
