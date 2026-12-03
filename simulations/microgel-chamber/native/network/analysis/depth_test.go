package analysis

import (
	"math"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// star returns a gel of nine blobs: one at (cx, 25) bonded to eight on a
// circle of radius 2 around it. founder is the index of the one founder blob.
func star(cx float64, founder int) network.Snapshot {
	s := network.Snapshot{Width: 80, Height: 50, Blobs: make([]network.Blob, 9)}
	s.Blobs[0] = network.Blob{X: math.Mod(cx+80, 80), Y: 25, Origin: network.OriginBath}
	for k := 1; k <= 8; k++ {
		angle := float64(k) * math.Pi / 4
		s.Blobs[k] = network.Blob{X: math.Mod(cx+2*math.Cos(angle)+80, 80), Y: 25 + 2*math.Sin(angle), Origin: network.OriginBath}
		s.Bonds = append(s.Bonds, network.Bond{A: 0, B: int32(k)})
	}
	s.Blobs[founder].Origin = network.OriginA
	return s
}

func onlyGel(t *testing.T, s network.Snapshot) lineage.Gel {
	t.Helper()
	tr := lineage.NewTracker(8)
	tr.Observe(s)
	gels := tr.Gels()
	if len(gels) != 1 {
		t.Fatalf("got %d gels, want 1", len(gels))
	}
	return gels[0]
}

func TestGelDepth(t *testing.T) {
	// Rg² = 8 × 4 / 9, and the mean distance is 16 / 9.
	all := (16.0 / 9) / math.Sqrt(32.0/9)
	rim := 2 / math.Sqrt(32.0/9)
	for _, cx := range []float64{40, 0.5, 79.25} { // away from the boundary and across it
		s := star(cx, 0)
		d := GelDepth(s, onlyGel(t, s))
		near(t, "depth of all blobs", d.All, all)
		near(t, "depth of the central founder", d.FounderMean, 0)
		if !d.OK || !d.FounderDeeper || d.Blobs != 9 || d.Founder != [2]int{1, 0} {
			t.Fatalf("centre founder at %v: %+v", cx, d)
		}

		s = star(cx, 3)
		d = GelDepth(s, onlyGel(t, s))
		near(t, "depth of all blobs", d.All, all)
		near(t, "depth of a founder on the rim", d.FounderMean, rim)
		if !d.OK || d.FounderDeeper {
			t.Fatalf("rim founder at %v: %+v", cx, d)
		}
	}

	// No founder blob: nothing to compare.
	s := star(40, 0)
	s.Blobs[0].Origin = network.OriginBath
	d := GelDepth(s, onlyGel(t, s))
	if d.OK || d.FounderDeeper || d.FounderMean != 0 {
		t.Fatalf("no founders: %+v", d)
	}
	near(t, "depth of all blobs", d.All, all)

	// Both origins count as founder blobs.
	s = star(40, 0)
	s.Blobs[1].Origin = network.OriginB
	d = GelDepth(s, onlyGel(t, s))
	near(t, "depth of two founders", d.FounderMean, rim/2)
	equal(t, "founders", d.Founder, [2]int{1, 1})
}

func depthOf(t *testing.T, story []network.Snapshot) (a, b DepthRecord) {
	t.Helper()
	o := NewDepthObserver()
	equal(t, "records before the first observation", o.Records(), []DepthRecord{})
	watch(story, o)
	r := o.Records()
	if len(r) != 2 || r[0].Family != lineage.FamilyA || r[1].Family != lineage.FamilyB {
		t.Fatalf("records: %+v", r)
	}
	return r[0], r[1]
}

func TestDepthObserverMeasuresAtFirstDilution(t *testing.T) {
	a := span(0, 11)
	story := []network.Snapshot{
		scene(0, nil, a, span(12, 23)),
		scene(1, nil, join(a, span(100, 134)), span(12, 23)), // 12 of 47: above a quarter
		scene(2, nil, join(a, span(100, 135)), span(12, 23)), // 12 of 48: a quarter
		scene(3, nil, join(a, span(100, 199)), span(12, 23)),
	}
	ra, rb := depthOf(t, story)
	if !ra.Measured || ra.Reason != "" || ra.Time != 2 || ra.Gel != 1 || ra.Splits != 0 || ra.Mergers != 0 {
		t.Fatalf("founder A: %+v", ra)
	}
	want := GelDepth(story[2], onlyLive(t, story[:3], 1))
	equal(t, "depth", ra.Depth, want)
	if ra.Blobs != 48 || ra.Depth.Founder != [2]int{12, 0} || !ra.OK {
		t.Fatalf("founder A depth: %+v", ra.Depth)
	}
	if rb.Measured || rb.Reason != DepthNotDiluted || rb.Time != 3 || rb.Gel != 2 {
		t.Fatalf("founder B: %+v", rb)
	}
}

// onlyLive replays a story and returns the living gel with the given ID.
func onlyLive(t *testing.T, story []network.Snapshot, id int) lineage.Gel {
	t.Helper()
	tr := watch(story)
	g, ok := tr.Gel(id)
	if !ok || !tr.Alive(id) {
		t.Fatalf("gel %d is not alive", id)
	}
	return g
}

func TestDepthObserverFollowsTheFounderLine(t *testing.T) {
	// A split before dilution: the line goes with the child that keeps more
	// of the line's own founder blobs, though the other child is larger.
	rich := join(span(0, 7), span(100, 103))
	poor := join(span(8, 11), span(104, 119))
	story := []network.Snapshot{
		scene(0, nil, span(0, 11), span(12, 23)),
		scene(1, nil, join(span(0, 11), span(100, 119)), span(12, 23)),
		scene(2, nil, rich, poor, span(12, 23)),                       // children 3 (8 of 12) and 4 (4 of 20)
		scene(3, nil, join(rich, span(150, 170)), poor, span(12, 23)), // 8 of 33
	}
	ra, _ := depthOf(t, story)
	if !ra.Measured || ra.Time != 3 || ra.Gel != 3 || ra.Splits != 1 || ra.Mergers != 0 || ra.Blobs != 33 {
		t.Fatalf("after a split: %+v", ra)
	}

	// A merger: the line goes with the product, and here that dilutes it.
	story = []network.Snapshot{
		scene(0, nil, span(0, 11), span(12, 23)),
		scene(1, nil, span(0, 11), span(12, 23), span(300, 339)),
		scene(2, nil, join(span(0, 11), span(300, 339)), span(12, 23)),
	}
	ra, _ = depthOf(t, story)
	if !ra.Measured || ra.Time != 2 || ra.Gel != 4 || ra.Mergers != 1 || ra.Blobs != 52 {
		t.Fatalf("after a merger: %+v", ra)
	}

	// A split and a merger in one interval: the child is counted as both.
	story = []network.Snapshot{
		scene(0, nil, span(0, 11), span(12, 23)),
		scene(1, nil, join(span(0, 11), span(100, 119)), span(12, 23), span(300, 359)),
		scene(2, nil, join(span(0, 11), span(100, 103), span(300, 359)), span(104, 119), span(12, 23)),
	}
	ra, _ = depthOf(t, story)
	if !ra.Measured || ra.Splits != 1 || ra.Mergers != 1 || ra.Blobs != 76 || ra.Depth.Founder != [2]int{12, 0} {
		t.Fatalf("after a split and merger: %+v", ra)
	}
}

func TestDepthObserverMissingMeasurements(t *testing.T) {
	// The founder erodes below the minimum.
	story := []network.Snapshot{
		scene(0, nil, span(0, 11), span(12, 23)),
		scene(1, nil, span(0, 6), span(12, 23)),
		scene(2, nil, join(span(0, 11), span(100, 199)), span(12, 23)),
	}
	ra, rb := depthOf(t, story)
	if ra.Measured || ra.Reason != DepthEnded || ra.Gel != 1 || ra.Time != 0 {
		t.Fatalf("dissolved founder: %+v", ra)
	}
	if rb.Reason != DepthNotDiluted {
		t.Fatalf("founder B: %+v", rb)
	}

	// No gel of family B at the first observation.
	story = []network.Snapshot{scene(0, nil, span(0, 11)), scene(1, nil, span(0, 11), span(12, 23))}
	_, rb = depthOf(t, story)
	if rb.Measured || rb.Reason != DepthNoFounder || rb.Gel != 0 {
		t.Fatalf("absent founder: %+v", rb)
	}

	// The gel keeps its ID and loses every founder blob.
	story = []network.Snapshot{
		scene(0, nil, span(0, 11), span(12, 23)),
		scene(1, nil, join(span(0, 11), span(100, 119)), span(12, 23)),
		scene(2, nil, span(100, 119), span(12, 23)),
	}
	ra, _ = depthOf(t, story)
	if ra.Measured || ra.Reason != DepthNoBlobs || ra.Gel != 1 || ra.Time != 2 {
		t.Fatalf("founder blobs all gone: %+v", ra)
	}
}

func measured(all, founder float64) DepthRecord {
	return DepthRecord{Measured: true, Depth: Depth{All: all, FounderMean: founder, OK: true, FounderDeeper: founder < all}}
}

func TestSummarizeDepth(t *testing.T) {
	var bySeed [][]DepthRecord
	for seed := 0; seed < 10; seed++ {
		bySeed = append(bySeed, []DepthRecord{measured(0.9, 0.6), measured(0.9, 0.8)})
	}
	bySeed = append(bySeed,
		[]DepthRecord{measured(0.9, 1.0), {Reason: DepthNotDiluted}},
		[]DepthRecord{{Reason: DepthEnded}, {Reason: DepthNotDiluted}},
		[]DepthRecord{measured(0.9, 0.8), measured(0.9, 1.0)}, // the two cancel: a tied seed
	)
	s := SummarizeDepth(bySeed)
	equal(t, "counts", [3]int{s.Lines, s.Gels, s.Deeper}, [3]int{26, 23, 21})
	equal(t, "missing", s.Missing, map[string]int{DepthNotDiluted: 2, DepthEnded: 1})
	equal(t, "sign test", [3]int{s.Seeds.Positive, s.Seeds.Negative, s.Seeds.Ties}, [3]int{10, 1, 1})
	near(t, "share", s.Share, 21.0/23)
	near(t, "mean difference", s.MeanDifference, (10*(0.3+0.1)-0.1)/23)
	if !s.Supported || !s.Seeds.ExcludesHalf {
		t.Fatalf("ten seeds of eleven: %+v", s)
	}

	// Three quarters exactly is not more than three quarters, whatever the seeds say.
	both, one := []DepthRecord{measured(1, 0.5), measured(1, 0.5)}, []DepthRecord{measured(1, 0.4), measured(1, 1.5)}
	exact := SummarizeDepth([][]DepthRecord{both, both, both, both, both, both, one, one, one, one, one, one})
	if exact.Gels != 24 || exact.Deeper != 18 || exact.Seeds.Positive != 12 || !exact.Seeds.ExcludesHalf || exact.Supported {
		t.Fatalf("three quarters of the gels: %+v", exact)
	}
	more := SummarizeDepth([][]DepthRecord{both, both, both, both, both, both, both, one, one, one, one, one})
	if more.Deeper != 19 || !more.Supported {
		t.Fatalf("more than three quarters of the gels: %+v", more)
	}

	// Few seeds: the gels agree but the interval across seeds includes one half.
	few := SummarizeDepth([][]DepthRecord{{measured(1, 0.5), measured(1, 0.5)}, {measured(1, 0.5)}, {measured(1, 0.5)}})
	if few.Share != 1 || few.Supported || few.Seeds.ExcludesHalf {
		t.Fatalf("three seeds: %+v", few)
	}
	if empty := SummarizeDepth(nil); empty.Supported || empty.Gels != 0 || empty.Seeds.P != 1 {
		t.Fatalf("empty: %+v", empty)
	}
}
