package ui

import (
	"math"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// Control labels, in the order and wording of the browser view.
var (
	ProfileLabels = []string{
		"Constant water",
		"Temporary ion withdrawal",
		"Shear pulse",
		"Spatially varying solvent",
		"Reverse solvent pattern at step 80",
	}
	FounderLabels = []string{
		"Two contrasting packings",
		"Draw both from the same bath",
	}
	ViewLabels  = []string{"Particle histories", "Resolved camera detections"}
	SpeedLabels = []string{"0.5×", "1×", "2×", "4×"}
	// SpeedFactors multiply the playback rate of one step per StepInterval.
	SpeedFactors = []float64{0.5, 1, 2, 4}
)

// StepInterval is the playback period of the browser view, in milliseconds.
const StepInterval = 110.0

// Choice is a control that offers presets. A value outside the presets, which
// can arrive from the command line or a recorded run, is kept and shown as an
// extra entry instead of being replaced silently.
type Choice struct {
	Values []float64
	Labels []string
	Custom func(v float64) string
}

// Feedback, Cooperativity and CoreWeight are the preset controls.
var (
	Feedback = Choice{
		Values: []float64{0, 0.35, 0.65, 0.85},
		Labels: []string{
			"Passive replacement",
			"Weak mesh feedback · 0.35",
			"Medium mesh feedback · 0.65",
			"Strong mesh feedback · 0.85",
		},
		Custom: func(v float64) string { return "Mesh feedback · " + ToFixed(v, 2) },
	}
	Cooperativity = Choice{
		Values: []float64{1, 2, 4, 8},
		Labels: []string{
			"Linear · exponent 1",
			"Cooperative · exponent 2",
			"Cooperative · exponent 4",
			"Cooperative · exponent 8",
		},
		Custom: func(v float64) string { return "Exponent " + Number(v) },
	}
	CoreWeight = Choice{
		Values: []float64{1, 10, 100},
		Labels: []string{"1 × bulk material", "10 × bulk material", "100 × bulk material"},
		Custom: func(v float64) string { return Number(v) + " × bulk material" },
	}
)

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

// Controls are the values on the control panel. They are edited freely and
// reach the model only through Params, Instrument and Conditions.
type Controls struct {
	Profile       int
	Ions          float64
	Shear         float64
	Exchange      float64
	Founders      int
	Feedback      float64
	Seed          int
	Cooperativity int
	Temperature   float64
	PH            float64
	DiameterFloor float64
	Cadence       int
	CoreWeight    float64
}

// ControlsFrom shows a set of model and instrument inputs on the panel.
func ControlsFrom(p chamber.Params, in observe.Instrument) Controls {
	return Controls{
		Profile: p.Profile, Ions: p.Ions, Shear: p.Shear, Exchange: p.Exchange,
		Founders: p.Founders, Feedback: p.Feedback, Seed: p.Seed, Cooperativity: p.Cooperativity,
		Temperature: in.Temperature, PH: in.PH, DiameterFloor: in.DiameterFloor,
		Cadence: in.Cadence, CoreWeight: in.CoreWeight,
	}
}

// Params are the model inputs on the panel.
func (c Controls) Params() chamber.Params {
	return chamber.Params{
		Ions: c.Ions, Shear: c.Shear, Exchange: c.Exchange, Feedback: c.Feedback,
		Founders: c.Founders, Profile: c.Profile, Seed: c.Seed, Cooperativity: c.Cooperativity,
	}
}

// Instrument are the camera and readout settings on the panel.
func (c Controls) Instrument() observe.Instrument {
	return observe.Instrument{
		Temperature: c.Temperature, PH: c.PH, DiameterFloor: c.DiameterFloor,
		Cadence: c.Cadence, CoreWeight: c.CoreWeight,
	}
}

// Conditions are the four inputs that a live run may change between steps.
func (c Controls) Conditions() chamber.Conditions {
	return chamber.Conditions{Ions: c.Ions, Shear: c.Shear, Exchange: c.Exchange, Feedback: c.Feedback}
}

// WithConditions returns the controls with the four live inputs replaced.
func (c Controls) WithConditions(next chamber.Conditions) Controls {
	c.Ions, c.Shear, c.Exchange, c.Feedback = next.Ions, next.Shear, next.Exchange, next.Feedback
	return c
}

// Snap rounds v to a multiple of 1/perUnit and limits it to [low, high]. With
// perUnit 20 the result is the same float64 that the text "0.15" parses to,
// which keeps a slider setting identical to the browser view's.
func Snap(v, low, high float64, perUnit int) float64 {
	if math.IsNaN(v) {
		return low
	}
	v = math.Round(v*float64(perUnit)) / float64(perUnit)
	return math.Min(high, math.Max(low, v))
}

// WidgetLimits brings values that a widget just edited back into the ranges
// and steps of the browser form. It is applied to one field at a time, so a
// value that arrived from the command line stays as given until it is edited.
type WidgetLimits struct{}

// Slider limits a 0 to 1 slider with step 0.05.
func (WidgetLimits) Slider(v float64) float64 { return Snap(v, 0, 1, 20) }

// Seed limits the random seed.
func (WidgetLimits) Seed(v int) int { return min(1000000, max(0, v)) }

// Temperature limits the reference incubation temperature in °C.
func (WidgetLimits) Temperature(v float64) float64 { return Snap(v, 22, 40, 10) }

// PH limits the reference pH.
func (WidgetLimits) PH(v float64) float64 { return Snap(v, 7.3, 8, 100) }

// DiameterFloor limits the minimum resolved diameter in µm.
func (WidgetLimits) DiameterFloor(v float64) float64 { return Snap(v, 0.1, 10, 10) }

// Cadence limits the steps per exposure.
func (WidgetLimits) Cadence(v int) int { return min(40, max(1, v)) }

// Limits is the set of widget limits.
var Limits WidgetLimits

// NeedsRestart reports whether two sets of controls differ in an input that a
// live run cannot take on between steps.
func NeedsRestart(a, b Controls) bool {
	return a.WithConditions(chamber.Conditions{}) != b.WithConditions(chamber.Conditions{})
}
