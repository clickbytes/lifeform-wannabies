package ui

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// Dash stands for a value that is unavailable.
const Dash = "—"

// ToFixed formats like JavaScript's Number.prototype.toFixed: the exact binary
// value is rounded to the given number of decimals and a tie goes away from
// zero. Go's %.2f sends a tie to the even digit, so 0.125 would print as 0.12
// where the browser view prints 0.13.
func ToFixed(x float64, digits int) string {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	negative := x < 0
	scaled := new(big.Rat).SetFloat64(math.Abs(x))
	pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	scaled.Mul(scaled, new(big.Rat).SetInt(pow))
	scaled.Add(scaled, big.NewRat(1, 2))
	n := new(big.Int).Quo(scaled.Num(), scaled.Denom()) // floor: the value is positive
	s := n.String()
	if digits > 0 {
		for len(s) <= digits {
			s = "0" + s
		}
		s = s[:len(s)-digits] + "." + s[len(s)-digits:]
	}
	if negative {
		s = "-" + s
	}
	return s
}

// Number formats like JavaScript's default number to string conversion for
// the magnitudes the chamber uses: 30 prints as "30" and 7.3 as "7.3".
func Number(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }

// Format prints a contrast with three decimals, or a dash when it is unavailable.
func Format(v *float64) string {
	if v == nil {
		return Dash
	}
	return ToFixed(*v, 3)
}

// FamilyName labels a family: A and B for the founders, F3 onward for later nuclei.
func FamilyName(family int) string {
	switch family {
	case 0:
		return "A"
	case 1:
		return "B"
	}
	return "F" + strconv.Itoa(family+1)
}

// ParticleOption is the label of a gel in the "Inspect particle" list.
func ParticleOption(p chamber.Particle) string {
	return FamilyName(p.Family) + " · #" + strconv.Itoa(p.ID)
}

// Parents maps each fragment to the gel that split into it.
func Parents(events []chamber.Event) map[int]int {
	out := map[int]int{}
	for _, e := range events {
		if e.Kind != chamber.Split {
			continue
		}
		for _, child := range e.Children {
			out[child] = e.ID
		}
	}
	return out
}

// AncestryPath lists the IDs from the nucleus down to the given gel.
func AncestryPath(id int, parents map[int]int) []int {
	path := []int{id}
	for len(path) <= len(parents) {
		parent, ok := parents[path[0]]
		if !ok {
			break
		}
		path = append([]int{parent}, path...)
	}
	return path
}

// NoSelection is shown while no gel is selected.
const NoSelection = "Select a gel to inspect its track."

// Detail describes the selected gel: its ancestry, the share of founder
// material it still holds and its packing.
func Detail(p chamber.Particle, parents map[int]int) string {
	path := AncestryPath(p.ID, parents)
	parts := make([]string, len(path))
	for i, id := range path {
		parts[i] = "#" + strconv.Itoa(id)
	}
	return strings.Join(parts, " → ") +
		" · founder material " + ToFixed(100*p.Tracer/p.Mass, 1) +
		"% · packing " + ToFixed(p.Packing, 2)
}

// Stamp summarises a frame of the particle view.
func Stamp(f chamber.Frame) string {
	return strconv.Itoa(len(f.Particles)) + " gels · " + ToFixed(100-f.Free, 1) +
		"% bound · ions " + ToFixed(f.Ions, 2) + " · shear " + ToFixed(f.Shear, 2)
}

// CameraStamp summarises a frame of the camera view.
func CameraStamp(f observe.Frame) string {
	if f.Spots == nil {
		return "Between exposures"
	}
	return strconv.Itoa(len(f.Spots)) + " resolved detections"
}

// Clock is the transport read-out.
func Clock(step int) string {
	return strconv.Itoa(step) + " / " + strconv.Itoa(chamber.Steps)
}

// Readouts holds every text of the results panel.
type Readouts struct {
	Verdict  string
	Observed string
	Control  string
	Excess   string
	Sample   string

	AuditBulk  string
	AuditCore  string
	AuditFresh string
	AuditCount string

	CameraResult  string
	SizeReference string
}

// AuditNote explains how the old-core comparison is built.
const AuditNote = "Endpoint contrasts use the same descendants under both tracer histories, oriented by founder order."

