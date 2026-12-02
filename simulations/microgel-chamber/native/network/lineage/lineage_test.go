package lineage

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// field returns n unbound bath blobs on a grid, well inside an 80 × 50 field.
func field(n int, time float64) network.Snapshot {
	s := network.Snapshot{Time: time, Width: 80, Height: 50, Blobs: make([]network.Blob, n)}
	for i := range s.Blobs {
		s.Blobs[i] = network.Blob{X: 10 + float64(i%40), Y: 5 + float64(i/40), Origin: network.OriginBath, Joined: -1}
	}
	return s
}

// span lists the blobs from to through to.
func span(from, to int) []int32 {
	out := make([]int32, 0, to-from+1)
	for i := from; i <= to; i++ {
		out = append(out, int32(i))
	}
	return out
}

// chain bonds the given blobs one to the next.
func chain(s *network.Snapshot, blobs []int32) {
	for i := 1; i < len(blobs); i++ {
		a, b := blobs[i-1], blobs[i]
		if a > b {
			a, b = b, a
		}
		s.Bonds = append(s.Bonds, network.Bond{A: a, B: b})
	}
}

func setOrigin(s *network.Snapshot, blobs []int32, origin int8) {
	for _, b := range blobs {
		s.Blobs[b].Origin = origin
	}
}

// scene builds a snapshot of 200 blobs in which blobs 0–19 have origin A and
// 20–39 origin B, with one chain for each group of blobs given.
func scene(time float64, groups ...[]int32) network.Snapshot {
	s := field(200, time)
	setOrigin(&s, span(0, 19), network.OriginA)
	setOrigin(&s, span(20, 39), network.OriginB)
	for _, g := range groups {
		chain(&s, g)
	}
	return s
}

func join(groups ...[]int32) []int32 {
	var out []int32
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

func kinds(events []Event) []string {
	out := []string{}
	for _, e := range events {
		out = append(out, e.Kind)
	}
	return out
}

func ids(parts []Part) []int {
	out := []int{}
	for _, p := range parts {
		out = append(out, p.ID)
	}
	return out
}

func liveIDs(t *Tracker) []int {
	out := []int{}
	for _, g := range t.Gels() {
		out = append(out, g.ID)
	}
	return out
}

func mustGel(t *testing.T, tr *Tracker, id int) Gel {
	t.Helper()
	g, ok := tr.Gel(id)
	if !ok {
		t.Fatalf("gel %d is unknown", id)
	}
	return g
}

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}

func TestFirstObservationNamesTheFounders(t *testing.T) {
	// Founder B holds the lower blob indices, and still gets the second ID.
	s := field(100, 0)
	setOrigin(&s, span(0, 9), network.OriginB)
	setOrigin(&s, span(50, 59), network.OriginA)
	chain(&s, span(0, 9))
	chain(&s, span(50, 59))
	chain(&s, span(70, 78)) // a bath gel already present
	chain(&s, span(90, 96)) // seven blobs: below the minimum
	s.Blobs[51].Tight, s.Blobs[52].Tight = true, true

	tr := NewTracker(8)
	if events := tr.Observe(s); len(events) != 0 {
		t.Fatalf("first observation gave events: %v", events)
	}
	gels := tr.Gels()
	if len(gels) != 3 {
		t.Fatalf("got %d gels, want 3", len(gels))
	}
	a, b, c := gels[0], gels[1], gels[2]
	equal(t, "ids", []int{a.ID, b.ID, c.ID}, []int{1, 2, 3})
	equal(t, "families", []int{a.Family, b.Family, c.Family}, []int{FamilyA, FamilyB, FamilyNew})
	equal(t, "A blobs", a.Blobs, span(50, 59))
	equal(t, "A founders", a.Founder, [2]int{10, 0})
	equal(t, "B founders", b.Founder, [2]int{0, 10})
	equal(t, "A tight", a.Tight, 0.2)
	equal(t, "A parents", a.Parents, []int{})
	if a.Generation != 0 || a.Born != 0 {
		t.Fatalf("founder generation %d, born %v", a.Generation, a.Born)
	}
	equal(t, "ancestry", tr.Ancestry(1), []int{1})
	if tr.Ancestry(99) != nil {
		t.Fatal("ancestry of an unknown gel")
	}
}

