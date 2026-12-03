package network

import (
	"math"
	"sync"
	"testing"
)

// meanGelSize runs the default world with the given seed and time step and
// returns the mean size of gels (components of at least 8 blobs), averaged
// over one observation per simulated second in the second half of the run.
func meanGelSize(p Params, seconds float64) float64 {
	w, err := New(p)
	if err != nil {
		panic(err)
	}
	per := int(math.Round(1 / p.Dt))
	sum, count := 0.0, 0
	var s Snapshot
	for sec := 1; sec <= int(seconds); sec++ {
		w.Advance(per)
		if float64(sec) <= seconds/2 {
			continue
		}
		w.Fill(&s)
		blobs, gels := 0, 0
		for _, c := range components(s) {
			if len(c) >= 8 {
				blobs += len(c)
				gels++
			}
		}
		if gels > 0 {
			sum += float64(blobs) / float64(gels)
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

// Halving the time step leaves the mean gel size of the default world within
// sampling error (protocol, step 1). Eight seeds (3001-3008, outside the
// reserved ranges) run 120 s at Dt and at Dt/2. Each seed gives one value per
// step size, the time average over 60-120 s. The two sets are independent
// samples, compared with a two-sample t statistic; tolerance |t| < 4.
func TestHalvingStepLeavesMeanGelSize(t *testing.T) {
	if testing.Short() {
		t.Skip("long: 16 runs of 120 s")
	}
	const seconds = 120.0
	seeds := []uint64{3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008}
	base := DefaultParams()
	full := make([]float64, len(seeds))
	half := make([]float64, len(seeds))
	var wg sync.WaitGroup
	for k, s := range seeds {
		for h, dst := range [][]float64{full, half} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				p := base
				p.Seed = s
				if h == 1 {
					p.Dt /= 2
				}
				dst[k] = meanGelSize(p, seconds)
			}()
		}
	}
	wg.Wait()
	ma, va := meanVar(full)
	mb, vb := meanVar(half)
	se := math.Sqrt(va/float64(len(full)) + vb/float64(len(half)))
	tstat := (ma - mb) / se
	t.Logf("mean gel size over 60-120 s: Dt=%g gives %.2f ± %.2f, Dt=%g gives %.2f ± %.2f (s.e. over %d seeds); t = %.2f, tolerance |t| < 4",
		base.Dt, ma, math.Sqrt(va/float64(len(full))), base.Dt/2, mb, math.Sqrt(vb/float64(len(half))), len(seeds), tstat)
	t.Logf("  per seed, Dt: %.1f", full)
	t.Logf("  per seed, Dt/2: %.1f", half)
	if ma == 0 || mb == 0 {
		t.Fatal("no gels: the comparison is vacuous")
	}
	if math.Abs(tstat) >= 4 {
		t.Errorf("mean gel size changed with the time step: %.2f against %.2f (t = %.2f)", ma, mb, tstat)
	}
}

func meanVar(v []float64) (mean, variance float64) {
	for _, x := range v {
		mean += x
	}
	mean /= float64(len(v))
	for _, x := range v {
		variance += (x - mean) * (x - mean)
	}
	return mean, variance / float64(len(v)-1)
}
