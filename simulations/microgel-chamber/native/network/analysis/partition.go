package analysis

import (
	"sort"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// MinParentFounder is the number of founder blobs a parent must hold for its
// split to enter the partition and core-poor sister outcomes.
const MinParentFounder = 10

// Partition describes how one split divided the parent's founder blobs.
//
// Rules the protocol leaves open:
//
//   - Founder blobs of both origins count together.
//   - The parent is counted at its last observation before the split, and the
//     sisters at the observation where the split is first seen. Blobs gained
//     or lost in between are not corrected for.
//   - A split into more than two gels is reduced to its two largest sisters
//     (ties: the lower ID first). Sisters says how many there were.
//   - A split is clean when no sister is also the product of a merger in the
//     same interval. Only clean splits are used, because a merged sister
//     holds another gel's blobs.
//   - The null is taken given the two sisters: of the N = n1 + n2 blobs they
//     hold, K = k1 + k2 are founder blobs, and the larger sister draws n1 of
//     the N without replacement. Share is k1 / K, the part of the sisters'
//     founder blobs in the larger sister. Its null mean is n1 / N and its null
//     variance the hypergeometric variance of k1 divided by K². The smaller
//     sister's share is one minus this, with the same variance.
type Partition struct {
	Time   float64      `json:"time_s"`
	Family int          `json:"family"` // the parent's family, −1 when unknown
	Parent lineage.Part `json:"parent"`
	// Sisters is the number of gels after the split. Large and Small are the
	// two largest.
	Sisters int          `json:"sisters"`
	Large   lineage.Part `json:"large"`
	Small   lineage.Part `json:"small"`
	Clean   bool         `json:"clean"`
	// Qualifies is true when the parent held at least the minimum number of
	// founder blobs. Used is true when the split also is clean and its two
	// sisters hold at least one founder blob, so that it enters VarianceRatio.
	Qualifies bool `json:"qualifies"`
	Used      bool `json:"used"`
	// Share, Expected and NullVariance are as described above, and are zero
	// when the two sisters hold no founder blob.
	Share        float64 `json:"share"`
	Expected     float64 `json:"expected"`
	NullVariance float64 `json:"null_variance"`
	// Further is the number of founder blobs of origin A and B held by the
	// sisters beyond the two largest, and Lost the number the parent held at
	// its last observation that no sister holds (per origin, never negative).
	// They do not change Used or the share. See Accounting.
	Further [2]int `json:"further_founder"`
	Lost    [2]int `json:"lost_founder"`
}

// partFounder is the number of founder blobs of either origin in a part.
func partFounder(p lineage.Part) int { return p.Founder[0] + p.Founder[1] }

// twoLargest returns the two largest parts, the larger first. Ties go to the lower ID.
func twoLargest(parts []lineage.Part) (lineage.Part, lineage.Part) {
	sorted := append([]lineage.Part(nil), parts...)
	sort.SliceStable(sorted, func(a, b int) bool {
		if sorted[a].Blobs != sorted[b].Blobs {
			return sorted[a].Blobs > sorted[b].Blobs
		}
		return sorted[a].ID < sorted[b].ID
	})
	return sorted[0], sorted[1]
}

// mergeProducts returns the IDs of the gels made by mergers.
func mergeProducts(events []lineage.Event) map[int]bool {
	merged := map[int]bool{}
	for _, e := range events {
		if e.Kind == lineage.Merge {
			for _, p := range e.After {
				merged[p.ID] = true
			}
		}
	}
	return merged
}

// SplitPartitions returns one record for every split among the events, in
// their order. The events must include the mergers of the same observations,
// which decide whether a split is clean. family gives the family of a gel by
// ID and may be nil. minFounder is the protocol's ten founder blobs
// (MinParentFounder).
func SplitPartitions(events []lineage.Event, family func(id int) int, minFounder int) []Partition {
	merged := mergeProducts(events)
	out := []Partition{}
	for _, e := range events {
		if e.Kind != lineage.Split || len(e.Before) != 1 || len(e.After) < 2 {
			continue
		}
		p := Partition{Time: e.Time, Family: -1, Parent: e.Before[0], Sisters: len(e.After), Clean: true}
		if family != nil {
			p.Family = family(p.Parent.ID)
		}
		for _, sister := range e.After {
			if merged[sister.ID] {
				p.Clean = false
			}
		}
		p.Large, p.Small = twoLargest(e.After)
		p.Qualifies = partFounder(p.Parent) >= minFounder
		n, k := p.Large.Blobs+p.Small.Blobs, partFounder(p.Large)+partFounder(p.Small)
		if k > 0 {
			p.Share = float64(partFounder(p.Large)) / float64(k)
			p.Expected = float64(p.Large.Blobs) / float64(n)
			p.NullVariance = HypergeometricVariance(n, k, p.Large.Blobs) / float64(k*k)
		}
		var held [2]int
		for _, sister := range e.After {
			for o := range held {
				held[o] += sister.Founder[o]
			}
			if sister.ID != p.Large.ID && sister.ID != p.Small.ID {
				p.Further[0] += sister.Founder[0]
				p.Further[1] += sister.Founder[1]
			}
		}
		for o := range held {
			p.Lost[o] = max(0, p.Parent.Founder[o]-held[o])
		}
		p.Used = p.Qualifies && p.Clean && k > 0
		out = append(out, p)
	}
	return out
}

// VarianceRatio is the partition outcome of one condition: the variance of
// the founder share across splits against its hypergeometric null.
type VarianceRatio struct {
	// Splits is the number of splits used, from Seeds seeds, out of
	// TotalSeeds given. Every used split has its own parent gel, because a
	// gel's ID ends when it splits.
	Splits     int `json:"splits"`
	Seeds      int `json:"seeds"`
	TotalSeeds int `json:"total_seeds"`
	// Observed is the mean squared deviation of the share from its null mean
	// and Null the mean null variance, over the used splits. Ratio is
	// Observed / Null: about one under random allocation, above one when the
	// sisters receive more unequal shares than chance gives.
	Observed float64 `json:"observed_variance"`
	Null     float64 `json:"null_variance"`
	Ratio    float64 `json:"ratio"`
	OK       bool    `json:"ok"` // false without a split of positive null variance
	// Interval is the 95% percentile bootstrap interval of Ratio. Whole seeds
	// are resampled, among the seeds that have a used split.
	Interval  Interval `json:"interval"`
	Resamples int      `json:"resamples"`
	// Supported is the protocol's decision rule: the interval lies above one.
	Supported bool `json:"unequal_partition_supported"`
}

// PartitionRatio takes the partitions of each seed of one condition. The
// result is the same for the same partitions, bootstrap seed and number of resamples.
func PartitionRatio(bySeed [][]Partition, bootSeed uint64, resamples int) VarianceRatio {
	out := VarianceRatio{TotalSeeds: len(bySeed), Resamples: resamples}
	// Sums of squared deviation and of null variance for each seed with a used split.
	var deviation, null []float64
	for _, partitions := range bySeed {
		var d, v float64
		used := 0
		for _, p := range partitions {
			if p.Used {
				used++
				d += (p.Share - p.Expected) * (p.Share - p.Expected)
				v += p.NullVariance
			}
		}
		if used > 0 {
			out.Splits += used
			deviation, null = append(deviation, d), append(null, v)
		}
	}
	out.Seeds = len(deviation)
	var d, v float64
	for i := range deviation {
		d += deviation[i]
		v += null[i]
	}
	if out.Splits == 0 || v <= 0 {
		return out
	}
	out.Observed, out.Null = d/float64(out.Splits), v/float64(out.Splits)
	out.Ratio, out.OK = d/v, true
	out.Interval = bootstrap(out.Seeds, bootSeed, resamples, func(pick []int) (float64, bool) {
		var d, v float64
		for _, i := range pick {
			d += deviation[i]
			v += null[i]
		}
		return d / v, v > 0
	})
	out.Supported = out.Interval.OK && out.Interval.Low > 1
	return out
}