func TestGrowthKeepsTheID(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	events := tr.Observe(scene(1, span(0, 19), join(span(20, 39), span(100, 104))))
	equal(t, "events", kinds(events), []string{})
	equal(t, "live", liveIDs(tr), []int{1, 2})
	b := mustGel(t, tr, 2)
	if len(b.Blobs) != 25 || b.Born != 0 || b.Generation != 0 || b.Family != FamilyB {
		t.Fatalf("grown gel: %+v", b)
	}
	equal(t, "founders", b.Founder, [2]int{0, 20})
}

func TestErosionBelowTheMinimumIsDissolution(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, span(0, 9), span(20, 39)))
	// Three blobs leave: the gel is smaller and keeps its ID.
	equal(t, "events", kinds(tr.Observe(scene(1, span(0, 8), span(20, 39)))), []string{})
	equal(t, "size", len(mustGel(t, tr, 1).Blobs), 9)
	events := tr.Observe(scene(2, span(0, 6), span(20, 39)))
	equal(t, "events", kinds(events), []string{Dissolution})
	equal(t, "before", events[0].Before, []Part{{ID: 1, Blobs: 9, Founder: [2]int{9, 0}}})
	equal(t, "after", events[0].After, []Part{})
	equal(t, "time", events[0].Time, 2.0)
	equal(t, "live", liveIDs(tr), []int{2})
	last := mustGel(t, tr, 1)
	if len(last.Blobs) != 9 || tr.Alive(1) || !tr.Alive(2) {
		t.Fatalf("the last record of the dissolved gel: %+v", last)
	}
	if seen, _ := tr.LastSeen(1); seen != 1 {
		t.Fatalf("last seen at %v", seen)
	}
	// The same blobs gather again: a new gel of a new family.
	events = tr.Observe(scene(3, span(0, 9), span(20, 39)))
	equal(t, "events", kinds(events), []string{Assembly})
	g := mustGel(t, tr, 3)
	if g.Family != FamilyNew || g.Born != 3 || g.Generation != 0 {
		t.Fatalf("reassembled gel: %+v", g)
	}
	equal(t, "all events", kinds(tr.Events()), []string{Dissolution, Assembly})
}

func TestCleanSplit(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	events := tr.Observe(scene(1, span(0, 7), span(8, 19), span(20, 39)))
	equal(t, "events", kinds(events), []string{Split})
	equal(t, "before", events[0].Before, []Part{{ID: 1, Blobs: 20, Founder: [2]int{20, 0}}})
	equal(t, "after", events[0].After, []Part{
		{ID: 3, Blobs: 8, Founder: [2]int{8, 0}},
		{ID: 4, Blobs: 12, Founder: [2]int{12, 0}},
	})
	equal(t, "live", liveIDs(tr), []int{2, 3, 4})
	for _, id := range []int{3, 4} {
		g := mustGel(t, tr, id)
		if g.Family != FamilyA || g.Generation != 1 || g.Born != 1 {
			t.Fatalf("child %d: %+v", id, g)
		}
		equal(t, "parents", g.Parents, []int{1})
		equal(t, "ancestry", tr.Ancestry(id), []int{1, id})
	}
	// A second split of one child gives generation 2.
	events = tr.Observe(scene(2, span(0, 7), span(8, 19), span(20, 29), span(30, 39)))
	equal(t, "events", kinds(events), []string{Split})
	equal(t, "children", ids(events[0].After), []int{5, 6})
	equal(t, "family", mustGel(t, tr, 5).Family, FamilyB)
	events = tr.Observe(scene(3, span(0, 7), span(8, 19), span(20, 29), join(span(30, 39), span(100, 105))))
	equal(t, "events", kinds(events), []string{})
	events = tr.Observe(scene(4, span(0, 7), span(8, 19), span(20, 29), span(30, 37), join(span(38, 39), span(100, 105))))
	equal(t, "events", kinds(events), []string{Split})
	equal(t, "children", ids(events[0].After), []int{7, 8})
	g := mustGel(t, tr, 8)
	if g.Generation != 2 || g.Family != FamilyB {
		t.Fatalf("grandchild: %+v", g)
	}
	equal(t, "founders", g.Founder, [2]int{0, 2})
	equal(t, "ancestry", tr.Ancestry(8), []int{2, 6, 8})
}

