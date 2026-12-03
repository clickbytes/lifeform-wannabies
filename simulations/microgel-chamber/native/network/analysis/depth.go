package analysis

import (
	"math"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// DilutedShare is the share of founder blobs at or below which a founder gel
// is measured for retention by position.
const DilutedShare = 0.25

// Depth compares where the founder blobs of a gel sit with where all its
// blobs sit. The depth of a blob is the protocol's measure: its distance from
// the gel's centroid divided by the radius of gyration, with the gel unwrapped
// across the periodic boundary. A smaller value is deeper inside the gel.
type Depth struct {
	Blobs   int    `json:"blobs"`
	Founder [2]int `json:"founder"` // blobs of origin A and of origin B
	// All is the mean depth of all blobs, FounderMean that of the founder
	// blobs of either origin.
	All         float64 `json:"depth_all"`
	FounderMean float64 `json:"depth_founder"`
	// OK is false when the gel has no founder blobs or no extent.
	OK bool `json:"ok"`
	// FounderDeeper is true when OK and FounderMean is below All.
	FounderDeeper bool `json:"founder_deeper"`
}

// GelDepth measures a gel in the snapshot it was observed in.
func GelDepth(s network.Snapshot, g lineage.Gel) Depth {
	d := Depth{Blobs: len(g.Blobs)}
	x, y := lineage.Unwrap(s, g.Blobs)
	if len(x) == 0 {
		return d
	}
	var cx, cy float64
	for i := range x {
		cx += x[i]
		cy += y[i]
	}
	cx /= float64(len(x))
	cy /= float64(len(x))
	var sumAll, sumFounder, square float64
	for i, b := range g.Blobs {
		r2 := (x[i]-cx)*(x[i]-cx) + (y[i]-cy)*(y[i]-cy)
		r := math.Sqrt(r2)
		square += r2
		sumAll += r
		if origin := s.Blobs[b].Origin; IsFounder(origin) {
			d.Founder[origin]++
			sumFounder += r
		}
	}
	rg := math.Sqrt(square / float64(len(x)))
	founders := d.Founder[0] + d.Founder[1]
	if rg == 0 {
		return d
	}
	d.All = sumAll / float64(len(x)) / rg
	if founders == 0 {
		return d
	}
	d.FounderMean = sumFounder / float64(founders) / rg
	d.OK = true
	d.FounderDeeper = d.FounderMean < d.All
	return d
}

// Reasons for a founder line without a depth measurement.
const (
	DepthNoFounder  = "no founder gel"        // the first observation had no gel of the family
	DepthNotDiluted = "not diluted"           // the line still held more than 25% founder blobs at the last observation
	DepthEnded      = "line ended"            // the line dissolved before it was diluted
	DepthNoBlobs    = "no founder blobs left" // the line was diluted by losing every founder blob
)

// DepthRecord is the retention-by-position measurement of one founder line.
type DepthRecord struct {
	Family int `json:"family"` // lineage.FamilyA or lineage.FamilyB
	// Measured is true when the line reached the diluted share with founder
	// blobs left to measure. Reason says why not otherwise.
	Measured bool   `json:"measured"`
	Reason   string `json:"reason"`
	// Time and Gel say where the line stood when it was measured, or when it
	// was last seen if it was not.
	Time float64 `json:"time_s"`
	Gel  int     `json:"gel"`
	// Splits and Mergers count the events the line passed through before that.
	Splits  int `json:"splits"`
	Mergers int `json:"mergers"`
	Depth
}

// DepthObserver records, for each of the two founder gels, the first
// observation where at most 25% of its blobs are founder blobs.
//
// The protocol names "each founder gel", and a founder rarely reaches that
// share without a split or a merger, which end its ID. The observer therefore
// follows a founder line: it starts at the first gel of family A (or B) of the
// first observation; at a split it continues with the child holding the most
// blobs of the line's own origin (ties: the larger child, then the lower ID);
// at a merger it continues with the product, whatever its family. A line that
// dissolves ends. The share and the depth use founder blobs of both origins.
// Each line is measured once.
type DepthObserver struct {
	started bool
	lines   [2]depthLine
}

type depthLine struct {
	record DepthRecord
	gel    int // current gel of the line, 0 when it has none
	done   bool
}

// NewDepthObserver returns an observer for one run.
func NewDepthObserver() *DepthObserver { return &DepthObserver{} }

// Observe must be called after every Tracker.Observe with the same snapshot
// and the events that call returned.
func (o *DepthObserver) Observe(s network.Snapshot, t *lineage.Tracker, events []lineage.Event) {
	if !o.started {
		o.started = true
		for family := range o.lines {
			line := &o.lines[family]
			line.record = DepthRecord{Family: family, Reason: DepthNoFounder, Time: s.Time}
			line.done = true
			for _, g := range t.Gels() {
				if g.Family == family {
					line.gel, line.done = g.ID, false
					line.record.Gel, line.record.Reason = g.ID, DepthNotDiluted
					break
				}
			}
		}
	}
	for family := range o.lines {
		line := &o.lines[family]
		if line.done {
			continue
		}
		line.follow(family, events)
		g, ok := t.Gel(line.gel)
		if line.gel == 0 || !ok || !t.Alive(line.gel) {
			line.done, line.record.Reason = true, DepthEnded
			continue
		}
		line.record.Time, line.record.Gel = s.Time, g.ID
		if 4*FounderBlobs(g) > len(g.Blobs) {
			continue
		}
		line.done = true
		line.record.Depth = GelDepth(s, g)
		if line.record.Depth.OK {
			line.record.Measured, line.record.Reason = true, ""
		} else {
			line.record.Reason = DepthNoBlobs
		}
	}
}

// follow moves the line to its successor when its gel ended in these events.
func (l *depthLine) follow(family int, events []lineage.Event) {
	// A gel that both split and merged is listed in both events. The split
	// lists all its products, so splits are read first.
	for _, e := range events {
		if e.Kind != lineage.Split || len(e.Before) != 1 || e.Before[0].ID != l.gel || len(e.After) == 0 {
			continue
		}
		best := e.After[0]
		for _, p := range e.After[1:] {
			if p.Founder[family] > best.Founder[family] ||
				p.Founder[family] == best.Founder[family] && p.Blobs > best.Blobs {
				best = p
			}
		}
		l.gel = best.ID
		l.record.Splits++
		// The child may itself be the product of a merger in the same interval.
		for _, m := range events {
			if m.Kind == lineage.Merge && len(m.After) == 1 && m.After[0].ID == best.ID {
				l.record.Mergers++
			}
		}
		return
	}
	for _, e := range events {
		switch e.Kind {
		case lineage.Merge:
			for _, p := range e.Before {
				if p.ID == l.gel && len(e.After) == 1 {
					l.gel = e.After[0].ID
					l.record.Mergers++
					return
				}
			}
		case lineage.Dissolution:
			if len(e.Before) == 1 && e.Before[0].ID == l.gel {
				l.gel = 0
				return
			}
		}
	}
}

// Records returns the two founder lines, A then B, as they stand. It is empty
// before the first observation.
func (o *DepthObserver) Records() []DepthRecord {
	if !o.started {
		return []DepthRecord{}
	}
	return []DepthRecord{o.lines[0].record, o.lines[1].record}
}

// DepthSummary is the retention-by-position outcome of one condition.
type DepthSummary struct {
	// Lines is the number of founder lines (two for each seed), Gels the
	// number measured, Deeper those whose founder blobs are deeper than all
	// blobs on average, and Share is Deeper / Gels.
	Lines  int     `json:"founder_lines"`
	Gels   int     `json:"eligible_gels"`
	Deeper int     `json:"founder_deeper"`
	Share  float64 `json:"share_deeper"`
	// Missing counts the lines without a measurement by reason.
	Missing map[string]int `json:"missing"`
	// MeanDifference is the mean over measured gels of the depth of all
	// blobs minus the depth of founder blobs: positive when founders are deeper.
	MeanDifference float64 `json:"mean_depth_all_minus_founder"`
	// Seeds is the sign test across seeds. A seed is positive when the
	// summed difference over its measured gels is positive, negative when it
	// is negative and a tie when it is zero. Seeds without a measured gel
	// are not in the test.
	Seeds SignTest `json:"seeds"`
	// Supported is the protocol's decision rule: founders deeper in more than
	// three quarters of the measured gels, and a sign-test interval across
	// seeds that lies above one half.
	Supported bool `json:"interior_core_supported"`
	// MeasurementTime and MergersBefore are the ranges, over the measured
	// gels, of the time of the measurement and of the number of mergers the
	// line passed through before it (clarification 4). An early merger with a
	// large bath gel reaches the 25% threshold without turnover.
	MeasurementTime Range `json:"measurement_time_s"`
	MergersBefore   Range `json:"mergers_before_measurement"`
}

// SummarizeDepth takes the depth records of each seed of one condition.
func SummarizeDepth(bySeed [][]DepthRecord) DepthSummary {
	s := DepthSummary{Missing: map[string]int{}}
	var positive, negative, ties int
	total := 0.0
	var times, mergers []float64
	for _, records := range bySeed {
		sum, measured := 0.0, 0
		for _, r := range records {
			s.Lines++
			if !r.Measured {
				s.Missing[r.Reason]++
				continue
			}
			measured++
			s.Gels++
			times, mergers = append(times, r.Time), append(mergers, float64(r.Mergers))
			if r.FounderDeeper {
				s.Deeper++
			}
			sum += r.All - r.FounderMean
		}
		total += sum
		switch {
		case measured == 0:
		case sum > 0:
			positive++
		case sum < 0:
			negative++
		default:
			ties++
		}
	}
	if s.Gels > 0 {
		s.Share = float64(s.Deeper) / float64(s.Gels)
		s.MeanDifference = total / float64(s.Gels)
	}
	s.MeasurementTime, s.MergersBefore = RangeOf(times), RangeOf(mergers)
	s.Seeds = Sign(positive, negative, ties)
	s.Supported = 4*s.Deeper > 3*s.Gels && s.Seeds.Interval.OK && s.Seeds.Interval.Low > 0.5
	return s
}
