package network

import (
	"math"
	refl "reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Bookkeeping, determinism, preparation and validation. Seeds are 1100 and
// above: 1-32 are reserved for the comparison and 101-108 for tuning.

// checkInvariants verifies the internal state of a world against itself and
// against its counters. initialBonds and initialBonded are the number of
// bonds and of bonded blobs at time zero.
func checkInvariants(t *testing.T, w *World, initialBonds, initialBonded int) {
	t.Helper()
	val := w.val
	now := w.Time()
	degree := make([]int, w.n)
	seen := make(map[pair]bool, len(w.bondList))
	for _, b := range w.bondList {
		if b.a >= b.b {
			t.Fatalf("bond %v: lower index must come first", b)
		}
		if seen[b] {
			t.Fatalf("bond %v listed twice", b)
		}
		seen[b] = true
		if !w.bonded(b.a, b.b) || !w.bonded(b.b, b.a) {
			t.Fatalf("bond %v missing from the partner slots", b)
		}
		degree[b.a]++
		degree[b.b]++
	}
	bonded := 0
	for i := 0; i < w.n; i++ {
		nb := int(w.nb[i])
		if nb > val || nb < 0 {
			t.Fatalf("blob %d holds %d bonds, valence %d", i, nb, val)
		}
		if nb != degree[i] {
			t.Fatalf("blob %d: %d partner slots, %d bonds in the list", i, nb, degree[i])
		}
		for s := 0; s < nb; s++ {
			j := w.adj[i*val+s]
			if j == int32(i) {
				t.Fatalf("blob %d bonded to itself", i)
			}
			for r := s + 1; r < nb; r++ {
				if w.adj[i*val+r] == j {
					t.Fatalf("blob %d bonded twice to %d", i, j)
				}
			}
		}
		if nb > 0 {
			bonded++
			if w.joined[i] < 0 || w.joined[i] > now+1e-12 {
				t.Fatalf("bonded blob %d has Joined %v at time %v", i, w.joined[i], now)
			}
		} else if w.tight[i] || w.joined[i] != -1 {
			t.Fatalf("unbound blob %d: tight %v, Joined %v; want loose and -1", i, w.tight[i], w.joined[i])
		}
		wantR, wantM, wantA := w.radL, w.mobL, w.ampL
		if w.tight[i] {
			wantR, wantM, wantA = w.radT, w.mobT, w.ampT
		}
		if w.rad[i] != wantR || w.mob[i] != wantM || w.amp[i] != wantA {
			t.Fatalf("blob %d: radius, mobility or noise does not match its packing state", i)
		}
		if !(w.x[i] >= 0 && w.x[i] < w.p.Width && w.y[i] >= 0 && w.y[i] <= w.p.Height) {
			t.Fatalf("blob %d outside the field: (%v, %v)", i, w.x[i], w.y[i])
		}
		if w.origin[i] < OriginBath || w.origin[i] > OriginB {
			t.Fatalf("blob %d has origin %d", i, w.origin[i])
		}
	}
	c := w.counters
	if got, want := c.BondsFormed-c.BondsRuptured, int64(len(w.bondList)-initialBonds); got != want {
		t.Fatalf("BondsFormed - BondsRuptured = %d, but the bond count changed by %d", got, want)
	}
	if got, want := c.Recruited-c.Released, int64(bonded-initialBonded); got != want {
		t.Fatalf("Recruited - Released = %d, but the number of bonded blobs changed by %d", got, want)
	}
	if c.RecruitedTight > c.Recruited || c.RecruitedTight < 0 {
		t.Fatalf("RecruitedTight %d out of range (Recruited %d)", c.RecruitedTight, c.Recruited)
	}
}

// After a long developed run with ion withdrawal and return, the number of
// blobs is unchanged, every bond is recorded at both ends, no blob exceeds the
// valence, and the counters agree with the bond and bonded-blob counts.
func TestBookkeepingAfterLongRun(t *testing.T) {
	p := DefaultParams()
	p.Seed = 1101
	p.Feedback = 0.85
	w, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	initialBonds := len(w.bondList)
	initialBonded := 2 * p.FounderBlobs
	checkInvariants(t, w, initialBonds, initialBonded)
	seconds := 60.0
	if testing.Short() {
		seconds = 10
	}
	phase := int(seconds / 3 / p.Dt)
	w.Advance(phase)
	checkInvariants(t, w, initialBonds, initialBonded)
	formedBefore := w.counters.BondsFormed
	if err := w.SetConditions(Conditions{Ions: 0, ShearRate: 2 * p.ShearRate, Feedback: 0.85}); err != nil {
		t.Fatal(err)
	}
	w.Advance(phase)
	checkInvariants(t, w, initialBonds, initialBonded)
	if w.counters.BondsFormed != formedBefore {
		t.Errorf("bonds formed without ions: %d", w.counters.BondsFormed-formedBefore)
	}
	if err := w.SetConditions(Conditions{Ions: p.Ions, ShearRate: p.ShearRate, Feedback: 0.85}); err != nil {
		t.Fatal(err)
	}
	w.Advance(phase)
	checkInvariants(t, w, initialBonds, initialBonded)
	s := w.Snapshot()
	if len(s.Blobs) != p.Blobs {
		t.Fatalf("snapshot holds %d blobs, want %d", len(s.Blobs), p.Blobs)
	}
	var origins [3]int
	for _, b := range s.Blobs {
		origins[b.Origin+1]++
	}
	if origins[1] != p.FounderBlobs || origins[2] != p.FounderBlobs {
		t.Errorf("origin labels changed: %d A and %d B blobs, want %d each", origins[1], origins[2], p.FounderBlobs)
	}
	c := w.counters
	t.Logf("after %.0f s: %d bonds, formed %d, ruptured %d, recruited %d (%d tight), released %d",
		w.Time(), len(w.bondList), c.BondsFormed, c.BondsRuptured, c.Recruited, c.RecruitedTight, c.Released)
	if c.BondsRuptured == 0 || c.Released == 0 || c.Recruited == 0 {
		t.Errorf("the run exercised too little: %+v", c)
	}
}

// One seed gives one trajectory; another seed gives another.
func TestSameSeedSameTrajectory(t *testing.T) {
	p := DefaultParams()
	p.Seed = 1102
	steps := int(2 / p.Dt)
	run := func(seed uint64) Snapshot {
		q := p
		q.Seed = seed
		w, err := New(q)
		if err != nil {
			t.Fatal(err)
		}
		w.Advance(steps)
		return w.Snapshot()
	}
	a, b, c := run(1102), run(1102), run(1103)
	if !refl.DeepEqual(a, b) {
		t.Fatal("two runs of the same seed differ")
	}
	if refl.DeepEqual(a.Blobs, c.Blobs) {
		t.Fatal("runs of different seeds are identical")
	}
	if a.Counters.BondsFormed == 0 {
		t.Fatal("no bond formed: the comparison is vacuous")
	}
}

// Worlds share no state: worlds stepped concurrently on separate goroutines
// give the same snapshots as worlds stepped one after another.
func TestWorldsAreIndependent(t *testing.T) {
	p := DefaultParams()
	steps := int(1 / p.Dt)
	seeds := []uint64{1104, 1105, 1106, 1107}
	serial := make([]Snapshot, len(seeds))
	for k, s := range seeds {
		q := p
		q.Seed = s
		w, _ := New(q)
		w.Advance(steps)
		serial[k] = w.Snapshot()
	}
	parallel := make([]Snapshot, len(seeds))
	var wg sync.WaitGroup
	for k, s := range seeds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q := p
			q.Seed = s
			w, _ := New(q)
			w.Advance(steps)
			parallel[k] = w.Snapshot()
		}()
	}
	wg.Wait()
	for k := range seeds {
		if !refl.DeepEqual(serial[k], parallel[k]) {
			t.Errorf("seed %d: concurrent run differs from serial run", seeds[k])
		}
	}
}