func TestThreeWaySplit(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, join(span(0, 19), span(100, 109)), span(20, 39)))
	events := tr.Observe(scene(1, span(0, 9), span(10, 19), span(100, 109), span(20, 39)))
	equal(t, "events", kinds(events), []string{Split})
	equal(t, "after", events[0].After, []Part{
		{ID: 3, Blobs: 10, Founder: [2]int{10, 0}},
		{ID: 4, Blobs: 10, Founder: [2]int{10, 0}},
		{ID: 5, Blobs: 10},
	})
	for _, id := range []int{3, 4, 5} {
		g := mustGel(t, tr, id)
		if g.Family != FamilyA || g.Generation != 1 {
			t.Fatalf("child %d: %+v", id, g)
		}
	}
}

func TestMergerOfOneFamily(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	tr.Observe(scene(1, span(0, 7), span(8, 19), span(20, 39)))               // 3 and 4, generation 1
	tr.Observe(scene(2, span(0, 7), span(8, 11), span(12, 19), span(20, 39))) // 4 sheds four blobs
	equal(t, "live", liveIDs(tr), []int{2, 3, 4})
	tr.Observe(scene(3, span(0, 7), span(8, 11), span(12, 19), span(20, 29), span(30, 39))) // 5 and 6
	events := tr.Observe(scene(4, join(span(0, 7), span(12, 19)), span(8, 11), span(20, 29), span(30, 39)))
	equal(t, "events", kinds(events), []string{Merge})
	equal(t, "before", ids(events[0].Before), []int{3, 4})
	equal(t, "after", events[0].After, []Part{{ID: 7, Blobs: 16, Founder: [2]int{16, 0}}})
	g := mustGel(t, tr, 7)
	if g.Family != FamilyA || g.Generation != 1 || g.Born != 4 {
		t.Fatalf("merged gel: %+v", g)
	}
	equal(t, "parents", g.Parents, []int{3, 4})
	// Equal contributions and equal sizes: the lower ID is followed.
	equal(t, "ancestry", tr.Ancestry(7), []int{1, 3, 7})
	if !tr.Descends(7, FamilyA) || tr.Descends(7, FamilyB) || tr.Descends(7, FamilyMixed) {
		t.Fatal("roots of a merger within family A")
	}
}

func TestMergerOfDifferentFamiliesIsMixedForGood(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	tr.Observe(scene(1, span(0, 19), span(20, 39), span(100, 111))) // a bath nucleus, gel 3
	equal(t, "nucleus family", mustGel(t, tr, 3).Family, FamilyNew)

	// The nucleus bonds to founder A.
	events := tr.Observe(scene(2, join(span(0, 19), span(100, 111)), span(20, 39)))
	equal(t, "events", kinds(events), []string{Merge})
	m := mustGel(t, tr, 4)
	if m.Family != FamilyMixed || m.Generation != 0 {
		t.Fatalf("merger with a nucleus: %+v", m)
	}
	equal(t, "ancestry follows the larger parent", tr.Ancestry(4), []int{1, 4})

	// Its children stay mixed.
	events = tr.Observe(scene(3, span(0, 19), span(100, 111), span(20, 39)))
	equal(t, "events", kinds(events), []string{Split})
	for _, p := range events[0].After {
		g := mustGel(t, tr, p.ID)
		if g.Family != FamilyMixed || g.Generation != 1 {
			t.Fatalf("child of a mixed gel: %+v", g)
		}
		if !tr.Descends(p.ID, FamilyA) || !tr.Descends(p.ID, FamilyNew) || tr.Descends(p.ID, FamilyB) {
			t.Fatalf("roots of gel %d", p.ID)
		}
	}

	// A mixed gel that merges with family B gives a mixed gel.
	events = tr.Observe(scene(4, join(span(0, 19), span(20, 39)), span(100, 111)))
	equal(t, "events", kinds(events), []string{Merge})
	g := mustGel(t, tr, events[0].After[0].ID)
	if g.Family != FamilyMixed || !tr.Descends(g.ID, FamilyB) || !tr.Descends(g.ID, FamilyA) {
		t.Fatalf("mixed with B: %+v", g)
	}
	equal(t, "founders", g.Founder, [2]int{20, 20})
}

