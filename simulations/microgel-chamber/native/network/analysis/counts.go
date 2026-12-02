package analysis

import (
	"sort"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// Counts the protocol's clarifications ask to be reported beside the outcomes:
// mergers by kind (clarification 1), the range of split counts among eligible
// gels (6), founder blobs in sisters beyond the two largest (3), the follow
// time of core-poor sisters and the foreign founder blobs left in a family.

// MergerKinds counts the mergers of a run by the families of their source gels.
//
// The families are those of the source gels at the merger, as the tracker
// records them (Tracker.Gel(id).Family; a family does not change while a gel
// lives). A merger of several gels is classified by the set of families
// present among its sources, in this order:
//
//  1. any source of FamilyMixed: MixedGel (an already mixed gel is involved);
//  2. sources of both A and B (with or without bath gels): AWithB;
//  3. a source of A or B and a source from the bath (FamilyNew): FounderWithBath;
//  4. only bath sources: BathOnly;
//  5. anything else, which is gels of a single founder family only (two
//     lineages of A, say), and any merger with a source of unknown family
//     (not seen in tracker output), which is checked right after 1.
//
// The five counts add up to the number of merge events.
type MergerKinds struct {
	FounderWithBath int `json:"founder_with_bath"`
	AWithB          int `json:"a_with_b"`
	MixedGel        int `json:"mixed_gel_involved"`
	BathOnly        int `json:"bath_only"`
	Other           int `json:"other"`
}

// Total is the number of mergers counted.
func (m MergerKinds) Total() int {
	return m.FounderWithBath + m.AWithB + m.MixedGel + m.BathOnly + m.Other
}

// Add adds another count to this one.
func (m *MergerKinds) Add(o MergerKinds) {
	m.FounderWithBath += o.FounderWithBath
	m.AWithB += o.AWithB
	m.MixedGel += o.MixedGel
	m.BathOnly += o.BathOnly
	m.Other += o.Other
}

// CountMergers classifies every merge among the events. family gives the
// family of a gel by ID.
func CountMergers(events []lineage.Event, family func(id int) int) MergerKinds {
	var m MergerKinds
	for _, e := range events {
		if e.Kind != lineage.Merge {
			continue
		}
		var a, b, bath, mixed, unknown bool
		for _, p := range e.Before {
			switch family(p.ID) {
			case lineage.FamilyA:
				a = true
			case lineage.FamilyB:
				b = true
			case lineage.FamilyNew:
				bath = true
			case lineage.FamilyMixed:
				mixed = true
			default:
				unknown = true
			}
		}
		switch {
		case mixed:
			m.MixedGel++
		case unknown:
			m.Other++
		case a && b:
			m.AWithB++
		case (a || b) && bath:
			m.FounderWithBath++
		case bath && !a && !b:
			m.BathOnly++
		default:
			m.Other++
		}
	}
	return m
}

// Range describes a list of numbers: how many, and their smallest, median and
// largest. With N = 0 the other values are zero and mean nothing.
type Range struct {
	N      int     `json:"n"`
	Min    float64 `json:"min"`
	Median float64 `json:"median"`
	Max    float64 `json:"max"`
}

// RangeOf summarizes the values.
func RangeOf(values []float64) Range {
	if len(values) == 0 {
		return Range{}
	}
	r := Range{N: len(values), Min: values[0], Max: values[0], Median: Median(values)}
	for _, v := range values {
		r.Min, r.Max = min(r.Min, v), max(r.Max, v)
	}
	return r
}

// EligibleGenerations lists, in ascending order, the number of splits in the
// lineage (Gel.Generation) of every gel that enters the family comparison.
// The result is empty, not nil, when there is none.
func EligibleGenerations(gels []lineage.Gel) []int {
	out := []int{}
	for _, g := range gels {
		if Eligible(g) {
			out = append(out, g.Generation)
		}
	}
	sort.Ints(out)
	return out
}

// GenerationRange summarizes lists of EligibleGenerations pooled.
func GenerationRange(lists ...[]int) Range {
	var values []float64
	for _, l := range lists {
		for _, g := range l {
			values = append(values, float64(g))
		}
	}
	return RangeOf(values)
}

// Foreign counts founder material held by a gel of the other founder family:
// the living gels of family A with at least one blob of origin B, plus the
// gels of family B with at least one blob of origin A, and the number of such
// blobs. Gels of the other families are not counted.
type Foreign struct {
	Gels  int `json:"gels"`
	Blobs int `json:"blobs"`
}

// ForeignFounder counts the foreign founder blobs of the gels.
func ForeignFounder(gels []lineage.Gel) Foreign {
	var f Foreign
	for _, g := range gels {
		var n int
		switch g.Family {
		case lineage.FamilyA:
			n = g.Founder[1]
		case lineage.FamilyB:
			n = g.Founder[0]
		}
		if n > 0 {
			f.Gels++
			f.Blobs += n
		}
	}
	return f
}

// Founder blob accounting of a split, as Partition.Accounting gives it.
const (
	AccountTwoLargest     = "two_largest"      // every founder blob of the parent that is found again is in the two largest sisters
	AccountFurther        = "further"          // some are in sisters beyond the two largest
	AccountLost           = "lost"             // some are in no sister
	AccountFurtherAndLost = "further_and_lost" // both
)

// Accounting says where the parent's founder blobs went. Blobs counted per
// origin: Further is what the sisters beyond the two largest hold, and Lost is
// what the parent held at its last observation and no sister holds at the
// first observation of the split (a surplus of one origin in the sisters does
// not offset a loss of the other).
func (p Partition) Accounting() string {
	further := p.Further[0]+p.Further[1] > 0
	lost := p.Lost[0]+p.Lost[1] > 0
	switch {
	case further && lost:
		return AccountFurtherAndLost
	case further:
		return AccountFurther
	case lost:
		return AccountLost
	}
	return AccountTwoLargest
}

// PartitionAccounting counts where the founder blobs of the parents went,
// over the splits of one condition. Qualifying splits are those of parents
// with at least ten founder blobs.
type PartitionAccounting struct {
	Splits     int `json:"splits"`
	Qualifying int `json:"qualifying_splits"`
	// Among the qualifying splits, by Partition.Accounting.
	TwoLargest     int `json:"two_largest"`
	Further        int `json:"further"`
	Lost           int `json:"lost"`
	FurtherAndLost int `json:"further_and_lost"`
	// WithFurther counts the qualifying splits where sisters beyond the two
	// largest held founder blobs (Further + FurtherAndLost), and UsedWithFurther
	// those that were also used in the variance ratio. FurtherBlobs is the
	// number of such founder blobs.
	WithFurther     int `json:"with_further_founder_blobs"`
	UsedWithFurther int `json:"used_with_further_founder_blobs"`
	FurtherBlobs    int `json:"further_founder_blobs"`
}

// SummarizeAccounting counts the splits of the runs of one condition.
func SummarizeAccounting(bySeed [][]Partition) PartitionAccounting {
	var s PartitionAccounting
	for _, partitions := range bySeed {
		for _, p := range partitions {
			s.Splits++
			if !p.Qualifies {
				continue
			}
			s.Qualifying++
			switch p.Accounting() {
			case AccountTwoLargest:
				s.TwoLargest++
			case AccountFurther:
				s.Further++
			case AccountLost:
				s.Lost++
			case AccountFurtherAndLost:
				s.FurtherAndLost++
			}
			if n := p.Further[0] + p.Further[1]; n > 0 {
				s.WithFurther++
				s.FurtherBlobs += n
				if p.Used {
					s.UsedWithFurther++
				}
			}
		}
	}
	return s
}

// PoorEnds counts the core-poor sisters by how their record ended.
type PoorEnds struct {
	Split       int `json:"split"`
	Merge       int `json:"merge"`
	Dissolution int `json:"dissolution"`
	EndOfRun    int `json:"end_of_run"`
}

// PoorSummary describes how long the core-poor sisters of one condition were
// followed. The follow time is the time of the last observation that held the
// sister minus the time of the observation where the split was first seen.
type PoorSummary struct {
	Pairs int      `json:"pairs"`
	Ends  PoorEnds `json:"ended_by"`
	// FollowTime is the range of the follow time in seconds over all pairs.
	FollowTime Range `json:"follow_time_s"`
	// ReadAtSplit counts the pairs whose core-poor readout is that of the
	// split observation itself (follow time zero).
	ReadAtSplit int `json:"read_at_split_observation"`
}

// SummarizePoor describes the core-poor sisters of the runs of one condition.
func SummarizePoor(bySeed [][]SisterRecord) PoorSummary {
	var s PoorSummary
	var times []float64
	for _, records := range bySeed {
		for _, r := range records {
			s.Pairs++
			switch r.Poor.End {
			case EndSplit:
				s.Ends.Split++
			case EndMerge:
				s.Ends.Merge++
			case EndDissolution:
				s.Ends.Dissolution++
			case EndOfRun:
				s.Ends.EndOfRun++
			}
			follow := r.Poor.Time - r.Time
			times = append(times, follow)
			if follow == 0 {
				s.ReadAtSplit++
			}
		}
	}
	s.FollowTime = RangeOf(times)
	return s
}