// SetConditions rejects bad input and then changes nothing, and a valid
// change affects only the steps after it.
func TestSetConditions(t *testing.T) {
	p := DefaultParams()
	p.Seed = 1108
	ref, _ := New(p)
	w, _ := New(p)
	half := int(0.5 / p.Dt)
	ref.Advance(half)
	w.Advance(half)
	before := w.Conditions()
	nan, inf := math.NaN(), math.Inf(1)
	for _, c := range []Conditions{
		{Ions: nan, ShearRate: 1, Feedback: 0}, {Ions: 1.5, ShearRate: 1, Feedback: 0}, {Ions: -0.1, ShearRate: 1, Feedback: 0},
		{Ions: 0.5, ShearRate: -1, Feedback: 0}, {Ions: 0.5, ShearRate: inf, Feedback: 0}, {Ions: 0.5, ShearRate: nan, Feedback: 0},
		{Ions: 0.5, ShearRate: 1, Feedback: 1.01}, {Ions: 0.5, ShearRate: 1, Feedback: -inf}, {Ions: 0.5, ShearRate: 1, Feedback: nan},
	} {
		if err := w.SetConditions(c); err == nil {
			t.Errorf("SetConditions(%+v) accepted", c)
		}
		if got := w.Conditions(); got != before {
			t.Fatalf("rejected SetConditions(%+v) changed the conditions to %+v", c, got)
		}
	}
	ref.Advance(half)
	w.Advance(half)
	if !refl.DeepEqual(ref.Snapshot(), w.Snapshot()) {
		t.Fatal("rejected inputs changed the trajectory")
	}

	// A valid change: same state at the moment of the change, different after.
	next := Conditions{Ions: 0.2, ShearRate: 0, Feedback: 0.3}
	if err := w.SetConditions(next); err != nil {
		t.Fatal(err)
	}
	if w.Conditions() != next {
		t.Fatalf("Conditions() = %+v, want %+v", w.Conditions(), next)
	}
	a, b := ref.Snapshot(), w.Snapshot()
	b.Conditions = a.Conditions
	if !refl.DeepEqual(a, b) {
		t.Fatal("SetConditions changed the state before any step")
	}
	ref.Advance(half)
	w.Advance(half)
	if refl.DeepEqual(ref.Snapshot().Blobs, w.Snapshot().Blobs) {
		t.Fatal("a change of conditions had no effect on later steps")
	}
	if s := w.Snapshot(); s.Conditions != next {
		t.Fatalf("snapshot conditions %+v, want %+v", s.Conditions, next)
	}
}