func TestMergerTakesTheGenerationOfTheLargerParent(t *testing.T) {
	tr := NewTracker(8)
	// Founder A is blobs 0–19 with 15 bath blobs, founder B is 20–39.
	a := join(span(0, 19), span(100, 114))
	tr.Observe(scene(0, a, span(20, 39)))
	tr.Observe(scene(1, a, span(20, 29), span(30, 39)))                       // B splits into 3 and 4
	tr.Observe(scene(2, a, span(20, 29), span(30, 39), span(120, 129)))       // nucleus 5
	tr.Observe(scene(3, a, span(20, 29), join(span(30, 39), span(120, 129)))) // 6: mixed, generation 1
	equal(t, "generation", mustGel(t, tr, 6).Generation, 1)
	// The larger gel (generation 0) merges with the smaller one (generation 1).
	events := tr.Observe(scene(4, join(a, span(20, 29)), join(span(30, 39), span(120, 129))))
	equal(t, "events", kinds(events), []string{Merge})
	g := mustGel(t, tr, 7)
	if g.Generation != 0 || g.Family != FamilyMixed {
		t.Fatalf("merged gel: %+v", g)
	}
	equal(t, "parents", g.Parents, []int{1, 3})
	equal(t, "ancestry", tr.Ancestry(7), []int{1, 7})
}

func TestSplitAndMergeInOneInterval(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	// Half of founder A breaks off and bonds to founder B before the next observation.
	events := tr.Observe(scene(1, span(0, 9), join(span(10, 19), span(20, 39))))
	equal(t, "events", kinds(events), []string{Split, Merge})
	split, merge := events[0], events[1]
	equal(t, "split before", ids(split.Before), []int{1})
	equal(t, "split after", ids(split.After), []int{3, 4})
	equal(t, "merge before", merge.Before, []Part{
		{ID: 1, Blobs: 20, Founder: [2]int{20, 0}},
		{ID: 2, Blobs: 20, Founder: [2]int{0, 20}},
	})
	equal(t, "merge after", merge.After, []Part{{ID: 4, Blobs: 30, Founder: [2]int{10, 20}}})
	equal(t, "live", liveIDs(tr), []int{3, 4})

	child := mustGel(t, tr, 3)
	if child.Family != FamilyA || child.Generation != 1 {
		t.Fatalf("the clean child: %+v", child)
	}
	equal(t, "child parents", child.Parents, []int{1})
	merged := mustGel(t, tr, 4)
	// Founder B gave more blobs and did not split: generation 0.
	if merged.Family != FamilyMixed || merged.Generation != 0 {
		t.Fatalf("the merged child: %+v", merged)
	}
	equal(t, "merged parents", merged.Parents, []int{1, 2})
	equal(t, "merged ancestry", tr.Ancestry(4), []int{2, 4})
}

func TestSplitAndMergeCountsTheSplitOfTheMainParent(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, join(span(0, 19), span(100, 114)), span(20, 29)))
	// Founder A (35 blobs) sheds ten blobs. The other 25 bond to founder B (10 blobs).
	events := tr.Observe(scene(1, span(0, 9), join(span(10, 19), span(100, 114), span(20, 29))))
	equal(t, "events", kinds(events), []string{Split, Merge})
	merged := mustGel(t, tr, events[1].After[0].ID)
	if merged.Generation != 1 || merged.Family != FamilyMixed {
		t.Fatalf("the merged child: %+v", merged)
	}
	equal(t, "ancestry", tr.Ancestry(merged.ID), []int{1, merged.ID})
}

func TestTwoGelsExchangeHalves(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	events := tr.Observe(scene(1, join(span(0, 9), span(20, 29)), join(span(10, 19), span(30, 39))))
	equal(t, "events", kinds(events), []string{Split, Split, Merge, Merge})
	equal(t, "live", liveIDs(tr), []int{3, 4})
	for _, id := range []int{3, 4} {
		g := mustGel(t, tr, id)
		// Equal contributions from equal parents: the lower ID is the main
		// parent, and it split.
		if g.Family != FamilyMixed || g.Generation != 1 {
			t.Fatalf("gel %d: %+v", id, g)
		}
		equal(t, "parents", g.Parents, []int{1, 2})
	}
}

