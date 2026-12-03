package analysis

import (
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

func TestFounderPacking(t *testing.T) {
	s := scene(0, join(span(0, 8), span(12, 14), span(100, 150)))
	equal(t, "packing", FounderPacking(s), [2]float64{0.75, 0.25})
	equal(t, "no founders", FounderPacking(field(20, 0)), [2]float64{})
}

func gel(family, generation, blobs, founderA, founderB int, tight float64) lineage.Gel {
	return lineage.Gel{
		Family: family, Generation: generation, Blobs: make([]int32, blobs),
		Founder: [2]int{founderA, founderB}, Tight: tight,
	}
}

func TestEligible(t *testing.T) {
	for _, c := range []struct {
		name string
		gel  lineage.Gel
		want bool
	}{
		{"family A, two splits, no founders", gel(lineage.FamilyA, 2, 40, 0, 0, 0), true},
		{"family B, three splits, exactly 10%", gel(lineage.FamilyB, 3, 40, 1, 3, 0), true},
		{"just above 10%", gel(lineage.FamilyB, 3, 39, 4, 0, 0), false},
		{"both origins count", gel(lineage.FamilyA, 2, 40, 2, 3, 0), false},
		{"one split", gel(lineage.FamilyA, 1, 40, 0, 0, 0), false},
		{"new family", gel(lineage.FamilyNew, 4, 40, 0, 0, 0), false},
		{"mixed ancestry", gel(lineage.FamilyMixed, 4, 40, 0, 0, 0), false},
		{"empty", gel(lineage.FamilyA, 2, 0, 0, 0, 0), false},
	} {
		if got := Eligible(c.gel); got != c.want {
			t.Errorf("%s: Eligible = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFamilyContrast(t *testing.T) {
	gels := []lineage.Gel{
		gel(lineage.FamilyA, 2, 20, 0, 0, 0.9),
		gel(lineage.FamilyA, 2, 200, 0, 0, 0.5), // equal weight whatever the size
		gel(lineage.FamilyA, 1, 20, 0, 0, 0.0),  // not eligible
		gel(lineage.FamilyB, 2, 20, 0, 0, 0.25),
		gel(lineage.FamilyMixed, 2, 20, 0, 0, 1),
	}
	c := FamilyContrast(gels)
	equal(t, "counts", [2]int{c.EligibleA, c.EligibleB}, [2]int{2, 1})
	near(t, "value", c.Value, 0.7-0.25)
	if !c.OK {
		t.Fatal("a contrast with both families is OK")
	}
	c = FamilyContrast(gels[:3])
	if c.OK || c.Value != 0 || c.EligibleA != 2 || c.EligibleB != 0 {
		t.Fatalf("a contrast without family B: %+v", c)
	}
	if c := FamilyContrast(nil); c.OK {
		t.Fatalf("an empty contrast: %+v", c)
	}
}

// familyStory grows both founders, splits each and splits the founder-free
// halves again, which leaves two eligible gels in each family:
// A at tight fractions 1 and 0.5, B at 0.5 and 0.
func familyStory(founderTight []int32, last func(time float64, tight []int32) network.Snapshot) []network.Snapshot {
	tight := join(founderTight, span(120, 149), span(220, 229))
	a, b := join(span(0, 11), span(100, 119)), join(span(12, 23), span(200, 219))
	story := []network.Snapshot{
		scene(0, tight, span(0, 11), span(12, 23)),
		scene(1, tight, join(a, span(120, 159)), join(b, span(220, 259))),
		scene(2, tight, a, span(120, 159), b, span(220, 259), span(300, 311)),
	}
	if last == nil {
		last = func(time float64, tight []int32) network.Snapshot {
			return scene(time, tight, a, span(120, 139), span(140, 159), b, span(220, 239), span(240, 259))
		}
	}
	return append(story, last(3, tight))
}

func TestFamilyOfARun(t *testing.T) {
	founders := join(span(0, 8), span(12, 14)) // A 0.75, B 0.25
	story := familyStory(founders, nil)
	r := Family(FounderPacking(story[0]), watch(story))
	equal(t, "founders", r.Founders, [2]float64{0.75, 0.25})
	equal(t, "eligible", [2]int{r.Contrast.EligibleA, r.Contrast.EligibleB}, [2]int{2, 2})
	near(t, "contrast", r.Contrast.Value, 0.5)
	near(t, "oriented", r.Oriented, 0.5)
	if !r.OK || r.Tied || r.Orientation != 1 || r.Reason != "" || r.ReasonA != "" || r.ReasonB != "" {
		t.Fatalf("result: %+v", r)
	}

	// The same descendants under founders that started the other way round.
	story = familyStory(join(span(0, 2), span(12, 20)), nil)
	r = Family(FounderPacking(story[0]), watch(story))
	near(t, "oriented against the founders", r.Oriented, -0.5)
	if !r.OK || r.Orientation != -1 {
		t.Fatalf("result: %+v", r)
	}

	// Tied founders leave the contrast without a direction.
	story = familyStory(join(span(0, 2), span(12, 14)), nil)
	r = Family(FounderPacking(story[0]), watch(story))
	if r.OK || !r.Tied || r.Orientation != 0 || r.Reason != ReasonTied || !r.Contrast.OK || r.Oriented != 0 {
		t.Fatalf("tied founders: %+v", r)
	}
}

func TestFamilyReasons(t *testing.T) {
	founders := join(span(0, 8), span(12, 14))
	a := join(span(0, 11), span(100, 119))

	// One split only: gels live, none eligible.
	story := familyStory(founders, nil)
	r := Family(FounderPacking(story[0]), watch(story[:3]))
	if r.OK || r.Reason != ReasonNotEligible || r.ReasonA != ReasonNotEligible || r.ReasonB != ReasonNotEligible {
		t.Fatalf("one split: %+v", r)
	}

	// Family B disperses.
	story = familyStory(founders, func(time float64, tight []int32) network.Snapshot {
		return scene(time, tight, a, span(120, 139), span(140, 159))
	})
	tr := watch(story)
	r = Family(FounderPacking(story[0]), tr)
	if r.OK || r.Reason != ReasonLost || r.ReasonA != "" || r.ReasonB != ReasonLost {
		t.Fatalf("lost lineage: %+v", r)
	}
	equal(t, "reason of family B", FamilyReason(tr, lineage.FamilyB), ReasonLost)

	// Family B lives on only in a gel that merged with a bath nucleus.
	story = familyStory(founders, func(time float64, tight []int32) network.Snapshot {
		return scene(time, tight, a, span(120, 139), span(140, 159), join(span(220, 259), span(300, 311)))
	})
	r = Family(FounderPacking(story[0]), watch(story))
	if r.OK || r.Reason != ReasonMixed || r.ReasonB != ReasonMixed || r.Contrast.EligibleA != 2 {
		t.Fatalf("mixed ancestry: %+v", r)
	}

	// A lost lineage is reported before a family that merely lacks eligible gels.
	story = familyStory(founders, func(time float64, tight []int32) network.Snapshot {
		return scene(time, tight, a, span(120, 159))
	})
	r = Family(FounderPacking(story[0]), watch(story))
	if r.Reason != ReasonLost || r.ReasonA != ReasonNotEligible || r.ReasonB != ReasonLost {
		t.Fatalf("two reasons: %+v", r)
	}
}

func result(oriented float64) FamilyResult {
	return FamilyResult{OK: true, Orientation: 1, Oriented: oriented, Contrast: Contrast{OK: true, Value: oriented}}
}

func missing(reason string, tied bool) FamilyResult {
	return FamilyResult{Reason: reason, Tied: tied}
}

func TestSummarizeFamily(t *testing.T) {
	runs := []FamilyResult{
		result(0.30), result(0.20), result(0.05), result(-0.10),
		missing(ReasonTied, true), missing(ReasonLost, true), missing(ReasonLost, false), missing(ReasonMixed, false),
	}
	s := SummarizeFamily(runs)
	equal(t, "counts", [4]int{s.Seeds, s.Eligible, s.Tied, s.Hits}, [4]int{8, 4, 2, 2})
	equal(t, "missing", s.Missing, map[string]int{ReasonTied: 1, ReasonLost: 2, ReasonMixed: 1})
	near(t, "mean", s.MeanOriented, 0.1125)
	near(t, "median", s.MedianOriented, 0.125)
	equal(t, "interval", s.HitInterval, Wilson(2, 4))
	empty := SummarizeFamily(nil)
	if empty.Seeds != 0 || empty.HitInterval.OK || empty.Missing == nil {
		t.Fatalf("empty summary: %+v", empty)
	}
}

func TestExcessOverPassive(t *testing.T) {
	e := SeedExcess(result(0.45), result(0.20))
	near(t, "excess", e.Value, 0.25)
	if !e.OK || !e.Hit {
		t.Fatalf("excess: %+v", e)
	}
	if e := SeedExcess(result(0.30), result(0.15)); !e.OK || e.Hit {
		t.Fatalf("an excess below the target: %+v", e)
	}
	if e := SeedExcess(result(0.45), missing(ReasonLost, false)); e.OK || e.Hit || e.Value != 0 {
		t.Fatalf("an excess without a passive comparison: %+v", e)
	}
	if e := SeedExcess(missing(ReasonTied, true), result(0.1)); e.OK {
		t.Fatalf("an excess without a feedback comparison: %+v", e)
	}

	feedback := []FamilyResult{result(0.45), result(0.32), result(0.50), missing(ReasonLost, false)}
	passive := []FamilyResult{result(0.20), result(0.15), missing(ReasonMixed, false), result(-0.05)}
	s := SummarizeExcess(feedback, passive)
	equal(t, "paired", [3]int{s.Seeds, s.Paired, s.PairedHits}, [3]int{4, 2, 1})
	near(t, "paired mean", s.PairedMean, 0.21)
	equal(t, "paired interval", s.PairedInterval, Wilson(1, 2))
	// The passive mean is (0.20 + 0.15 − 0.05) / 3 = 0.10.
	near(t, "passive mean", s.PassiveMean, 0.10)
	equal(t, "pooled", [3]int{s.PassiveEligible, s.Pooled, s.PooledHits}, [3]int{3, 3, 3})
	near(t, "pooled mean", s.PooledMean, (0.35+0.22+0.40)/3)

	none := SummarizeExcess(feedback, []FamilyResult{missing(ReasonLost, false)})
	if none.Seeds != 1 || none.Paired != 0 || none.Pooled != 0 || none.PooledInterval.OK {
		t.Fatalf("no passive comparison: %+v", none)
	}
}
