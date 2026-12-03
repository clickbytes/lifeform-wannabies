package analysis

// Independent review (R1): hand-computed cases for the decision quantities.
// Tests that demonstrate a defect are skipped unless REVIEW_FAILING is set.

import (
	"math"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

func reviewSplit(time float64, parent, large, small lineage.Part) lineage.Event {
	return lineage.Event{Time: time, Kind: lineage.Split, Before: []lineage.Part{parent}, After: []lineage.Part{large, small}}
}

// Hand case. Split 1: sisters of 6 and 4 blobs with 4 and 1 founder blobs.
// N = 10, K = 5, share 0.8, null mean 0.6, Var(k1) = 6 (1/2)(1/2)(4/9) = 2/3,
// Var(share) = 2/3 / 25 = 0.0266667, squared deviation 0.04.
// Split 2: sisters of 10 and 10, founder 5 (A) + 5 (B) all in the first.
// N = 20, K = 10, share 1, null mean 0.5, Var(k1) = 10 (1/4)(10/19) = 1.315789,
// Var(share) = 0.01315789, squared deviation 0.25.
// Pooled ratio = (0.04 + 0.25) / (0.0266667 + 0.0131579) = 7.28194.
func TestReviewPartitionByHand(t *testing.T) {
	s1 := SplitPartitions([]lineage.Event{reviewSplit(1,
		lineage.Part{ID: 1, Blobs: 10, Founder: [2]int{10, 0}},
		lineage.Part{ID: 2, Blobs: 6, Founder: [2]int{4, 0}},
		lineage.Part{ID: 3, Blobs: 4, Founder: [2]int{1, 0}})}, nil, MinParentFounder)
	near(t, "share 1", s1[0].Share, 0.8)
	near(t, "expected 1", s1[0].Expected, 0.6)
	near(t, "null 1", s1[0].NullVariance, 2.0/3/25)
	s2 := SplitPartitions([]lineage.Event{reviewSplit(1,
		lineage.Part{ID: 4, Blobs: 20, Founder: [2]int{5, 5}},
		lineage.Part{ID: 5, Blobs: 10, Founder: [2]int{5, 5}},
		lineage.Part{ID: 6, Blobs: 10, Founder: [2]int{0, 0}})}, nil, MinParentFounder)
	near(t, "null 2", s2[0].NullVariance, 10*0.25*10.0/19/100)
	// A seed whose only split has a parent with nine founder blobs: not used.
	s3 := SplitPartitions([]lineage.Event{reviewSplit(1,
		lineage.Part{ID: 7, Blobs: 20, Founder: [2]int{9, 0}},
		lineage.Part{ID: 8, Blobs: 10, Founder: [2]int{9, 0}},
		lineage.Part{ID: 9, Blobs: 10, Founder: [2]int{0, 0}})}, nil, MinParentFounder)
	if s3[0].Used {
		t.Fatalf("parent with 9 founder blobs used")
	}
	r := PartitionRatio([][]Partition{s1, s2, nil, s3}, 1, 2000)
	equal(t, "denominators", [3]int{r.Splits, r.Seeds, r.TotalSeeds}, [3]int{2, 2, 4})
	want := (0.04 + 0.25) / (2.0/3/25 + 10*0.25*10.0/19/100)
	near(t, "ratio", r.Ratio, want)
	t.Logf("ratio %.5f, interval %+v", r.Ratio, r.Interval)
}

// Weighted readout: 2 tight + 1 loose founder blobs, 7 bath blobs of which 3
// tight. w = 10: (20 + 3) / (30 + 7) = 23/37. w = 100: 203/307.
func TestReviewWeightedReadoutByHand(t *testing.T) {
	s := field(20, 0)
	blobs := span(0, 9)
	chain(&s, blobs)
	setOrigin(&s, span(0, 2), network.OriginA)
	setTight(&s, []int32{0, 1, 5, 6, 7})
	g := lineage.Gel{Blobs: blobs}
	r := Readouts(s, g)
	near(t, "w1", r[0], 5.0/10)
	near(t, "w10", r[1], 23.0/37)
	near(t, "w100", r[2], 203.0/307)
}

// Depth on a straight chain of eight blobs one micrometre apart with the two
// central blobs founder blobs: distances 3.5 2.5 1.5 .5 .5 1.5 2.5 3.5,
// mean 2, Rg = sqrt(5.25). All = 2/sqrt(5.25), founder = 0.5/sqrt(5.25).
func TestReviewDepthByHand(t *testing.T) {
	s := field(20, 0)
	blobs := span(0, 7)
	chain(&s, blobs)
	setOrigin(&s, []int32{3, 4}, network.OriginB)
	d := GelDepth(s, lineage.Gel{Blobs: blobs})
	near(t, "all", d.All, 2/math.Sqrt(5.25))
	near(t, "founder", d.FounderMean, 0.5/math.Sqrt(5.25))
	if !d.FounderDeeper || !d.OK {
		t.Fatalf("%+v", d)
	}
	// Decision rule: 3 of 4 gels deeper is not "more than three quarters".
	rec := func(deeper bool, diff float64) DepthRecord {
		return DepthRecord{Measured: true, Depth: Depth{OK: true, FounderDeeper: deeper, All: 1, FounderMean: 1 - diff}}
	}
	sum := SummarizeDepth([][]DepthRecord{{rec(true, 0.1), rec(true, 0.1)}, {rec(true, 0.1), rec(false, -0.05)}})
	if sum.Supported || sum.Deeper != 3 || sum.Gels != 4 {
		t.Fatalf("3 of 4: %+v", sum)
	}
}

// Orientation, ties and the pairing of the excess: a run without a
// comparison on either side is left out of the paired count, never counted
// as a hit or a miss.
func TestReviewExcessPairing(t *testing.T) {
	ok := func(oriented float64) FamilyResult { return FamilyResult{OK: true, Oriented: oriented, Orientation: 1} }
	missing := FamilyResult{Reason: ReasonLost}
	tied := FamilyResult{Tied: true, Reason: ReasonTied, Contrast: Contrast{OK: true, Value: 0.5}}
	feedback := []FamilyResult{ok(0.5), ok(0.25), missing, tied, ok(0.30)}
	passive := []FamilyResult{ok(0.10), missing, ok(0.0), tied, ok(0.2)}
	s := SummarizeExcess(feedback, passive)
	equal(t, "paired", [2]int{s.Paired, s.PairedHits}, [2]int{2, 1}) // 0.4 hit, 0.1 not
	near(t, "paired mean", s.PairedMean, (0.4+0.1)/2)
	equal(t, "pooled", [3]int{s.PassiveEligible, s.Pooled, s.PooledHits}, [3]int{3, 3, 1})
	near(t, "passive mean", s.PassiveMean, 0.1)
	f := SummarizeFamily(feedback)
	equal(t, "family", [4]int{f.Seeds, f.Eligible, f.Tied, f.Hits}, [4]int{5, 3, 1, 3})
	equal(t, "missing", f.Missing, map[string]int{ReasonLost: 1, ReasonTied: 1})
}

// Reading of the sister rule: the protocol says the explanations are
// distinguishable where the passive readout falls toward the bath value
// while the feedback readout stays within 0.10 of the parent, and asks for
// the weights at which the intervals overlap to be reported. CompareSisters
// also requires the two distance intervals not to overlap. Here both stated
// conditions hold and the code still returns not distinguishable.
func TestReviewSisterRuleAddsNonOverlap(t *testing.T) {
	iv := func(low, high float64) Interval { return Interval{Low: low, High: high, OK: true} }
	feedback := SisterSummary{Weight: 1, DistanceInterval: iv(0.03, 0.09)}
	passive := SisterSummary{Weight: 100, DistanceInterval: iv(0.06, 0.20), TowardBathInterval: iv(0.02, 0.10)}
	c := CompareSisters(passive, feedback)
	t.Logf("%+v", c)
	if !c.PassiveFalls || !c.FeedbackStays || !c.Overlap || c.Distinguishable {
		t.Fatalf("unexpected reading: %+v", c)
	}
}

// The same example with the rule as written: the passive readout falls toward
// the bath value and the feedback readout stays within 0.10 of the parent, so
// the as-written reading is distinguishable where the stricter one, which also
// asks the two distance intervals not to overlap, is not.
func TestReviewSisterRuleAsWritten(t *testing.T) {
	iv := func(low, high float64) Interval { return Interval{Low: low, High: high, OK: true} }
	feedback := SisterSummary{Weight: 1, DistanceInterval: iv(0.03, 0.09)}
	passive := SisterSummary{Weight: 100, DistanceInterval: iv(0.06, 0.20), TowardBathInterval: iv(0.02, 0.10)}
	c := CompareSisters(passive, feedback)
	if !c.DistinguishableAsWritten || c.Distinguishable || !c.Overlap {
		t.Fatalf("as written: %+v", c)
	}
	// Disjoint intervals: both readings agree.
	passive.DistanceInterval = iv(0.15, 0.25)
	c = CompareSisters(passive, feedback)
	if !c.DistinguishableAsWritten || !c.Distinguishable {
		t.Fatalf("disjoint: %+v", c)
	}
	// The passive readout does not fall toward the bath value: neither reading holds.
	passive.TowardBathInterval = iv(-0.02, 0.10)
	c = CompareSisters(passive, feedback)
	if c.DistinguishableAsWritten || c.Distinguishable {
		t.Fatalf("passive does not fall: %+v", c)
	}
	// The feedback readout leaves 0.10 of the parent: neither holds.
	passive.TowardBathInterval = iv(0.02, 0.10)
	feedback.DistanceInterval = iv(0.03, 0.12)
	c = CompareSisters(passive, feedback)
	if c.DistinguishableAsWritten {
		t.Fatalf("feedback leaves the parent: %+v", c)
	}
	// Without an interval nothing is decided.
	if c = CompareSisters(SisterSummary{Weight: 1}, feedback); c.DistinguishableAsWritten || c.Comparable {
		t.Fatalf("no interval: %+v", c)
	}
}