func TestFragmentBelowTheMinimumIsNotASplitOrMerger(t *testing.T) {
	tr := NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	// Seven blobs go from A to B: erosion of A and growth of B.
	events := tr.Observe(scene(1, span(0, 12), join(span(13, 19), span(20, 39))))
	equal(t, "events", kinds(events), []string{})
	equal(t, "live", liveIDs(tr), []int{1, 2})
	equal(t, "family", mustGel(t, tr, 2).Family, FamilyB)
	equal(t, "founders", mustGel(t, tr, 2).Founder, [2]int{7, 20})

	// Eight blobs are a gel-sized piece: a split and a merger.
	tr = NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	events = tr.Observe(scene(1, span(0, 11), join(span(12, 19), span(20, 39))))
	equal(t, "events", kinds(events), []string{Split, Merge})

	// Five blobs that leave and gather four bath blobs are mostly from the
	// parent: the new gel is its child.
	tr = NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	events = tr.Observe(scene(1, span(0, 14), join(span(15, 19), span(100, 103)), span(20, 39)))
	equal(t, "events", kinds(events), []string{Split})
	equal(t, "family", mustGel(t, tr, 4).Family, FamilyA)

	// Four blobs with five bath blobs are mostly new: an assembly.
	tr = NewTracker(8)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	events = tr.Observe(scene(1, span(0, 15), join(span(16, 19), span(100, 104)), span(20, 39)))
	equal(t, "events", kinds(events), []string{Assembly})
	equal(t, "family", mustGel(t, tr, 3).Family, FamilyNew)
	equal(t, "live", liveIDs(tr), []int{1, 2, 3})
}

func TestLinkThreshold(t *testing.T) {
	for _, c := range []struct{ min, prev, next, want int }{
		{8, 8, 8, 4}, {8, 9, 200, 5}, {8, 200, 9, 5}, {8, 15, 15, 8}, {8, 16, 300, 8},
		{8, 200, 200, 8}, {8, 10, 8, 4}, {1, 1, 1, 1}, {3, 3, 50, 2},
	} {
		if got := linkThreshold(c.min, c.prev, c.next); got != c.want {
			t.Errorf("linkThreshold(%d, %d, %d) = %d, want %d", c.min, c.prev, c.next, got, c.want)
		}
	}
}

func TestIDIsStableOverManyObservations(t *testing.T) {
	tr := NewTracker(8)
	// A gel of twelve blobs replaces one blob at every observation, and a
	// second gel grows by one. After 60 observations none of the first gel's
	// original blobs remain.
	for step := 0; step <= 60; step++ {
		s := field(200, float64(step))
		setOrigin(&s, span(0, 11), network.OriginA)
		setOrigin(&s, span(180, 189), network.OriginB)
		chain(&s, span(step, step+11))
		chain(&s, span(100, 109+step))
		events := tr.Observe(s)
		if len(events) != 0 {
			t.Fatalf("step %d: events %v", step, events)
		}
		equal(t, "live", liveIDs(tr), []int{1, 2})
	}
	a := mustGel(t, tr, 1)
	if a.Family != FamilyA || a.Born != 0 || a.Founder != [2]int{0, 0} {
		t.Fatalf("the gel after turnover: %+v", a)
	}
	equal(t, "blobs", a.Blobs, span(60, 71))
	equal(t, "second gel", len(mustGel(t, tr, 2).Blobs), 70)
	equal(t, "observations", tr.Observations(), 61)
}

