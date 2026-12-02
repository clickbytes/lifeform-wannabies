package observe

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

// The exported names and signatures in this file are part of the frozen
// contract. Every expression keeps the operation order of observation.py.
// Products that feed an addition or subtraction are wrapped in float64(...) so
// the compiler cannot fuse them into one rounding.

var (
	errSettings = errors.New("diameter floor must be 0.1–10 µm and core weight must be 1–100")
	errCadence  = errors.New("camera cadence must be an integer from 1 to 40")
)

// SizeKey addresses the size table by incubation temperature (°C) and pH.
type SizeKey struct {
	Temperature float64
	PH          float64
}

// SizeTable returns the embedded chen-size.tsv as mean size in µm per condition.
// The map is a copy, so a caller may change it.
func SizeTable() map[SizeKey]float64 {
	src := embeddedTable()
	table := make(map[SizeKey]float64, len(src))
	for k, v := range src {
		table[k] = v
	}
	return table
}

// weighted is one axis value with its interpolation weight.
type weighted struct {
	value  float64
	weight float64
}

// bracket is observation.py's bracket: one node with weight 1.0 for an exact
// axis hit, otherwise the two neighbours with weights (1 - fraction, fraction).
func bracket(values []float64, x float64) ([]weighted, error) {
	if len(values) == 0 {
		return nil, errors.New("size table is empty")
	}
	axis := append([]float64(nil), values...)
	sort.Float64s(axis)
	n := 1
	for _, v := range axis[1:] {
		if v != axis[n-1] {
			axis[n] = v
			n++
		}
	}
	axis = axis[:n]
	low, high := axis[0], axis[n-1]
	// Written as a negated conjunction so NaN is rejected, like the chained comparison.
	if !(low <= x && x <= high) {
		return nil, fmt.Errorf("value must lie inside [%s, %s]", pyRepr(low), pyRepr(high))
	}
	i := sort.Search(n, func(k int) bool { return !(axis[k] < x) }) // bisect_left
	if axis[i] == x {
		return []weighted{{x, 1.0}}, nil
	}
	fraction := (x - axis[i-1]) / (axis[i] - axis[i-1])
	return []weighted{{axis[i-1], 1 - fraction}, {axis[i], fraction}}, nil
}

// ReferenceSize interpolates the mean size bilinearly, like reference_size in
// observation.py. A nil table means the embedded one. Values outside the
// published range return the Python error text.
func ReferenceSize(temperature, ph float64, table map[SizeKey]float64) (float64, error) {
	if table == nil {
		table = embeddedTable()
	}
	temperatures := make([]float64, 0, len(table))
	phs := make([]float64, 0, len(table))
	for k := range table {
		temperatures = append(temperatures, k.Temperature)
		phs = append(phs, k.PH)
	}
	ts, err := bracket(temperatures, temperature)
	if err != nil {
		return 0, err
	}
	ps, err := bracket(phs, ph)
	if err != nil {
		return 0, err
	}
	var total pySum
	for _, t := range ts {
		for _, p := range ps {
			size, ok := table[SizeKey{t.value, p.value}]
			if !ok {
				return 0, fmt.Errorf("size table has no entry for (%s, %s)", pyRepr(t.value), pyRepr(p.value))
			}
			total.add(float64(float64(size*t.weight) * p.weight))
		}
	}
	return total.value(), nil
}

// CoreSignal is observation.py's core_signal.
func CoreSignal(p chamber.Particle, weight float64) float64 {
	slow := float64(p.CoreMass * weight)
	fast := p.Mass - p.CoreMass
	return (float64(slow*p.FounderQ) + float64(fast*p.FastPacking)) / (slow + fast)
}

// eligible is the descendant rule shared by both tracer histories.
func eligible(p chamber.Particle) bool {
	if !(p.Family < 2 && p.Generation >= 2) {
		return false
	}
	// Python max(a, b) keeps a unless b > a.
	old := p.Tracer
	if b := p.CoreMass + p.FastFounder; b > old {
		old = b
	}
	return old <= float64(0.1*p.Mass)
}

// CompareWorlds is observation.py's compare_worlds.
func CompareWorlds(particles []chamber.Particle, founders [2]*float64, weight float64) Readout {
	var groups [2][]chamber.Particle
	for _, p := range particles {
		// A negative family would index the list from its end in Python. The model never produces one.
		if p.Family >= 0 && eligible(p) {
			groups[p.Family] = append(groups[p.Family], p)
		}
	}
	result := Readout{Counts: [2]int{len(groups[0]), len(groups[1])}}
	if len(groups[0]) == 0 || len(groups[1]) == 0 {
		return result
	}
	if founders[0] == nil || founders[1] == nil || *founders[0] == *founders[1] {
		return result
	}
	direction := -1.0
	if *founders[0] > *founders[1] {
		direction = 1.0
	}
	contrast := func(fn func(chamber.Particle) float64) *float64 {
		var means [2]float64
		for g, group := range groups {
			values := make([]float64, len(group))
			for i, p := range group {
				values[i] = fn(p)
			}
			means[g] = pyMean(values)
		}
		v := direction * (means[0] - means[1])
		return &v
	}
	result.Bulk = contrast(func(p chamber.Particle) float64 { return p.Packing })
	result.Ordinary = contrast(func(p chamber.Particle) float64 { return p.Passive })
	result.Core = contrast(func(p chamber.Particle) float64 { return CoreSignal(p, weight) })
	overCore := *result.Bulk - *result.Core
	result.OverCore = &overCore
	for _, group := range groups {
		for _, p := range group {
			if !(p.FreshMass > 0) {
				return result
			}
		}
	}
	result.Fresh = contrast(func(p chamber.Particle) float64 { return p.Incoming })
	result.FreshWater = contrast(func(p chamber.Particle) float64 { return p.Water })
	freshExcess := *result.Fresh - *result.FreshWater
	result.FreshExcess = &freshExcess
	return result
}