// Fill writes the same state as Snapshot, into reused slices, without allocating.
func TestFillAgreesWithSnapshot(t *testing.T) {
	p := DefaultParams()
	p.Seed = 1109
	w, _ := New(p)
	w.Advance(int(1 / p.Dt))
	// Start from a snapshot holding stale, longer slices.
	dst := Snapshot{Blobs: make([]Blob, p.Blobs+50), Bonds: make([]Bond, 4*p.Blobs)}
	for i := range dst.Bonds {
		dst.Bonds[i] = Bond{A: -1, B: -1, Tension: 99}
	}
	w.Fill(&dst)
	snap := w.Snapshot()
	if !refl.DeepEqual(dst, snap) {
		t.Fatal("Fill and Snapshot disagree")
	}
	if len(snap.Bonds) != len(w.bondList) || len(snap.Blobs) != p.Blobs {
		t.Fatalf("snapshot holds %d bonds and %d blobs, want %d and %d", len(snap.Bonds), len(snap.Blobs), len(w.bondList), p.Blobs)
	}
	for k, b := range snap.Bonds {
		if b.A >= b.B || (k > 0 && snap.Bonds[k-1].A > b.A) {
			t.Fatalf("bond %d (%d, %d) out of order", k, b.A, b.B)
		}
		if int(snap.Blobs[b.A].Bonds) == 0 || int(snap.Blobs[b.B].Bonds) == 0 {
			t.Fatalf("bond %d joins a blob that holds no bond", k)
		}
	}
	if allocs := testing.AllocsPerRun(20, func() { w.Fill(&dst) }); allocs != 0 {
		t.Errorf("Fill allocates %v times per call", allocs)
	}
	if allocs := testing.AllocsPerRun(5, func() { w.Advance(50) }); allocs != 0 {
		t.Errorf("Advance allocates %v times per call in steady state", allocs)
	}
}