func TestGelAcrossThePeriodicBoundary(t *testing.T) {
	s := network.Snapshot{Width: 80, Height: 50, Blobs: make([]network.Blob, 12)}
	xs := []float64{77.5, 78.5, 79.5, 0.5, 1.5, 2.5, 3.5, 4.5}
	for i, x := range xs {
		s.Blobs[i] = network.Blob{X: x, Y: 20 + float64(i%2)}
	}
	for i := 8; i < 12; i++ {
		s.Blobs[i] = network.Blob{X: 40, Y: float64(i)}
	}
	chain(&s, span(0, 7))
	tr := NewTracker(8)
	tr.Observe(s)
	g := mustGel(t, tr, 1)
	// Unwrapped, x runs from 77.5 to 84.5: centroid 81, which is 1 in the field.
	wantRg := math.Sqrt((2*(0.25+2.25+6.25+12.25))/8 + 0.25)
	if math.Abs(g.CX-1) > 1e-9 || math.Abs(g.CY-20.5) > 1e-9 || math.Abs(g.Rg-wantRg) > 1e-9 {
		t.Fatalf("centroid (%v, %v), Rg %v; want (1, 20.5), %v", g.CX, g.CY, g.Rg, wantRg)
	}
	x, y := Unwrap(s, g.Blobs)
	for i := range xs {
		if math.Abs(x[i]-(77.5+float64(i))) > 1e-9 || y[i] != s.Blobs[i].Y {
			t.Fatalf("blob %d unwrapped to (%v, %v)", i, x[i], y[i])
		}
	}
	cx, cy, rg := Geometry(s, g.Blobs)
	if cx != g.CX || cy != g.CY || rg != g.Rg {
		t.Fatalf("Geometry (%v, %v, %v) differs from the gel (%v, %v, %v)", cx, cy, rg, g.CX, g.CY, g.Rg)
	}

	// The same gel one period to the left gives the same answer, and so does
	// a walk that starts on the other side of the boundary.
	shifted := s
	shifted.Blobs = append([]network.Blob(nil), s.Blobs...)
	for i := range xs {
		shifted.Blobs[i].X = math.Mod(xs[len(xs)-1-i], 80)
	}
	tr = NewTracker(8)
	tr.Observe(shifted)
	h := mustGel(t, tr, 1)
	if math.Abs(h.CX-1) > 1e-9 || math.Abs(h.Rg-wantRg) > 1e-9 {
		t.Fatalf("reversed gel: centroid x %v, Rg %v", h.CX, h.Rg)
	}

	// A centroid that falls just left of the boundary is reported inside [0, Width).
	edge := s
	edge.Blobs = append([]network.Blob(nil), s.Blobs...)
	for i := range xs {
		edge.Blobs[i].X = math.Mod(76.5+float64(i), 80)
	}
	tr = NewTracker(8)
	tr.Observe(edge)
	e := mustGel(t, tr, 1)
	if e.CX < 0 || e.CX >= 80 || math.Min(e.CX, 80-e.CX) > 1e-9 {
		t.Fatalf("centroid on the boundary reported at %v", e.CX)
	}
}

func TestGelAwayFromTheBoundaryIsNotMoved(t *testing.T) {
	s := field(40, 0)
	chain(&s, span(0, 9))
	tr := NewTracker(8)
	tr.Observe(s)
	g := mustGel(t, tr, 1)
	if math.Abs(g.CX-14.5) > 1e-12 || g.CY != 5 || math.Abs(g.Rg-math.Sqrt(8.25)) > 1e-12 {
		t.Fatalf("centroid (%v, %v), Rg %v", g.CX, g.CY, g.Rg)
	}
}

// story is a sequence of observations with every kind of event.
func story() []network.Snapshot {
	return []network.Snapshot{
		scene(0, span(0, 19), span(20, 39)),
		scene(1, span(0, 19), span(20, 39), span(100, 111)),
		scene(2, span(0, 9), span(10, 19), span(20, 39), span(100, 111)),
		scene(3, span(0, 9), join(span(10, 19), span(100, 111)), span(20, 29), span(30, 39)),
		scene(4, span(0, 6), join(span(10, 19), span(100, 111)), join(span(20, 29), span(30, 39))),
		scene(5, span(0, 9), span(10, 19), span(100, 111), span(20, 27), span(28, 39), span(150, 160)),
	}
}

func TestDeterminism(t *testing.T) {
	run := func(shuffle uint64) *Tracker {
		tr := NewTracker(8)
		for _, s := range story() {
			if shuffle != 0 {
				r := rand.New(rand.NewPCG(shuffle, 1))
				r.Shuffle(len(s.Bonds), func(i, j int) { s.Bonds[i], s.Bonds[j] = s.Bonds[j], s.Bonds[i] })
			}
			tr.Observe(s)
		}
		return tr
	}
	first, second := run(0), run(0)
	equal(t, "events", first.Events(), second.Events())
	equal(t, "gels", first.Gels(), second.Gels())
	equal(t, "event kinds", kinds(first.Events()), []string{
		Assembly, Split, Split, Merge, Merge, Dissolution, Split, Split, Assembly, Assembly,
	})

	// The order of the bonds in a snapshot does not change IDs or events.
	shuffled := run(7)
	equal(t, "events with shuffled bonds", shuffled.Events(), first.Events())
	a, b := first.Gels(), shuffled.Gels()
	if len(a) != len(b) {
		t.Fatalf("%d gels against %d", len(a), len(b))
	}
	for i := range a {
		if a[i].ID != b[i].ID || !reflect.DeepEqual(a[i].Blobs, b[i].Blobs) || a[i].Family != b[i].Family ||
			a[i].Generation != b[i].Generation || math.Abs(a[i].CX-b[i].CX) > 1e-9 || math.Abs(a[i].Rg-b[i].Rg) > 1e-9 {
			t.Fatalf("gel %d differs with shuffled bonds: %+v against %+v", i, a[i], b[i])
		}
	}
}

