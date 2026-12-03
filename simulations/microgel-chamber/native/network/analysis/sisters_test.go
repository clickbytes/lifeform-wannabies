package analysis

import (
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

func TestWeightedReadout(t *testing.T) {
	// Twelve founder blobs, nine tight, and forty bath blobs, ten tight.
	s := scene(0, join(span(0, 8), span(100, 109)), join(span(0, 11), span(100, 139)))
	g := onlyGel(t, s)
	near(t, "unit weight", WeightedReadout(s, g, 1), 19.0/52)
	near(t, "unit weight is the tight fraction", WeightedReadout(s, g, 1), g.Tight)
	near(t, "weight 10", WeightedReadout(s, g, 10), (90.0+10)/(120+40))
	near(t, "weight 100", WeightedReadout(s, g, 100), (900.0+10)/(1200+40))
	near(t, "weight 0 leaves the other blobs", WeightedReadout(s, g, 0), 10.0/40)
	equal(t, "all weights", Readouts(s, g), [3]float64{19.0 / 52, 100.0 / 160, 910.0 / 1240})

	// Founder blobs of origin B are weighted too.
	s = scene(0, span(12, 17), join(span(12, 23), span(100, 111)))
	g = onlyGel(t, s)
	near(t, "origin B", WeightedReadout(s, g, 10), 60.0/(120+12))

	// No founder blobs: the weight changes nothing.
	s = scene(0, span(100, 104), span(100, 119))
	g = onlyGel(t, s)
	near(t, "bath gel", WeightedReadout(s, g, 100), 0.25)
	near(t, "empty gel", WeightedReadout(s, lineage.Gel{}, 10), 0)
}

// sisterStory grows founder A, then splits it into a sister with all twelve
// founder blobs (ID 3) and one with none (ID 4). The core-poor sister splits
// again two observations later.
func sisterStory() []network.Snapshot {
	b := span(12, 23)
	rich, poor := join(span(0, 11), span(100, 109)), span(110, 139)
	early := join(span(0, 8), span(100, 109))                  // parent: 19 of 52 tight
	middle := join(span(0, 8), span(100, 104), span(110, 115)) // rich 14 of 22, poor 6 of 30
	late := join(span(0, 11), span(110, 139))                  // everything tight but the rich sister's bath blobs
	return []network.Snapshot{
		scene(0, early, span(0, 11), b),
		scene(1, early, join(span(0, 11), span(100, 139)), b),
		scene(2, early, rich, poor, b),
		scene(3, middle, rich, poor, b),
		scene(4, late, rich, span(110, 124), span(125, 139), b),
		scene(5, middle, rich, span(110, 124), span(125, 139), b),
	}
}

func TestSisterObserver(t *testing.T) {
	o := NewSisterObserver(MinParentFounder)
	tr := watch(sisterStory(), o)
	records := o.Records()
	if len(records) != 1 {
		t.Fatalf("got %d sister pairs, want 1: %+v", len(records), records)
	}
	r := records[0]
	if r.Time != 2 || r.Family != lineage.FamilyA {
		t.Fatalf("record: %+v", r)
	}
	equal(t, "parent", r.Parent, part(1, 52, 12, 0))
	// The parent is read at its last observation, t = 1.
	equal(t, "parent readout", r.ParentReadout, [3]float64{19.0 / 52, 100.0 / 160, 910.0 / 1240})

	equal(t, "rich at the split", r.Rich.AtSplit, part(3, 22, 12, 0))
	equal(t, "poor at the split", r.Poor.AtSplit, part(4, 30, 0, 0))
	// The core-rich sister lives to the end and is read there.
	if r.Rich.ID != 3 || r.Rich.End != EndOfRun || r.Rich.Time != 5 || r.Rich.Blobs != 22 || r.Rich.Founder != [2]int{12, 0} {
		t.Fatalf("rich sister: %+v", r.Rich)
	}
	equal(t, "rich readout", r.Rich.Readout, [3]float64{14.0 / 22, 95.0 / 130, 905.0 / 1210})
	// The core-poor sister split at t = 4: its last record is that of t = 3.
	if r.Poor.ID != 4 || r.Poor.End != EndSplit || r.Poor.Time != 3 || r.Poor.Blobs != 30 {
		t.Fatalf("poor sister: %+v", r.Poor)
	}
	equal(t, "poor readout", r.Poor.Readout, [3]float64{0.2, 0.2, 0.2})
	if tr.Alive(4) {
		t.Fatal("the core-poor sister should have split")
	}

	// Records can be read while the run goes on.
	o = NewSisterObserver(MinParentFounder)
	watch(sisterStory()[:3], o)
	r = o.Records()[0]
	if r.Poor.End != EndOfRun || r.Poor.Time != 2 || r.Rich.Time != 2 {
		t.Fatalf("at the split: %+v", r)
	}
	// Tight blobs at t = 2: rich has 0–8 and 100–109, poor has none.
	equal(t, "readouts at the split", [2][3]float64{r.Rich.Readout, r.Poor.Readout},
		[2][3]float64{{19.0 / 22, 100.0 / 130, 910.0 / 1210}, {}})
}

func TestSisterObserverEndsAndExclusions(t *testing.T) {
	b := span(12, 23)
	rich, poor := join(span(0, 11), span(100, 109)), span(110, 139)
	start := []network.Snapshot{
		scene(0, nil, span(0, 11), b),
		scene(1, nil, join(span(0, 11), span(100, 139)), b, span(300, 311)),
		scene(2, nil, rich, poor, b, span(300, 311)),
	}
	// The rich sister merges with a nucleus and the poor sister erodes away.
	o := NewSisterObserver(MinParentFounder)
	watch(append(start, scene(3, nil, join(rich, span(300, 311)), span(110, 116), b)), o)
	r := o.Records()[0]
	if r.Rich.End != EndMerge || r.Rich.Time != 2 || r.Poor.End != EndDissolution || r.Poor.Time != 2 {
		t.Fatalf("ends: rich %+v, poor %+v", r.Rich, r.Poor)
	}

	// Eight of twelve founder blobs is two thirds: no core-rich sister.
	o = NewSisterObserver(MinParentFounder)
	watch([]network.Snapshot{
		scene(0, nil, span(0, 11), b),
		scene(1, nil, join(span(0, 11), span(100, 139)), b),
		scene(2, nil, join(span(0, 7), span(100, 119)), join(span(8, 11), span(120, 139)), b),
	}, o)
	equal(t, "two thirds", o.Records(), []SisterRecord{})

	// Ten of twelve is above 80%, and the core-rich sister is the smaller one.
	o = NewSisterObserver(MinParentFounder)
	watch([]network.Snapshot{
		scene(0, nil, span(0, 11), b),
		scene(1, nil, join(span(0, 11), span(100, 139)), b),
		scene(2, nil, join(span(0, 9), span(100, 104)), join(span(10, 11), span(105, 139)), b),
	}, o)
	r = o.Records()[0]
	equal(t, "rich and poor", [2]lineage.Part{r.Rich.AtSplit, r.Poor.AtSplit}, [2]lineage.Part{part(3, 15, 10, 0), part(4, 37, 2, 0)})

	// A parent with fewer than ten founder blobs is left out.
	o = NewSisterObserver(MinParentFounder)
	watch([]network.Snapshot{
		scene(0, nil, span(0, 8), b),
		scene(1, nil, join(span(0, 8), span(100, 139)), b),
		scene(2, nil, join(span(0, 8), span(100, 109)), span(110, 139), b),
	}, o)
	equal(t, "nine founder blobs", o.Records(), []SisterRecord{})

	// A sister that merged in the interval of the split is left out.
	o = NewSisterObserver(MinParentFounder)
	watch([]network.Snapshot{
		scene(0, nil, span(0, 11), b),
		scene(1, nil, join(span(0, 11), span(100, 139)), b, span(300, 339)),
		scene(2, nil, rich, join(poor, span(300, 339)), b),
	}, o)
	equal(t, "merged sister", o.Records(), []SisterRecord{})
}

func pair(parent, poor float64) SisterRecord {
	return SisterRecord{
		ParentReadout: [3]float64{parent, parent, parent},
		Rich:          Followed{Readout: [3]float64{parent, parent, parent}},
		Poor:          Followed{Readout: [3]float64{poor, poor + 0.1, poor + 0.2}},
	}
}

func TestSummarizeSisters(t *testing.T) {
	const bath = 0.5
	bySeed := [][]SisterRecord{
		{pair(0.8, 0.6), pair(0.8, 0.75)},
		{pair(0.2, 0.45)},
		{},
		{pair(0.9, 0.5)},
	}
	s := SummarizeSisters(bySeed, 0, bath, 3, 2000)
	equal(t, "counts", [3]int{s.Pairs, s.Seeds, s.Within}, [3]int{4, 3, 1})
	near(t, "weight", s.Weight, 1)
	near(t, "parent", s.MeanParent, 2.7/4)
	near(t, "poor", s.MeanPoor, 2.3/4)
	near(t, "rich", s.MeanRich, 2.7/4)
	near(t, "distance", s.Distance, (0.2+0.05+0.25+0.4)/4)
	near(t, "drift", s.Drift, (-0.2-0.05+0.25-0.4)/4)
	// Shifts toward the bath value: 0.3−0.1, 0.3−0.25, 0.3−0.05, 0.4−0.
	near(t, "toward bath", s.TowardBath, (0.2+0.05+0.25+0.4)/4)
	if !s.DistanceInterval.OK || s.DistanceInterval.Low > s.Distance || s.DistanceInterval.High < s.Distance {
		t.Fatalf("distance interval: %+v around %v", s.DistanceInterval, s.Distance)
	}
	// A seed's mean distance lies between 0.125 and 0.4, and so does any resample's.
	if s.DistanceInterval.Low < 0.125-1e-9 || s.DistanceInterval.High > 0.4+1e-9 {
		t.Fatalf("distance interval: %+v", s.DistanceInterval)
	}
	equal(t, "repeat", SummarizeSisters(bySeed, 0, bath, 3, 2000), s)

	// The third weight reads the third readout.
	w := SummarizeSisters(bySeed, 2, bath, 3, 2000)
	near(t, "weight", w.Weight, 100)
	near(t, "poor at weight 100", w.MeanPoor, 2.3/4+0.2)

	one := SummarizeSisters(bySeed[:1], 0, bath, 3, 2000)
	if one.Pairs != 2 || one.DistanceInterval.OK || one.TowardBathInterval.OK {
		t.Fatalf("one seed has no interval: %+v", one)
	}
	if none := SummarizeSisters(nil, 1, bath, 3, 2000); none.Pairs != 0 || none.Weight != 10 || none.Distance != 0 {
		t.Fatalf("no pairs: %+v", none)
	}
}

func TestCompareSisters(t *testing.T) {
	interval := func(low, high float64) Interval { return Interval{Low: low, High: high, OK: true} }
	feedback := SisterSummary{Weight: 1, DistanceInterval: interval(0.02, 0.08)}
	passive := SisterSummary{Weight: 10, DistanceInterval: interval(0.15, 0.30), TowardBathInterval: interval(0.05, 0.20)}

	c := CompareSisters(passive, feedback)
	equal(t, "distinguishable", c, SisterComparison{
		Weight: 10, PassiveFalls: true, FeedbackStays: true, Comparable: true, Distinguishable: true, DistinguishableAsWritten: true,
	})

	overlapping := passive
	overlapping.DistanceInterval = interval(0.07, 0.30)
	if c := CompareSisters(overlapping, feedback); !c.Overlap || c.Distinguishable || !c.Comparable {
		t.Fatalf("overlapping intervals: %+v", c)
	}
	still := passive
	still.TowardBathInterval = interval(-0.05, 0.20)
	if c := CompareSisters(still, feedback); c.PassiveFalls || c.Distinguishable {
		t.Fatalf("a passive readout that does not fall: %+v", c)
	}
	loose := feedback
	loose.DistanceInterval = interval(0.02, 0.12)
	if c := CompareSisters(passive, loose); c.FeedbackStays || c.Distinguishable || c.Overlap {
		t.Fatalf("a feedback readout that leaves the parent: %+v", c)
	}
	if c := CompareSisters(passive, SisterSummary{Weight: 1}); c.Comparable || c.Distinguishable || c.Overlap {
		t.Fatalf("a missing interval: %+v", c)
	}
}
