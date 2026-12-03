package analysis

import (
	"math"
	"testing"
)

func within(t *testing.T, what string, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance || math.IsNaN(got) {
		t.Fatalf("%s: got %v, want %v ± %v", what, got, want, tolerance)
	}
}

func TestWilson(t *testing.T) {
	// The chamber's accuracy audit reports 1 of 24 as about 0.7–20.2%.
	w := Wilson(1, 24)
	within(t, "low", w.Low, 0.007, 0.0005)
	within(t, "high", w.High, 0.202, 0.0005)
	// accuracy.py, written out for 12 of 12 and 0 of 8.
	z := 1.96
	all := Wilson(12, 12)
	near(t, "12 of 12 low", all.Low, (1+z*z/24-z*math.Sqrt(z*z/(4*144)))/(1+z*z/12))
	near(t, "12 of 12 high", all.High, 1)
	none := Wilson(0, 8)
	near(t, "0 of 8 low", none.Low, 0)
	near(t, "0 of 8 high", none.High, (z*z/16+z*math.Sqrt(z*z/(4*64)))/(1+z*z/8))
	for _, bad := range []Interval{Wilson(0, 0), Wilson(3, 2), Wilson(-1, 4)} {
		if bad.OK {
			t.Fatalf("an interval for impossible counts: %+v", bad)
		}
	}
}

func TestBinomialCDF(t *testing.T) {
	near(t, "P(X <= 1 | 10, 0.5)", BinomialCDF(1, 10, 0.5), 11.0/1024)
	near(t, "P(X <= 2 | 4, 0.25)", BinomialCDF(2, 4, 0.25), (81.0+108+54)/256)
	near(t, "below zero", BinomialCDF(-1, 5, 0.3), 0)
	near(t, "all", BinomialCDF(5, 5, 0.3), 1)
	near(t, "p = 0", BinomialCDF(0, 5, 0), 1)
	near(t, "p = 1", BinomialCDF(4, 5, 1), 0)
	within(t, "large n", BinomialCDF(500, 1000, 0.5), 0.5126125, 1e-6)
}

func TestClopperPearson(t *testing.T) {
	// Closed forms at the ends: 1 − (α/2)^(1/n).
	edge := 1 - math.Pow(0.025, 1.0/10)
	zero := ClopperPearson(0, 10, 0.95)
	within(t, "0 of 10 low", zero.Low, 0, 0)
	within(t, "0 of 10 high", zero.High, edge, 1e-9)
	full := ClopperPearson(10, 10, 0.95)
	within(t, "10 of 10 low", full.Low, 1-edge, 1e-9)
	within(t, "10 of 10 high", full.High, 1, 0)
	// Published table values.
	half := ClopperPearson(5, 10, 0.95)
	within(t, "5 of 10 low", half.Low, 0.18709, 5e-6)
	within(t, "5 of 10 high", half.High, 0.81291, 5e-6)
	eight := ClopperPearson(8, 10, 0.95)
	within(t, "8 of 10 low", eight.Low, 0.44390, 5e-6)
	within(t, "8 of 10 high", eight.High, 0.97479, 5e-6)
	// The limits are the probabilities at which the tail is α/2.
	c := ClopperPearson(17, 32, 0.95)
	within(t, "lower tail", 1-BinomialCDF(16, 32, c.Low), 0.025, 1e-9)
	within(t, "upper tail", BinomialCDF(17, 32, c.High), 0.025, 1e-9)
	// A narrower confidence gives a narrower interval.
	if n := ClopperPearson(17, 32, 0.80); n.Low <= c.Low || n.High >= c.High {
		t.Fatalf("80%% interval %+v inside 95%% interval %+v", n, c)
	}
	for _, bad := range []Interval{ClopperPearson(1, 0, 0.95), ClopperPearson(5, 4, 0.95), ClopperPearson(1, 4, 1)} {
		if bad.OK {
			t.Fatalf("an interval for impossible input: %+v", bad)
		}
	}
}