// components returns the connected components of the bond graph of a snapshot.
func components(s Snapshot) [][]int32 {
	parent := make([]int32, len(s.Blobs))
	for i := range parent {
		parent[i] = int32(i)
	}
	var find func(int32) int32
	find = func(i int32) int32 {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for _, b := range s.Bonds {
		ra, rb := find(b.A), find(b.B)
		if ra != rb {
			parent[max(ra, rb)] = min(ra, rb)
		}
	}
	groups := map[int32][]int32{}
	for i := range s.Blobs {
		r := find(int32(i))
		groups[r] = append(groups[r], int32(i))
	}
	out := make([][]int32, 0, len(groups))
	for _, g := range groups {
		out = append(out, g)
	}
	slices.SortFunc(out, func(a, b []int32) int { return int(a[0] - b[0]) })
	return out
}

// At time zero: founder A holds exactly 80% tight blobs and B 20%, each
// founder is one connected component of bonded blobs near its centre, no bond
// joins a founder to anything else, and every bath blob is unbound, loose and
// clear of the founders.
func TestFounderPreparation(t *testing.T) {
	for _, nf := range []int{60, 45, 20} {
		p := DefaultParams()
		p.FounderBlobs = nf
		p.Seed = 1110
		w, err := New(p)
		if err != nil {
			t.Fatal(err)
		}
		checkInvariants(t, w, len(w.bondList), 2*nf)
		s := w.Snapshot()
		var tight [2]int
		for i, b := range s.Blobs {
			switch {
			case i < 2*nf:
				f := i / nf
				if b.Origin != int8(f) || b.Bonds == 0 || b.Joined != 0 {
					t.Fatalf("founder blob %d: origin %d, %d bonds, Joined %v", i, b.Origin, b.Bonds, b.Joined)
				}
				if b.Tight {
					tight[f]++
				}
			default:
				if b.Origin != OriginBath || b.Bonds != 0 || b.Tight || b.Joined != -1 {
					t.Fatalf("bath blob %d: %+v", i, b)
				}
			}
		}
		want := [2]int{int(math.Round(0.8 * float64(nf))), int(math.Round(0.2 * float64(nf)))}
		if tight != want {
			t.Errorf("%d founder blobs: tight A %d, B %d; want %d and %d", nf, tight[0], tight[1], want[0], want[1])
		}
		comps := components(s)
		for f := 0; f < 2; f++ {
			var comp []int32
			for _, c := range comps {
				if c[0] == int32(f*nf) {
					comp = c
				}
			}
			if len(comp) != nf || comp[nf-1] != int32(f*nf+nf-1) {
				t.Fatalf("founder %d is not one component of its %d blobs: component of %d", f, nf, len(comp))
			}
			cx, cy := 0.0, 0.0
			for _, i := range comp {
				cx += s.Blobs[i].X
				cy += s.Blobs[i].Y
			}
			cx /= float64(nf)
			cy /= float64(nf)
			wx := (0.25 + 0.5*float64(f)) * p.Width
			wy := (0.25 + 0.5*float64(f)) * p.Height
			if math.Abs(cx-wx) > 1e-9 || math.Abs(cy-wy) > 1e-9 {
				t.Errorf("founder %d centred at (%v, %v), want (%v, %v)", f, cx, cy, wx, wy)
			}
		}
		if len(comps) != p.Blobs-2*nf+2 {
			t.Errorf("%d components, want 2 founders and %d single bath blobs", len(comps), p.Blobs-2*nf)
		}
		// Bath blobs do not overlap founder blobs.
		for i := 2 * nf; i < p.Blobs; i++ {
			if w.overlapsFounder(w.x[i], w.y[i], 2*nf) {
				t.Fatalf("bath blob %d overlaps a founder blob", i)
			}
		}
	}
}

// With Founders == 1 each founder blob is tight with probability
// BathPreference(Ions). Pooled over 40 seeds, 4800 draws: the standard error
// of the fraction is sqrt(b (1 - b) / 4800) = 0.0072. Tolerance: 4 standard errors.
func TestFoundersFromTheBath(t *testing.T) {
	p := DefaultParams()
	p.Founders = 1
	p.Blobs = 2 * p.FounderBlobs
	tight, total := 0, 0
	var first [2]int
	for s := uint64(0); s < 40; s++ {
		p.Seed = 1200 + s
		w, err := New(p)
		if err != nil {
			t.Fatal(err)
		}
		var count [2]int
		for i := 0; i < 2*p.FounderBlobs; i++ {
			if w.tight[i] {
				count[i/p.FounderBlobs]++
				tight++
			}
			total++
		}
		if s == 0 {
			first = count
		}
	}
	b := BathPreference(p.Ions)
	got := float64(tight) / float64(total)
	tol := 4 * math.Sqrt(b*(1-b)/float64(total))
	t.Logf("tight fraction of bath-drawn founders %.4f over %d blobs, expected %.4f ± %.4f; first seed A %d, B %d of %d", got, total, b, tol, first[0], first[1], p.FounderBlobs)
	if math.Abs(got-b) > tol {
		t.Errorf("tight fraction %.4f, want %.4f within %.4f", got, b, tol)
	}
}

// The packing state drawn at recruitment. An unbound pair that bonds with
// nothing else in range is drawn from the bath preference, even under full
// feedback, because neither senses the other. A blob that joins a gel of
// tight blobs under full feedback (H(1) = 1) is always tight, and one that
// joins loose blobs never is.
func TestRecruitmentDraw(t *testing.T) {
	// Isolated pairs under Feedback = 1.
	const pairs = 20000
	p := physicsParams()
	p.Width, p.Height = 400, 200
	p.Blobs = 2 * pairs
	p.OnRate, p.Ions, p.Feedback = 2000, 0.75, 1
	p.Seed = 1130
	w := bareWorld(t, p)
	w.frozen = true
	for k := 0; k < pairs; k++ {
		a := 2 * k
		w.x[a] = 1 + 2*float64(k%200)
		w.y[a] = 5 + 1.9*float64(k/200)
		w.x[a+1] = w.x[a] + 2*p.RadiusLoose + 0.5*p.CaptureGap
		w.y[a+1] = w.y[a]
	}
	for w.counters.BondsFormed < pairs && w.step < 100000 {
		w.Advance(1)
	}
	c := w.counters
	b := BathPreference(p.Ions)
	got := float64(c.RecruitedTight) / float64(c.Recruited)
	tol := 4 * math.Sqrt(b*(1-b)/float64(c.Recruited))
	t.Logf("isolated pairs under full feedback: %d of %d recruits tight (%.4f), expected bath preference %.4f ± %.4f", c.RecruitedTight, c.Recruited, got, b, tol)
	if c.Recruited != 2*pairs || math.Abs(got-b) > tol {
		t.Errorf("isolated pairs: %d recruits, tight fraction %.4f, want %d and %.4f", c.Recruited, got, 2*pairs, b)
	}

	// A free blob beside a bonded pair whose blobs are all tight, or all loose.
	for _, tightGel := range []bool{true, false} {
		q := physicsParams()
		q.Blobs = 4
		q.Valence = 2
		q.OnRate, q.Ions, q.Feedback = 1e5, 1, 1
		w := bareWorld(t, q)
		w.frozen = true
		w.x[0], w.y[0] = 10, 25
		r := q.RadiusLoose
		if tightGel {
			r = q.RadiusTight
		}
		w.x[1], w.y[1] = 10+2*r, 25
		w.testBond(0, 1, tightGel, tightGel)
		w.x[2], w.y[2] = 10+r+q.RadiusLoose+0.5*q.CaptureGap, 25
		w.x[3], w.y[3] = 60, 40 // a spectator far away
		for trial := 0; trial < 200; trial++ {
			// Detach blob 2 and let it bond again.
			if w.nb[2] > 0 {
				for w.nb[2] > 0 {
					j := w.adj[2*w.val]
					w.unlinkHalf(2, j)
					w.unlinkHalf(j, 2)
					for k, bnd := range w.bondList {
						if bnd == (pair{min(2, j), max(2, j)}) {
							w.bondList = slices.Delete(w.bondList, k, k+1)
							break
						}
					}
				}
				w.release(2)
			}
			for w.nb[2] == 0 {
				w.Advance(1)
			}
			if w.tight[2] != tightGel {
				t.Fatalf("recruit beside a gel with tight = %v drew tight = %v under full feedback", tightGel, w.tight[2])
			}
		}
	}
}

// pairPass agrees with a direct sum over every pair under the minimum image:
// the repulsion on every blob and the set of pairs that may bond. Fields of
// three, four and many cells across, so that the periodic seams are crossed.
func TestPairPassMatchesDirectSum(t *testing.T) {
	for _, c := range []struct {
		width, height float64
		blobs         int
	}{{2.2, 2.2, 40}, {2.9, 5, 60}, {12, 7, 400}, {80, 50, 3000}} {
		p := physicsParams()
		p.Width, p.Height, p.Blobs = c.width, c.height, c.blobs
		p.RepulsionStiffness, p.OnRate, p.Valence = 0.3, 10, 3
		p.SenseRange = reach(p)
		p.Seed = 1140
		// alloc without validate: the smallest fields cannot hold founder gels.
		w := alloc(p)
		rng := w.rngNoise
		for i := 0; i < p.Blobs; i++ {
			w.x[i] = rng.Float64() * p.Width
			w.y[i] = rng.Float64() * p.Height
			w.setTight(int32(i), rng.IntN(2) == 0)
		}
		// Some bonds, including some that fill a blob's valence.
		for i := 0; i+1 < p.Blobs; i += 3 {
			j := i + 1 + rng.IntN(min(5, p.Blobs-i-1))
			if w.nb[i] < int8(p.Valence) && w.nb[j] < int8(p.Valence) && !w.bonded(int32(i), int32(j)) {
				w.link(int32(i), int32(j))
			}
		}
		w.buildGrid()
		clear(w.fx)
		clear(w.fy)
		w.pairPass()
		fx := make([]float64, p.Blobs)
		fy := make([]float64, p.Blobs)
		var want []pair
		for i := 0; i < p.Blobs; i++ {
			for j := i + 1; j < p.Blobs; j++ {
				dx := w.wrapDx(w.x[j] - w.x[i])
				dy := w.y[j] - w.y[i]
				d := math.Hypot(dx, dy)
				rs := w.rad[i] + w.rad[j]
				if d < rs && d > 0 {
					g := p.RepulsionStiffness * (rs - d) / d
					fx[i] -= g * dx
					fy[i] -= g * dy
					fx[j] += g * dx
					fy[j] += g * dy
				}
				if d < rs+p.CaptureGap && w.nb[i] < int8(p.Valence) && w.nb[j] < int8(p.Valence) && !w.bonded(int32(i), int32(j)) {
					want = append(want, pair{int32(i), int32(j)})
				}
			}
		}
		worst := 0.0
		for i := 0; i < p.Blobs; i++ {
			worst = math.Max(worst, math.Hypot(w.fx[i]-fx[i], w.fy[i]-fy[i]))
		}
		got := slices.Clone(w.cand)
		cmp := func(a, b pair) int {
			if a.a != b.a {
				return int(a.a - b.a)
			}
			return int(a.b - b.b)
		}
		slices.SortFunc(got, cmp)
		slices.SortFunc(want, cmp)
		t.Logf("%vx%v µm, %d blobs, %dx%d cells: %d candidate pairs, largest force difference %.1e pN", c.width, c.height, c.blobs, w.nx, w.ny, len(want), worst)
		if worst > 1e-12 {
			t.Errorf("%vx%v: repulsion differs from the direct sum by %v pN", c.width, c.height, worst)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%vx%v: candidate pairs differ: %d listed, %d expected", c.width, c.height, len(got), len(want))
		}
		if len(want) == 0 {
			t.Errorf("%vx%v: no candidate pair; the comparison is vacuous", c.width, c.height)
		}
	}
}

// validate rejects non-finite and out-of-range inputs and an unstable step.
func TestValidateRejects(t *testing.T) {
	base := DefaultParams()
	if err := validate(base); err != nil {
		t.Fatalf("defaults rejected: %v", err)
	}
	floats := []string{"Width", "Height", "RadiusTight", "RadiusLoose", "Temperature", "Viscosity", "Ions", "ShearRate",
		"BondStiffness", "RepulsionStiffness", "CaptureGap", "OnRate", "OffRate", "OffRateNoIons", "RuptureForce",
		"TightStrength", "Feedback", "SenseRange", "Dt"}
	for _, name := range floats {
		for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -1} {
			p := base
			refl.ValueOf(&p).Elem().FieldByName(name).SetFloat(v)
			if err := validate(p); err == nil {
				t.Errorf("%s = %v accepted", name, v)
			}
		}
	}
	for _, name := range []string{"Width", "Height", "RadiusTight", "RadiusLoose", "Temperature", "Viscosity", "BondStiffness", "RepulsionStiffness", "RuptureForce", "SenseRange", "Dt"} {
		p := base
		refl.ValueOf(&p).Elem().FieldByName(name).SetFloat(0)
		if err := validate(p); err == nil {
			t.Errorf("%s = 0 accepted", name)
		}
	}
	bad := map[string]func(*Params){
		"Ions above 1":           func(p *Params) { p.Ions = 1.01 },
		"Feedback above 1":       func(p *Params) { p.Feedback = 1.5 },
		"TightStrength below 1":  func(p *Params) { p.TightStrength = 0.5 },
		"Cooperativity 3":        func(p *Params) { p.Cooperativity = 3 },
		"Founders 2":             func(p *Params) { p.Founders = 2 },
		"Valence 0":              func(p *Params) { p.Valence = 0 },
		"Valence 9":              func(p *Params) { p.Valence = 9 },
		"FounderBlobs 1":         func(p *Params) { p.FounderBlobs = 1 },
		"Blobs below founders":   func(p *Params) { p.Blobs = 2*p.FounderBlobs - 1 },
		"SenseRange too short":   func(p *Params) { p.SenseRange = reach(*p) * 0.9 },
		"field too narrow":       func(p *Params) { p.Width = 2 * reach(*p) },
		"founders do not fit":    func(p *Params) { p.FounderBlobs = 5000; p.Blobs = 20000 },
		"unstable time step":     func(p *Params) { p.Dt = 1.01 * MaxStableDt(*p) },
		"Brownian step too long": func(p *Params) { p.BondStiffness, p.RepulsionStiffness, p.Dt = 1e-6, 1e-6, 0.05 },
	}
	for name, change := range bad {
		p := base
		change(&p)
		err := validate(p)
		if err == nil {
			t.Errorf("%s accepted", name)
			continue
		}
		if name == "unstable time step" && !strings.Contains(err.Error(), "unstable") {
			t.Errorf("%s: error does not state the criterion: %v", name, err)
		}
		if _, err := New(p); err == nil {
			t.Errorf("%s: New accepted", name)
		}
	}
	p := base
	p.Dt = MaxStableDt(p)
	if err := validate(p); err != nil {
		t.Errorf("Dt at the stability limit rejected: %v", err)
	}
}
