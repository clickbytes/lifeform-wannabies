package analysis

import (
	"math"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// Weights are the readout weights of founder blobs the protocol compares.
var Weights = [3]float64{1, 10, 100}

// Limits of the core-poor sister outcome.
const (
	RichShare = 0.80 // share of the parent's founder blobs that makes a sister core-rich
	Within    = 0.10 // a readout this close to the parent's has stayed with it
)

// WeightedReadout is the tight fraction of a gel when each founder blob
// counts w times:
//
//	(w × tight founder blobs + tight other blobs) / (w × founder blobs + other blobs)
//
// Founder blobs are those of origin A or B. With w = 1 it is Gel.Tight. The
// gel must come from the given snapshot. An empty gel gives 0.
func WeightedReadout(s network.Snapshot, g lineage.Gel, w float64) float64 {
	c := countTight(s, g)
	return c.readout(w)
}

// Readouts returns the weighted readout at each of Weights.
func Readouts(s network.Snapshot, g lineage.Gel) [3]float64 {
	c := countTight(s, g)
	var out [3]float64
	for i, w := range Weights {
		out[i] = c.readout(w)
	}
	return out
}

// tightCount holds the blobs of a gel by founder origin and packing.
type tightCount struct {
	founder, founderTight, other, otherTight int
}

func countTight(s network.Snapshot, g lineage.Gel) tightCount {
	var c tightCount
	for _, b := range g.Blobs {
		blob := s.Blobs[b]
		switch {
		case IsFounder(blob.Origin) && blob.Tight:
			c.founder++
			c.founderTight++
		case IsFounder(blob.Origin):
			c.founder++
		case blob.Tight:
			c.other++
			c.otherTight++
		default:
			c.other++
		}
	}
	return c
}

func (c tightCount) readout(w float64) float64 {
	weight := w*float64(c.founder) + float64(c.other)
	if weight <= 0 {
		return 0
	}
	return (w*float64(c.founderTight) + float64(c.otherTight)) / weight
}

// Ways a followed sister's record can end.
const (
	EndOfRun       = "end of run"
	EndSplit       = lineage.Split
	EndMerge       = lineage.Merge
	EndDissolution = lineage.Dissolution
)

// Followed is a sister at the last observation that contained it.
type Followed struct {
	ID int `json:"id"`
	// AtSplit is the sister where the split was first seen.
	AtSplit lineage.Part `json:"at_split"`
	// End says what ended the record, Time when it was last seen, and Blobs
	// and Founder what it held then.
	End     string  `json:"end"`
	Time    float64 `json:"time_s"`
	Blobs   int     `json:"blobs"`
	Founder [2]int  `json:"founder"`
	// Readout is the weighted readout at each of Weights at that time.
	Readout [3]float64 `json:"readout"`
}

// SisterRecord is one split with a core-rich and a core-poor sister.
type SisterRecord struct {
	Time   float64      `json:"time_s"` // observation where the split was first seen
	Family int          `json:"family"` // the parent's family
	Parent lineage.Part `json:"parent"`
	// ParentReadout is the parent's weighted readout at each of Weights at
	// its last observation before the split.
	ParentReadout [3]float64 `json:"parent_readout"`
	Rich          Followed   `json:"rich"`
	Poor          Followed   `json:"poor"`
}

// SisterObserver collects the core-poor sister outcome while a run is observed.
//
// Rules the protocol leaves open:
//
//   - The splits considered are those of the partition outcome: a clean split
//     of a parent holding at least ten founder blobs (both origins), reduced
//     to its two largest sisters.
//   - A sister is core-rich when it holds at least 80% of the number of
//     founder blobs the parent held at its last observation. The other of the
//     two is core-poor. When both would qualify, which needs founder blobs
//     gained during the split, the one with more founder blobs is core-rich.
//   - A sister is followed while its ID lives. Its record ends at its next
//     split, as the protocol says, and also at a merger or a dissolution,
//     which equally end the gel as a body with one history. The readout kept
//     is that of the last observation that contained it, which may be the
//     observation of the split itself. End says which of these happened.
//   - The parent's readout is taken at its last observation, one interval
//     before the split is seen.
type SisterObserver struct {
	minFounder int
	last       map[int]lastSeen // latest readouts of every gel seen
	ended      map[int]string   // how each ended gel ended
	records    []SisterRecord
}

type lastSeen struct {
	time    float64
	blobs   int
	founder [2]int
	readout [3]float64
}

// NewSisterObserver returns an observer for one run. minFounder is the number
// of founder blobs a parent must hold (MinParentFounder in the protocol).
func NewSisterObserver(minFounder int) *SisterObserver {
	return &SisterObserver{minFounder: minFounder, last: map[int]lastSeen{}, ended: map[int]string{}}
}

// Observe must be called after every Tracker.Observe with the same snapshot
// and the events that call returned.
func (o *SisterObserver) Observe(s network.Snapshot, t *lineage.Tracker, events []lineage.Event) {
	// The parents' readouts in o.last are still those of the previous observation.
	for _, e := range events {
		for _, p := range e.Before {
			// A gel that both split and merged ended by its split.
			if o.ended[p.ID] != EndSplit {
				o.ended[p.ID] = e.Kind
			}
		}
	}
	family := func(id int) int {
		g, _ := t.Gel(id)
		return g.Family
	}
	for _, p := range SplitPartitions(events, family, o.minFounder) {
		if !p.Qualifies || !p.Clean {
			continue
		}
		rich, poor := p.Large, p.Small
		if partFounder(poor) > partFounder(rich) {
			rich, poor = poor, rich
		}
		// k >= 0.8 K in whole numbers.
		if 5*partFounder(rich) < 4*partFounder(p.Parent) {
			continue
		}
		o.records = append(o.records, SisterRecord{
			Time: p.Time, Family: p.Family, Parent: p.Parent,
			ParentReadout: o.last[p.Parent.ID].readout,
			Rich:          Followed{ID: rich.ID, AtSplit: rich},
			Poor:          Followed{ID: poor.ID, AtSplit: poor},
		})
	}
	for _, g := range t.Gels() {
		o.last[g.ID] = lastSeen{time: s.Time, blobs: len(g.Blobs), founder: g.Founder, readout: Readouts(s, g)}
	}
}

// Records returns the sister pairs seen so far, in the order of their splits,
// each sister with its latest record.
func (o *SisterObserver) Records() []SisterRecord {
	out := make([]SisterRecord, len(o.records))
	for i, r := range o.records {
		r.Rich, r.Poor = o.follow(r.Rich), o.follow(r.Poor)
		out[i] = r
	}
	return out
}

func (o *SisterObserver) follow(f Followed) Followed {
	last := o.last[f.ID]
	f.Time, f.Blobs, f.Founder, f.Readout = last.time, last.blobs, last.founder, last.readout
	f.End = EndOfRun
	if end, ok := o.ended[f.ID]; ok {
		f.End = end
	}
	return f
}

// SisterSummary describes the core-poor sisters of one condition at one weight.
type SisterSummary struct {
	Weight float64 `json:"weight"`
	Pairs  int     `json:"pairs"`
	Seeds  int     `json:"seeds"` // seeds with at least one pair
	// Mean readouts of the parents, the core-rich and the core-poor sisters.
	MeanParent float64 `json:"mean_parent"`
	MeanRich   float64 `json:"mean_rich"`
	MeanPoor   float64 `json:"mean_poor"`
	// Distance is the mean of |core-poor − parent| and Drift the mean of
	// core-poor − parent.
	Distance         float64  `json:"mean_distance_from_parent"`
	DistanceInterval Interval `json:"distance_interval"`
	Drift            float64  `json:"mean_poor_minus_parent"`
	// TowardBath is the mean of |parent − bath| − |core-poor − bath|: positive
	// when the core-poor sisters end nearer the bath value than their parents were.
	TowardBath         float64  `json:"mean_shift_toward_bath"`
	TowardBathInterval Interval `json:"shift_toward_bath_interval"`
	// Within counts the pairs whose core-poor sister ended within 0.10 of the parent.
	Within int `json:"pairs_within_0.10"`
}

// SummarizeSisters takes the sister records of each seed of one condition and
// the index of a weight in Weights. bath is the tight fraction passive
// recruitment gives (network.BathPreference). The intervals are 95% percentile
// bootstrap intervals that resample whole seeds, among those with a pair.
func SummarizeSisters(bySeed [][]SisterRecord, weight int, bath float64, bootSeed uint64, resamples int) SisterSummary {
	out := SisterSummary{Weight: Weights[weight]}
	// Sums for each seed with a pair.
	type sums struct{ n, distance, toward float64 }
	var seeds []sums
	var parent, rich, poor, drift float64
	for _, records := range bySeed {
		if len(records) == 0 {
			continue
		}
		var s sums
		for _, r := range records {
			a, b := r.ParentReadout[weight], r.Poor.Readout[weight]
			s.n++
			s.distance += math.Abs(b - a)
			s.toward += math.Abs(a-bath) - math.Abs(b-bath)
			parent += a
			poor += b
			rich += r.Rich.Readout[weight]
			drift += b - a
			if math.Abs(b-a) <= Within {
				out.Within++
			}
		}
		out.Pairs += len(records)
		seeds = append(seeds, s)
	}
	out.Seeds = len(seeds)
	if out.Pairs == 0 {
		return out
	}
	n := float64(out.Pairs)
	out.MeanParent, out.MeanRich, out.MeanPoor, out.Drift = parent/n, rich/n, poor/n, drift/n
	var distance, toward float64
	for _, s := range seeds {
		distance += s.distance
		toward += s.toward
	}
	out.Distance, out.TowardBath = distance/n, toward/n
	pooled := func(value func(sums) float64) func([]int) (float64, bool) {
		return func(pick []int) (float64, bool) {
			var sum, n float64
			for _, i := range pick {
				sum += value(seeds[i])
				n += seeds[i].n
			}
			return sum / n, n > 0
		}
	}
	out.DistanceInterval = bootstrap(len(seeds), bootSeed, resamples, pooled(func(s sums) float64 { return s.distance }))
	out.TowardBathInterval = bootstrap(len(seeds), bootSeed, resamples, pooled(func(s sums) float64 { return s.toward }))
	return out
}

// SisterComparison sets the passive readout at one weight against the
// feedback readout at unit weight.
type SisterComparison struct {
	Weight float64 `json:"weight"` // of the passive readout
	// Overlap is true when the two intervals of the mean distance from the
	// parent share a point. It is false when either is missing.
	Overlap bool `json:"intervals_overlap"`
	// PassiveFalls is true when the interval of the passive shift toward the
	// bath value lies above zero. FeedbackStays is true when the interval of
	// the feedback distance from the parent lies at or below 0.10.
	PassiveFalls  bool `json:"passive_falls_toward_bath"`
	FeedbackStays bool `json:"feedback_stays_within_0.10"`
	// Distinguishable is the protocol's rule as read here: PassiveFalls,
	// FeedbackStays and no overlap. Comparable is false when either side
	// lacks an interval, and then nothing is decided.
	Comparable      bool `json:"comparable"`
	Distinguishable bool `json:"distinguishable"`
	// DistinguishableAsWritten is the protocol's rule exactly as written,
	// without the non-overlap condition: Comparable, PassiveFalls and
	// FeedbackStays. Distinguishable implies it. Report both.
	DistinguishableAsWritten bool `json:"distinguishable_as_written"`
}

// CompareSisters applies the decision rule to a passive summary at some
// weight and the feedback summary at unit weight.
func CompareSisters(passive, feedback SisterSummary) SisterComparison {
	c := SisterComparison{Weight: passive.Weight}
	c.Comparable = passive.DistanceInterval.OK && passive.TowardBathInterval.OK && feedback.DistanceInterval.OK
	if !c.Comparable {
		return c
	}
	c.Overlap = passive.DistanceInterval.Overlaps(feedback.DistanceInterval)
	c.PassiveFalls = passive.TowardBathInterval.Low > 0
	c.FeedbackStays = feedback.DistanceInterval.High <= Within
	c.Distinguishable = c.PassiveFalls && c.FeedbackStays && !c.Overlap
	c.DistinguishableAsWritten = c.PassiveFalls && c.FeedbackStays
	return c
}
