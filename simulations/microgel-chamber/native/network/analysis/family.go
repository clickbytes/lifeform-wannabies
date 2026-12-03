package analysis

import "github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"

// Reasons for a missing family comparison, as the protocol lists them.
const (
	ReasonTied        = "tied founders"           // the founders start with the same tight fraction, so there is no direction
	ReasonLost        = "lost lineage"            // a family has no living gel and none of its gels merged into a living one
	ReasonMixed       = "mixed ancestry"          // a family lives on only in gels of mixed ancestry
	ReasonNotEligible = "no eligible descendants" // a family has living gels, none with two splits and at most 10% founder blobs
)

// FamilyResult is the family comparison of one run, taken at its last observation.
type FamilyResult struct {
	// Founders is FounderPacking of the first snapshot.
	Founders [2]float64 `json:"founder_packing"`
	// Tied is true when the two founders start with exactly the same tight fraction.
	Tied bool `json:"tied"`
	// Orientation is +1 when founder A starts tighter than B, −1 when looser, 0 when tied.
	Orientation int      `json:"orientation"`
	Contrast    Contrast `json:"contrast"`
	// Oriented is Orientation × Contrast.Value: positive when the eligible
	// descendants differ in the direction their founders did.
	Oriented float64 `json:"oriented"`
	// OK is true when both families have eligible gels and the founders are not tied.
	OK bool `json:"ok"`
	// Reason is empty when OK. Otherwise it is the reason the comparison is
	// missing. When both families lack eligible gels for different reasons,
	// the one given is the first of lost lineage, mixed ancestry and no
	// eligible descendants. Tied founders is given only when both families
	// have eligible gels. Tied itself is reported for every run.
	Reason string `json:"reason"`
	// ReasonA and ReasonB are the reason for each family, empty when it has eligible gels.
	ReasonA string `json:"reason_a"`
	ReasonB string `json:"reason_b"`
}

// FamilyReason says why a family has no eligible gel at the tracker's latest
// observation, or returns the empty string when it has one.
func FamilyReason(t *lineage.Tracker, family int) string {
	alive, mixed := false, false
	for _, g := range t.Gels() {
		switch {
		case g.Family == family && Eligible(g):
			return ""
		case g.Family == family:
			alive = true
		case g.Family == lineage.FamilyMixed && t.Descends(g.ID, family):
			mixed = true
		}
	}
	switch {
	case alive:
		return ReasonNotEligible
	case mixed:
		return ReasonMixed
	}
	return ReasonLost
}

// Family compares the families at the tracker's latest observation and
// orients the contrast by the founders' initial tight fractions.
func Family(founders [2]float64, t *lineage.Tracker) FamilyResult {
	r := FamilyResult{Founders: founders, Contrast: FamilyContrast(t.Gels())}
	switch {
	case founders[0] > founders[1]:
		r.Orientation = 1
	case founders[0] < founders[1]:
		r.Orientation = -1
	default:
		r.Tied = true
	}
	r.ReasonA = FamilyReason(t, lineage.FamilyA)
	r.ReasonB = FamilyReason(t, lineage.FamilyB)
	r.OK = r.Contrast.OK && !r.Tied
	if r.Contrast.OK {
		r.Oriented = float64(r.Orientation) * r.Contrast.Value
	}
	switch {
	case r.OK:
	case r.Contrast.OK:
		r.Reason = ReasonTied
	default:
		for _, reason := range []string{ReasonLost, ReasonMixed, ReasonNotEligible} {
			if r.ReasonA == reason || r.ReasonB == reason {
				r.Reason = reason
				break
			}
		}
	}
	return r
}

// FamilySummary counts the family comparisons of one condition across seeds.
// The target is applied to the oriented contrast itself, with no passive value
// taken away, so the same count can be made under feedback and under passive
// recruitment.
type FamilySummary struct {
	Seeds    int `json:"seeds"`
	Eligible int `json:"eligible_seeds"` // seeds with a comparison (FamilyResult.OK)
	Tied     int `json:"tied_founders"`  // seeds with tied founders, eligible gels or not
	// Missing counts the seeds without a comparison by FamilyResult.Reason.
	Missing map[string]int `json:"missing"`
	// Hits is the number of eligible seeds whose oriented contrast reaches
	// Target, with the Wilson interval of Hits out of Eligible.
	Hits        int      `json:"target_hits"`
	HitInterval Interval `json:"target_hit_interval"`
	// MeanOriented and MedianOriented describe the eligible seeds.
	MeanOriented   float64 `json:"mean_oriented"`
	MedianOriented float64 `json:"median_oriented"`
}