// Waiting is the readout before any run is available.
func Waiting() Readouts {
	return Readouts{
		Verdict: "Waiting for results.", Observed: Dash, Control: Dash, Excess: Dash,
		AuditBulk: Dash, AuditCore: Dash, AuditFresh: Dash,
	}
}

// Verdict states the outcome of the endpoint comparison.
func Verdict(s chamber.Summary, founders [2]*float64) string {
	switch a, b := founders[0], founders[1]; {
	case s.Eligible != 0 && s.QualifiedExcess >= chamber.Target:
		return "The family difference exceeds the passive control in its original direction."
	case s.Eligible != 0:
		return "The family difference falls short of the " + ToFixed(chamber.Target, 2) + " excess target."
	case a != nil && b != nil && *a == *b:
		return "Both founders had the same initial packing. No difference to follow."
	}
	return "Insufficient history for a two-family comparison."
}

// BuildReadouts fills the results panel. head is the last recorded step: 160
// for a finished run and less for a live run in progress. obs is nil when no
// observation is available, and size is nil when the size check is missing.
func BuildReadouts(s chamber.Summary, founders [2]*float64, head int, obs *observe.Observation, size *observe.SizeCheck) Readouts {
	r := Waiting()
	r.Verdict = Verdict(s, founders)
	if s.Eligible != 0 {
		r.Observed = ToFixed(s.QualifiedContrast, 3)
		r.Control = ToFixed(s.PassiveReference, 3)
		r.Excess = ToFixed(s.QualifiedExcess, 3)
	}
	r.Sample = "Founder packing: A " + Format(founders[0]) + ", B " + Format(founders[1]) +
		" · At step " + strconv.Itoa(head) +
		": eligible A " + strconv.Itoa(s.EligibleA) + ", B " + strconv.Itoa(s.EligibleB) +
		" · " + strconv.Itoa(s.Splits) + " splits"
	if obs == nil || head < 0 || head >= len(obs.Frames) {
		return r
	}
	audit := obs.Frames[head].Readout
	r.AuditBulk = Format(audit.Bulk)
	r.AuditCore = Format(audit.Core)
	r.AuditFresh = Format(audit.FreshExcess)
	r.AuditCount = "Eligible in both worlds: A " + strconv.Itoa(audit.Counts[0]) +
		", B " + strconv.Itoa(audit.Counts[1]) +
		". Signal weight of protected material: " + Number(obs.Conditions.CoreWeight) + "×."
	r.CameraResult = strconv.Itoa(obs.Bracketed) + " of " + strconv.Itoa(obs.Splits) +
		" simulated breakups bracketed. " + strconv.Itoa(obs.Resolved) + " of " +
		strconv.Itoa(obs.Possible) + " particle appearances resolved across " +
		strconv.Itoa(obs.Exposures) + " exposures."
	r.SizeReference = "Equilibrium reference diameter " + ToFixed(obs.ReferenceUM, 1) +
		" µm at " + Number(obs.Conditions.Temperature) + " °C, pH " + Number(obs.Conditions.PH) + "."
	if size != nil {
		r.SizeReference += " Within-study held-out error: mean " + ToFixed(size.MAEUM, 2) +
			" µm, largest " + ToFixed(size.Worst.Error, 2) + " µm."
	}
	return r
}

// SizeSource names the measurements behind the camera scale.
const SizeSource = "Chen et al., Fig. 2 · doi:10.1371/journal.pone.0118300.g002"

// LiveMarker is shown while a run carries live changes.
const LiveMarker = "Exploratory live run · not reproducible from the seven inputs alone"

// Status texts of the control panel.
const (
	StatusChanged = "Changed conditions · run to apply."
	StatusNoRun   = "No run loaded."
)

// StatusShowing names the run on display.
func StatusShowing(p chamber.Params) string {
	name := "unknown profile"
	if p.Profile >= 0 && p.Profile < len(chamber.Profiles) {
		name = chamber.Profiles[p.Profile]
	}
	return "Showing seed " + strconv.Itoa(p.Seed) + " · " + name
}

// StatusFailed reports a run that the model rejected.
func StatusFailed(err error) string { return "Run failed. " + err.Error() }