func TestBadBondsAndEmptySnapshots(t *testing.T) {
	tr := NewTracker(8)
	equal(t, "empty", tr.Observe(network.Snapshot{Width: 80, Height: 50}), []Event{})
	s := scene(1, span(0, 19))
	s.Bonds = append(s.Bonds, network.Bond{A: 5, B: 5}, network.Bond{A: -1, B: 3}, network.Bond{A: 2, B: 5000})
	equal(t, "events", kinds(tr.Observe(s)), []string{Assembly})
	// A snapshot with fewer blobs than the last does not crash the tracker.
	equal(t, "events", kinds(tr.Observe(network.Snapshot{Time: 2, Width: 80, Height: 50})), []string{Dissolution})
	if NewTracker(0).MinBlobs() != 1 {
		t.Fatal("a minimum below one")
	}
}

func TestBathNeutralMerger(t *testing.T) {
	tr := NewTracker(8)
	tr.SetBathNeutral(true)
	if !tr.BathNeutral() {
		t.Fatal("setting not kept")
	}
	// Founder A is blobs 0-19 with 12 more that make it larger; B is 20-39.
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	tr.Observe(scene(1, span(0, 19), span(20, 39), span(100, 111), span(120, 131))) // nuclei 3 and 4
	tr.Observe(scene(2, span(0, 9), span(10, 19), span(20, 39), span(100, 111), span(120, 131)))
	// A splits into 5 and 6 (generation 1).
	a := mustGel(t, tr, 5)
	if a.Family != FamilyA || a.Generation != 1 {
		t.Fatalf("child of A: %+v", a)
	}
	// Child 5 merges with nucleus 3: still family A, generation untouched.
	events := tr.Observe(scene(3, join(span(0, 9), span(100, 111)), span(10, 19), span(20, 39), span(120, 131)))
	equal(t, "events", kinds(events), []string{Merge})
	m := mustGel(t, tr, events[0].After[0].ID)
	if m.Family != FamilyA || m.Generation != 1 {
		t.Fatalf("A with a bath gel: %+v", m)
	}
	equal(t, "ancestry follows the founder line", tr.Ancestry(m.ID), []int{1, 5, m.ID})
	if !tr.Descends(m.ID, FamilyNew) {
		t.Error("the bath ancestor is still recorded")
	}
	// Different founders still mix.
	events = tr.Observe(scene(4, join(span(0, 9), span(100, 111), span(20, 39)), span(10, 19), span(120, 131)))
	equal(t, "events", kinds(events), []string{Merge})
	if g := mustGel(t, tr, events[0].After[0].ID); g.Family != FamilyMixed {
		t.Fatalf("A with B: %+v", g)
	}
	events = tr.Observe(scene(5, join(span(0, 9), span(100, 111), span(20, 39), span(120, 131)), span(10, 19)))
	equal(t, "events", kinds(events), []string{Merge})
	if g := mustGel(t, tr, events[0].After[0].ID); g.Family != FamilyMixed {
		t.Fatalf("mixed with a bath gel stays mixed: %+v", g)
	}

	// With every source a bath gel the product is a bath gel.
	n := NewTracker(8)
	n.SetBathNeutral(true)
	n.Observe(scene(0, span(0, 19), span(20, 39)))
	n.Observe(scene(1, span(0, 19), span(20, 39), span(100, 111), span(120, 131)))
	events = n.Observe(scene(2, span(0, 19), span(20, 39), join(span(100, 111), span(120, 131))))
	if g := mustGel(t, n, events[0].After[0].ID); g.Family != FamilyNew {
		t.Fatalf("two bath gels: %+v", g)
	}
}