// SummarizeFamily counts the comparisons of the runs of one condition.
func SummarizeFamily(runs []FamilyResult) FamilySummary {
	s := FamilySummary{Seeds: len(runs), Missing: map[string]int{}}
	var oriented []float64
	for _, r := range runs {
		if r.Tied {
			s.Tied++
		}
		if !r.OK {
			s.Missing[r.Reason]++
			continue
		}
		s.Eligible++
		oriented = append(oriented, r.Oriented)
		if r.Oriented >= Target {
			s.Hits++
		}
	}
	s.HitInterval = Wilson(s.Hits, s.Eligible)
	s.MeanOriented, s.MedianOriented = mean(oriented), Median(oriented)
	return s
}

// Excess is the oriented excess of a feedback run over a passive value.
type Excess struct {
	Value float64 `json:"value"`
	OK    bool    `json:"ok"`  // both comparisons exist
	Hit   bool    `json:"hit"` // OK and Value reaches Target
}

// SeedExcess takes the passive run of the same seed as the passive value:
// the oriented contrast under feedback minus the oriented contrast of the
// passive run. In the network model that run is a separate trajectory, a
// control and not a matched history, so each run is oriented by its own founders.
func SeedExcess(feedback, passive FamilyResult) Excess {
	if !feedback.OK || !passive.OK {
		return Excess{}
	}
	v := feedback.Oriented - passive.Oriented
	return Excess{Value: v, OK: true, Hit: v >= Target}
}

// ExcessSummary compares the feedback runs of a condition with passive runs.
type ExcessSummary struct {
	Seeds int `json:"seeds"` // seeds with a feedback run and a passive run
	// Paired takes the passive run of the same seed as the passive value.
	Paired         int      `json:"paired_seeds"` // seeds where both runs have a comparison
	PairedHits     int      `json:"paired_target_hits"`
	PairedInterval Interval `json:"paired_target_hit_interval"`
	PairedMean     float64  `json:"paired_mean_excess"`
	// Pooled takes the mean oriented contrast of all eligible passive seeds
	// as the passive value, which treats the passive runs as the control
	// distribution the protocol describes.
	PassiveEligible int      `json:"passive_eligible_seeds"`
	PassiveMean     float64  `json:"passive_mean_oriented"`
	Pooled          int      `json:"pooled_seeds"` // eligible feedback seeds, when a passive mean exists
	PooledHits      int      `json:"pooled_target_hits"`
	PooledInterval  Interval `json:"pooled_target_hit_interval"`
	PooledMean      float64  `json:"pooled_mean_excess"`
}

// SummarizeExcess takes the feedback and passive runs of the same seeds, in
// the same order.
func SummarizeExcess(feedback, passive []FamilyResult) ExcessSummary {
	s := ExcessSummary{Seeds: min(len(feedback), len(passive))}
	var paired, control []float64
	for i := 0; i < s.Seeds; i++ {
		if e := SeedExcess(feedback[i], passive[i]); e.OK {
			paired = append(paired, e.Value)
			if e.Hit {
				s.PairedHits++
			}
		}
	}
	for _, p := range passive {
		if p.OK {
			control = append(control, p.Oriented)
		}
	}
	s.Paired, s.PairedMean = len(paired), mean(paired)
	s.PairedInterval = Wilson(s.PairedHits, s.Paired)
	s.PassiveEligible, s.PassiveMean = len(control), mean(control)
	if len(control) > 0 {
		var pooled []float64
		for _, f := range feedback {
			if f.OK {
				v := f.Oriented - s.PassiveMean
				pooled = append(pooled, v)
				if v >= Target {
					s.PooledHits++
				}
			}
		}
		s.Pooled, s.PooledMean = len(pooled), mean(pooled)
		s.PooledInterval = Wilson(s.PooledHits, s.Pooled)
	}
	return s
}

// mean returns the mean of the values, or 0 for none.
func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}