func TestSign(t *testing.T) {
	s := Sign(9, 1, 3)
	near(t, "p", s.P, 22.0/1024)
	near(t, "share", s.Share, 0.9)
	equal(t, "interval", s.Interval, ClopperPearson(9, 10, 0.95))
	if !s.ExcludesHalf || s.Ties != 3 {
		t.Fatalf("nine of ten: %+v", s)
	}
	low := Sign(1, 9, 0)
	near(t, "p is two-sided", low.P, s.P)
	if !low.ExcludesHalf || low.Interval.High >= 0.5 {
		t.Fatalf("one of ten: %+v", low)
	}
	even := Sign(5, 5, 0)
	near(t, "p of an even count", even.P, 1)
	if even.ExcludesHalf {
		t.Fatalf("five of ten: %+v", even)
	}
	// Five of five: the interval's lower limit is 0.025^(1/5) = 0.478, so it includes one half.
	if five := Sign(5, 0, 0); five.ExcludesHalf || math.Abs(five.P-2.0/32) > 1e-12 {
		t.Fatalf("five of five: %+v", five)
	}
	if six := Sign(6, 0, 0); !six.ExcludesHalf {
		t.Fatalf("six of six: %+v", six)
	}
	if none := Sign(0, 0, 4); none.P != 1 || none.Interval.OK || none.ExcludesHalf {
		t.Fatalf("only ties: %+v", none)
	}
}

func TestBootstrapIsDeterministicAndUnbiased(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	statistic := func(pick []int) (float64, bool) {
		sum := 0.0
		for _, i := range pick {
			sum += values[i]
		}
		return sum / float64(len(pick)), true
	}
	a := bootstrap(len(values), 42, 4000, statistic)
	equal(t, "repeat", bootstrap(len(values), 42, 4000, statistic), a)
	if b := bootstrap(len(values), 43, 4000, statistic); b == a {
		t.Fatal("another seed gave the same resamples")
	}
	// The standard error of the mean is sqrt(8.25 / 10) = 0.908.
	within(t, "low", a.Low, 5.5-1.96*0.908, 0.15)
	within(t, "high", a.High, 5.5+1.96*0.908, 0.15)
	if bootstrap(1, 42, 100, statistic).OK || bootstrap(5, 42, 0, statistic).OK {
		t.Fatal("an interval from one unit or no resamples")
	}
	never := func([]int) (float64, bool) { return 0, false }
	if bootstrap(5, 42, 100, never).OK {
		t.Fatal("an interval from undefined statistics")
	}

	// Every index is drawn about equally often.
	rng := source{state: 9}
	var counts [7]int
	for i := 0; i < 70000; i++ {
		counts[rng.below(7)]++
	}
	for i, c := range counts {
		if c < 9600 || c > 10400 {
			t.Fatalf("index %d drawn %d times of 70000", i, c)
		}
	}
	// SplitMix64 from state 0, the published first output.
	first := source{}
	if got := first.next(); got != 0xe220a8397b1dcdaf {
		t.Fatalf("first SplitMix64 output %#x", got)
	}
}

func TestMedianAndQuantile(t *testing.T) {
	near(t, "odd", Median([]float64{3, 1, 2}), 2)
	near(t, "even", Median([]float64{4, 1, 3, 2}), 2.5)
	near(t, "none", Median(nil), 0)
	near(t, "quantile", quantile([]float64{0, 10, 20, 30, 40}, 0.975), 39)
	near(t, "one value", quantile([]float64{7}, 0.025), 7)
	if !(Interval{Low: 0, High: 1, OK: true}).Overlaps(Interval{Low: 1, High: 2, OK: true}) {
		t.Fatal("intervals that touch overlap")
	}
	if (Interval{Low: 0, High: 1, OK: true}).Overlaps(Interval{Low: 0, High: 1}) {
		t.Fatal("a missing interval overlaps nothing")
	}
}