// ResolvedSpots is observation.py's resolved_spots, in particle order.
// The field is rectangular with open image edges. Simulated motion itself is periodic.
func ResolvedSpots(particles []chamber.Particle, size, floor float64) []Detection {
	width, height := FieldUM[0], FieldUM[1]
	type disk struct {
		id           int
		x, y, radius float64
	}
	disks := make([]disk, len(particles))
	for i, p := range particles {
		disks[i] = disk{
			id: p.ID,
			x:  float64(p.X * width),
			y:  float64(p.Y * height),
			// Python evaluates (1 / 3) as a float and calls C pow.
			radius: float64(float64(0.5*size) * math.Pow(p.Mass/8.0, 1.0/3.0)),
		}
	}
	detected := []Detection{}
	for _, d := range disks {
		// Python min keeps the earlier value unless a later one is smaller.
		margin := d.x
		for _, v := range [3]float64{width - d.x, d.y, height - d.y} {
			if v < margin {
				margin = v
			}
		}
		if float64(d.radius*2) < floor || margin < d.radius {
			continue
		}
		overlapped := false
		for _, o := range disks {
			if o.id != d.id && math.Hypot(d.x-o.x, d.y-o.y) < d.radius+o.radius {
				overlapped = true
				break
			}
		}
		if overlapped {
			continue
		}
		detected = append(detected, Detection{ID: d.id, XUM: d.x, YUM: d.y, DiameterUM: float64(d.radius * 2)})
	}
	return detected
}

// floorDiv is Python's a // b for a positive divisor.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}
	return q
}

// Observe is observation.py's observe. It accepts a run recorded up to any
// step, so live mode can observe a partial run.
func Observe(run chamber.Result, in Instrument) (Observation, error) {
	// Negated conjunctions reject NaN, as Python's chained comparisons do.
	if !(0.1 <= in.DiameterFloor && in.DiameterFloor <= 10) || !(1 <= in.CoreWeight && in.CoreWeight <= 100) {
		return Observation{}, errSettings
	}
	if !(1 <= in.Cadence && in.Cadence <= 40) {
		return Observation{}, errCadence
	}
	size, err := ReferenceSize(in.Temperature, in.PH, nil)
	if err != nil {
		return Observation{}, err
	}
	idsByStep := map[int]map[int]struct{}{}
	frames := make([]Frame, 0, len(run.Frames))
	resolved, possible := 0, 0
	for _, f := range run.Frames {
		var spots []Spot
		if f.Step%in.Cadence == 0 {
			detections := ResolvedSpots(f.Particles, size, in.DiameterFloor)
			ids := make(map[int]struct{}, len(detections))
			spots = make([]Spot, 0, len(detections))
			for _, d := range detections {
				ids[d.ID] = struct{}{}
				// Truth labels are used to score opportunities, never passed to a blind reader.
				spots = append(spots, Spot{XUM: d.XUM, YUM: d.YUM, DiameterUM: d.DiameterUM})
			}
			idsByStep[f.Step] = ids
			possible += len(f.Particles)
			resolved += len(detections)
			sort.SliceStable(spots, func(i, j int) bool {
				if spots[i].XUM != spots[j].XUM {
					return spots[i].XUM < spots[j].XUM
				}
				return spots[i].YUM < spots[j].YUM
			})
		}
		frames = append(frames, Frame{Spots: spots, Readout: CompareWorlds(f.Particles, run.FounderPacking, in.CoreWeight)})
	}
	bracketed, splits := 0, 0
	for _, event := range run.Events {
		if event.Kind != chamber.Split {
			continue
		}
		splits++
		before := floorDiv(event.Step-1, in.Cadence) * in.Cadence
		earlier, ok := idsByStep[before]
		if !ok {
			// Python raises KeyError here. A recorded run always holds the exposure before a split.
			return Observation{}, fmt.Errorf("split at step %d has no recorded exposure at step %d", event.Step, before)
		}
		if _, seen := earlier[event.ID]; !seen {
			continue
		}
		// A missing later exposure is an empty set, as in ids_by_step.get(..., set()).
		later := idsByStep[before+in.Cadence]
		all := true
		for _, child := range event.Children {
			if _, seen := later[child]; !seen {
				all = false
				break
			}
		}
		if all {
			bracketed++
		}
	}
	return Observation{
		ReferenceUM: size,
		FieldUM:     FieldUM,
		Frames:      frames,
		Possible:    possible,
		Resolved:    resolved,
		Exposures:   len(idsByStep),
		Splits:      splits,
		Bracketed:   bracketed,
		Conditions:  in,
	}, nil
}
