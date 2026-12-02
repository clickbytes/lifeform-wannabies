package network

import (
	"testing"
	"time"
)

// benchWorld returns a default world after a warm-up, with a seed outside the
// reserved ranges (1-32 for the comparison, 101-108 for tuning).
func benchWorld(b *testing.B, warmSeconds float64) *World {
	b.Helper()
	p := DefaultParams()
	p.Seed = 2001
	w, err := New(p)
	if err != nil {
		b.Fatal(err)
	}
	w.Advance(int(warmSeconds / p.Dt))
	return w
}

func runBench(b *testing.B, w *World) {
	b.ReportAllocs()
	b.ResetTimer()
	start := time.Now()
	w.Advance(b.N)
	wall := time.Since(start).Seconds()
	b.StopTimer()
	p := w.Params()
	b.ReportMetric(wall*1e9/float64(b.N)/float64(p.Blobs), "ns/blob-step")
	b.ReportMetric(float64(b.N)*p.Dt/wall, "sim-s/wall-s")
	b.ReportMetric(float64(len(w.bondList)), "bonds")
}

// BenchmarkStep times one world with the default parameters early in a run
// (after 1 s of simulated time).
func BenchmarkStep(b *testing.B) { runBench(b, benchWorld(b, 1)) }

// BenchmarkStepDeveloped times it after 60 s, when most blobs sit in gels.
func BenchmarkStepDeveloped(b *testing.B) {
	if testing.Short() {
		b.Skip("long warm-up")
	}
	runBench(b, benchWorld(b, 60))
}

// BenchmarkFill times copying the state into a reused snapshot.
func BenchmarkFill(b *testing.B) {
	w := benchWorld(b, 1)
	var s Snapshot
	w.Fill(&s)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Fill(&s)
	}
}
