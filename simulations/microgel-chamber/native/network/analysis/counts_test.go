package analysis

import (
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

func mergeOf(ids ...int) lineage.Event {
	e := lineage.Event{Kind: lineage.Merge, After: []lineage.Part{{ID: 99}}}
	for _, id := range ids {
		e.Before = append(e.Before, lineage.Part{ID: id})
	}
	return e
}

// Mergers are classified by the set of families among the sources.
func TestCountMergersByKind(t *testing.T) {
	fam := map[int]int{1: lineage.FamilyA, 2: lineage.FamilyA, 3: lineage.FamilyB, 4: lineage.FamilyNew, 5: lineage.FamilyNew,
		6: lineage.FamilyMixed, 7: 42}
	events := []lineage.Event{
		mergeOf(1, 4),    // founder with bath
		mergeOf(3, 5),    // founder with bath
		mergeOf(1, 3),    // A with B
		mergeOf(1, 3, 4), // three-way: A, B and bath is A with B
		mergeOf(4, 5),    // bath only
		mergeOf(4, 5, 4), // bath only
		mergeOf(6, 4),    // an already mixed gel
		mergeOf(1, 6, 3), // mixed beats A with B
		mergeOf(1, 2),    // two lineages of one family: other
		mergeOf(1, 2, 4), // founder family twice and bath: founder with bath
		mergeOf(7, 4),    // unknown family: other
		{Kind: lineage.Split, Before: []lineage.Part{{ID: 1}}, After: []lineage.Part{{ID: 8}, {ID: 9}}},
	}
	got := CountMergers(events, func(id int) int { return fam[id] })
	want := MergerKinds{FounderWithBath: 3, AWithB: 2, MixedGel: 2, BathOnly: 2, Other: 2}
	if got != want || got.Total() != 11 {
		t.Fatalf("got %+v (total %d), want %+v", got, got.Total(), want)
	}
	var sum MergerKinds
	sum.Add(got)
	sum.Add(MergerKinds{Other: 1})
	if sum.Other != 3 || sum.Total() != 12 {
		t.Fatalf("Add: %+v", sum)
	}
}

// A three-way merger found by the tracker, with the families the tracker records.
func TestCountMergersOnTrackedGels(t *testing.T) {
	a := join(span(0, 11), span(24, 31))  // 12 blobs of A: family A
	b := join(span(12, 23), span(32, 39)) // 12 blobs of B: family B
	bath := span(40, 59)
	tr := watch([]network.Snapshot{
		scene(0, nil, a, b, bath),
		scene(1, nil, join(a, b, bath)),
	})
	family := func(id int) int { g, _ := tr.Gel(id); return g.Family }
	got := CountMergers(tr.Events(), family)
	if want := (MergerKinds{AWithB: 1}); got != want {
		t.Fatalf("three-way merger: %+v, events %+v", got, tr.Events())
	}
	// A gel of A meeting a bath gel only.
	tr = watch([]network.Snapshot{
		scene(0, nil, a, b, bath),
		scene(1, nil, join(a, bath), b),
	})
	family = func(id int) int { g, _ := tr.Gel(id); return g.Family }
	if got, want := CountMergers(tr.Events(), family), (MergerKinds{FounderWithBath: 1}); got != want {
		t.Fatalf("founder with bath: %+v", got)
	}
}

func TestRangeAndEligibleGenerations(t *testing.T) {
	equal(t, "empty", RangeOf(nil), Range{})
	equal(t, "odd", RangeOf([]float64{7, 2, 4}), Range{N: 3, Min: 2, Median: 4, Max: 7})
	equal(t, "even", RangeOf([]float64{1, 4}), Range{N: 2, Min: 1, Median: 2.5, Max: 4})
	big := make([]int32, 100)
	gel := func(family, generation int, founder [2]int, blobs int) lineage.Gel {
		return lineage.Gel{Family: family, Generation: generation, Founder: founder, Blobs: big[:blobs]}
	}
	gels := []lineage.Gel{
		gel(lineage.FamilyA, 9, [2]int{0, 0}, 50),     // eligible
		gel(lineage.FamilyB, 3, [2]int{5, 0}, 50),     // eligible: exactly 10% founder blobs
		gel(lineage.FamilyA, 1, [2]int{0, 0}, 50),     // too few splits
		gel(lineage.FamilyA, 8, [2]int{6, 0}, 50),     // too many founder blobs
		gel(lineage.FamilyMixed, 8, [2]int{0, 0}, 50), // mixed ancestry
		gel(lineage.FamilyNew, 8, [2]int{0, 0}, 50),
	}
	got := EligibleGenerations(gels)
	equal(t, "generations", got, []int{3, 9})
	equal(t, "none", EligibleGenerations(nil), []int{})
	equal(t, "pooled", GenerationRange(got, []int{4}, nil), Range{N: 3, Min: 3, Median: 4, Max: 9})
	equal(t, "pooled none", GenerationRange([]int{}, nil), Range{})
}

func TestForeignFounder(t *testing.T) {
	gels := []lineage.Gel{
		{Family: lineage.FamilyA, Founder: [2]int{20, 3}},    // counts 3
		{Family: lineage.FamilyA, Founder: [2]int{20, 0}},    // clean
		{Family: lineage.FamilyB, Founder: [2]int{4, 30}},    // counts 4
		{Family: lineage.FamilyB, Founder: [2]int{0, 30}},    // clean
		{Family: lineage.FamilyMixed, Founder: [2]int{9, 9}}, // not a founder family
		{Family: lineage.FamilyNew, Founder: [2]int{1, 1}},   // not a founder family
	}
	equal(t, "foreign", ForeignFounder(gels), Foreign{Gels: 2, Blobs: 7})
	equal(t, "none", ForeignFounder(nil), Foreign{})
}

// Founder blobs of the parent in sisters beyond the two largest, and in no sister.
func TestPartitionFurtherAndLostFounderBlobs(t *testing.T) {
	split := func(parent lineage.Part, after ...lineage.Part) Partition {
		e := lineage.Event{Time: 1, Kind: lineage.Split, Before: []lineage.Part{parent}, After: after}
		return SplitPartitions([]lineage.Event{e}, nil, MinParentFounder)[0]
	}
	// Three sisters: the third holds 1 of A and 1 of B. The parent held 10 of A
	// and 2 of B, the sisters hold 9 and 1 in all: one of each is in no sister.
	p := split(lineage.Part{ID: 1, Blobs: 60, Founder: [2]int{10, 2}},
		lineage.Part{ID: 2, Blobs: 30, Founder: [2]int{5, 0}},
		lineage.Part{ID: 3, Blobs: 20, Founder: [2]int{3, 0}},
		lineage.Part{ID: 4, Blobs: 5, Founder: [2]int{0, 1}})
	equal(t, "further", p.Further, [2]int{0, 1})
	equal(t, "lost", p.Lost, [2]int{2, 1})
	equal(t, "accounting", p.Accounting(), AccountFurtherAndLost)
	// The share and the use of the split do not depend on the third sister.
	near(t, "share", p.Share, 5.0/8)
	if !p.Used || !p.Qualifies {
		t.Fatalf("%+v", p)
	}
	// All founder blobs in the two largest sisters.
	p = split(lineage.Part{ID: 1, Blobs: 60, Founder: [2]int{10, 2}},
		lineage.Part{ID: 2, Blobs: 40, Founder: [2]int{9, 1}},
		lineage.Part{ID: 3, Blobs: 20, Founder: [2]int{1, 1}})
	equal(t, "two", [3]any{p.Further, p.Lost, p.Accounting()}, [3]any{[2]int{}, [2]int{}, AccountTwoLargest})
	// Some founder blobs in a further sister only (the third holds 2, none lost).
	p = split(lineage.Part{ID: 1, Blobs: 60, Founder: [2]int{12, 0}},
		lineage.Part{ID: 2, Blobs: 30, Founder: [2]int{6, 0}},
		lineage.Part{ID: 3, Blobs: 20, Founder: [2]int{4, 0}},
		lineage.Part{ID: 4, Blobs: 8, Founder: [2]int{2, 0}})
	equal(t, "further only", [3]any{p.Further, p.Lost, p.Accounting()}, [3]any{[2]int{2, 0}, [2]int{}, AccountFurther})
	// Lost only: the sisters hold 8 of the 12, and a third sister holds none.
	p = split(lineage.Part{ID: 1, Blobs: 60, Founder: [2]int{12, 0}},
		lineage.Part{ID: 2, Blobs: 30, Founder: [2]int{6, 0}},
		lineage.Part{ID: 3, Blobs: 20, Founder: [2]int{2, 0}},
		lineage.Part{ID: 4, Blobs: 8})
	equal(t, "lost only", [3]any{p.Further, p.Lost, p.Accounting()}, [3]any{[2]int{}, [2]int{4, 0}, AccountLost})
	// A surplus of one origin does not hide a loss of the other, and a gain is not a loss.
	p = split(lineage.Part{ID: 1, Blobs: 60, Founder: [2]int{10, 2}},
		lineage.Part{ID: 2, Blobs: 40, Founder: [2]int{12, 0}},
		lineage.Part{ID: 3, Blobs: 20, Founder: [2]int{0, 0}})
	equal(t, "gain", p.Lost, [2]int{0, 2})

	// The counts of a condition. Only qualifying splits are counted, and a used
	// split with founder blobs further out is reported as such.
	a := split(lineage.Part{ID: 1, Blobs: 60, Founder: [2]int{10, 2}},
		lineage.Part{ID: 2, Blobs: 30, Founder: [2]int{5, 0}}, lineage.Part{ID: 3, Blobs: 20, Founder: [2]int{3, 0}},
		lineage.Part{ID: 4, Blobs: 5, Founder: [2]int{0, 1}})
	b := split(lineage.Part{ID: 1, Blobs: 60, Founder: [2]int{12, 0}},
		lineage.Part{ID: 2, Blobs: 30, Founder: [2]int{6, 0}}, lineage.Part{ID: 3, Blobs: 20, Founder: [2]int{2, 0}}, lineage.Part{ID: 4, Blobs: 8})
	small := split(lineage.Part{ID: 1, Blobs: 60, Founder: [2]int{5, 0}}, // below ten founder blobs
		lineage.Part{ID: 2, Blobs: 30, Founder: [2]int{2, 0}}, lineage.Part{ID: 3, Blobs: 20, Founder: [2]int{1, 0}}, lineage.Part{ID: 4, Blobs: 8, Founder: [2]int{2, 0}})
	got := SummarizeAccounting([][]Partition{{a, small}, {b}, nil})
	want := PartitionAccounting{Splits: 3, Qualifying: 2, Lost: 1, FurtherAndLost: 1, WithFurther: 1, UsedWithFurther: 1, FurtherBlobs: 1}
	equal(t, "summary", got, want)
}

func TestSummarizePoorFollowTime(t *testing.T) {
	rec := func(time float64, end string, last float64) SisterRecord {
		return SisterRecord{Time: time, Poor: Followed{End: end, Time: last}}
	}
	got := SummarizePoor([][]SisterRecord{
		{rec(10, EndMerge, 10), rec(20, EndMerge, 21), rec(30, EndSplit, 90)},
		nil,
		{rec(5, EndDissolution, 5), rec(7, EndOfRun, 600)},
	})
	want := PoorSummary{Pairs: 5, Ends: PoorEnds{Split: 1, Merge: 2, Dissolution: 1, EndOfRun: 1}, ReadAtSplit: 2,
		FollowTime: Range{N: 5, Min: 0, Median: 1, Max: 593}}
	equal(t, "poor", got, want)
	equal(t, "none", SummarizePoor(nil), PoorSummary{})
}

func TestSummarizeDepthTimeAndMergers(t *testing.T) {
	rec := func(time float64, mergers int) DepthRecord {
		return DepthRecord{Measured: true, Time: time, Mergers: mergers, Depth: Depth{OK: true, All: 1, FounderMean: 1}}
	}
	got := SummarizeDepth([][]DepthRecord{{rec(10, 0), rec(40, 3)}, {rec(25, 1), {Reason: DepthEnded, Time: 99, Mergers: 7}}})
	equal(t, "time", got.MeasurementTime, Range{N: 3, Min: 10, Median: 25, Max: 40})
	equal(t, "mergers", got.MergersBefore, Range{N: 3, Min: 0, Median: 1, Max: 3})
	equal(t, "none", SummarizeDepth(nil).MergersBefore, Range{})
}
