package netui

import (
	"strconv"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// MaxShearRate is the top of the shear slider in 1/s. At 20 /s the water at a
// wall of the 50 µm chamber moves 500 µm/s past the centre line.
const MaxShearRate = 20.0

// Choice is a control that offers presets. A value outside the presets, which
// can arrive from the command line, is kept and shown as an extra entry
// instead of being replaced silently.
type Choice struct {
	Values []float64
	Labels []string
	Custom func(v float64) string
}

// Feedback and Exponent are the preset controls of the recruitment rule.
var (
	Feedback = Choice{
		Values: []float64{0, 0.35, 0.65, 0.85},
		Labels: []string{"Passive recruitment · 0", "Weak feedback · 0.35", "Medium feedback · 0.65", "Strong feedback · 0.85"},
		Custom: func(v float64) string { return "Feedback · " + strconv.FormatFloat(v, 'f', 2, 64) },
	}
	Exponent = Choice{
		Values: []float64{1, 2, 4, 8},
		Labels: []string{"Linear · exponent 1", "Cooperative · exponent 2", "Cooperative · exponent 4", "Cooperative · exponent 8"},
		Custom: func(v float64) string { return "Exponent " + strconv.FormatFloat(v, 'f', -1, 64) },
	}
)

// FounderLabels name the two ways of preparing the founder gels.
var FounderLabels = []string{"Contrasting: A 80%, B 20% tight", "Both drawn from the bath"}

// Options returns the labels to offer for the current value and the index of
// the entry that stands for it.
func (c Choice) Options(v float64) (labels []string, index int) {
	for i, preset := range c.Values {
		if preset == v {
			return c.Labels, i
		}
	}
	labels = append(append([]string{}, c.Labels...), c.Custom(v))
	return labels, len(c.Labels)
}

// Pick returns the value for a chosen index, keeping the current value when
// the index is the extra entry.
func (c Choice) Pick(index int, current float64) float64 {
	if index >= 0 && index < len(c.Values) {
		return c.Values[index]
	}
	return current
}

// FloatInput is one assumed input of the model with a fractional value. The
// same table makes the number fields of the window and the flags of the command.
type FloatInput struct {
	Flag   string // name of the command-line flag
	Label  string // name on the panel, with its unit
	Step   float64
	Digits int
	Field  func(p *network.Params) *float64
}

// IntInput is one assumed input of the model with a whole value.
type IntInput struct {
	Flag  string
	Label string
	Field func(p *network.Params) *int
}

// AssumedFloats are the assumed rates and sizes. No source measures them for
// a natural microgel.
var AssumedFloats = []FloatInput{
	{"radius-tight", "Tight blob radius (µm)", 0.01, 2, func(p *network.Params) *float64 { return &p.RadiusTight }},
	{"radius-loose", "Loose blob radius (µm)", 0.01, 2, func(p *network.Params) *float64 { return &p.RadiusLoose }},
	{"bond-stiffness", "Bond stiffness (pN/µm)", 0.05, 2, func(p *network.Params) *float64 { return &p.BondStiffness }},
	{"repulsion-stiffness", "Repulsion stiffness (pN/µm)", 0.05, 2, func(p *network.Params) *float64 { return &p.RepulsionStiffness }},
	{"capture-gap", "Capture gap (µm)", 0.01, 2, func(p *network.Params) *float64 { return &p.CaptureGap }},
	{"on-rate", "Bond formation rate (1/s)", 1, 1, func(p *network.Params) *float64 { return &p.OnRate }},
	{"off-rate", "Rupture rate at rest (1/s)", 0.005, 3, func(p *network.Params) *float64 { return &p.OffRate }},
	{"off-rate-no-ions", "Extra rupture without ions (1/s)", 0.5, 1, func(p *network.Params) *float64 { return &p.OffRateNoIons }},
	{"rupture-force", "Rupture force scale (pN)", 0.05, 2, func(p *network.Params) *float64 { return &p.RuptureForce }},
	{"tight-strength", "Strength of tight bonds (×)", 0.1, 1, func(p *network.Params) *float64 { return &p.TightStrength }},
	{"sense-range", "Sensing range (µm)", 0.1, 1, func(p *network.Params) *float64 { return &p.SenseRange }},
	{"dt", "Time step (s)", 0.0005, 4, func(p *network.Params) *float64 { return &p.Dt }},
}

// AssumedInts are the assumed counts.
var AssumedInts = []IntInput{
	{"founder-blobs", "Blobs per founder gel", func(p *network.Params) *int { return &p.FounderBlobs }},
	{"valence", "Bonds per blob, at most", func(p *network.Params) *int { return &p.Valence }},
}

// MeasuredNote says which inputs are physical values. It stands beside the controls.
func MeasuredNote(p network.Params) string {
	return "Measured: temperature " + strconv.FormatFloat(p.Temperature, 'f', 2, 64) +
		" K and water viscosity " + strconv.FormatFloat(p.Viscosity*1000, 'f', 2, 64) +
		" mPa·s, which set the drag and Brownian motion of a blob."
}

// AssumedNote says that everything else is an assumption.
const AssumedNote = "Assumed: blob size and number, bond rates and forces, capture range, valence and the recruitment rule. No source measures them for a natural microgel."

// HonestyNote stands under the field. It keeps the picture from being read
// as a field observation.
const HonestyNote = "Simulated time under assumed rates, not a duration in natural water. A blob is a coarse-grained parcel of polymer, not a molecule."

// Conditions are the inputs of p that can change during a run.
func Conditions(p network.Params) network.Conditions {
	return network.Conditions{Ions: p.Ions, ShearRate: p.ShearRate, Feedback: p.Feedback}
}

// WithConditions returns p with the three live inputs replaced.
func WithConditions(p network.Params, c network.Conditions) network.Params {
	p.Ions, p.ShearRate, p.Feedback = c.Ions, c.ShearRate, c.Feedback
	return p
}

// NeedsRestart reports whether two sets of inputs differ in anything that a
// running world cannot take.
func NeedsRestart(run, panel network.Params) bool {
	return WithConditions(run, network.Conditions{}) != WithConditions(panel, network.Conditions{})
}
