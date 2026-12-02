package ui

import (
	"math"
	"strconv"

	"github.com/ebitengine/debugui"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

// widgets builds the three debugui windows: playback under the field, and the
// chamber conditions and readouts in the right column.
func (g *Game) widgets(ctx *debugui.Context, act *actions) {
	l := g.layout
	ctx.IDScope(g.epoch, func() {
		ctx.Window("Playback & inspection", l.Playback, func(c debugui.ContainerLayout) {
			g.panels["playback"] = c
			g.playbackPanel(ctx, act)
		})
		ctx.Window("Chamber conditions", l.Conditions, func(c debugui.ContainerLayout) {
			g.panels["conditions"] = c
			g.conditionsPanel(ctx, act)
		})
		ctx.Window("Endpoint comparison", l.Results, func(c debugui.ContainerLayout) {
			g.panels["results"] = c
			g.resultsPanel(ctx)
		})
	})
}

// dropdown shows a list and reports whether the choice changed. The key keeps
// the widgets apart, because they share this call site.
func dropdown(ctx *debugui.Context, key string, index *int, options []string) bool {
	chosen := min(max(*index, 0), len(options)-1)
	before := chosen
	ctx.IDScope(key, func() { ctx.Dropdown(&chosen, options) })
	*index = chosen
	return chosen != before
}

// indexChoice offers the labels for an index control. An index outside the
// list, which only a command-line flag or a file can supply, gets an entry of
// its own, so that the model's own error is shown instead of a silent change.
func indexChoice(ctx *debugui.Context, key string, value *int, labels []string) {
	options, index := labels, *value
	if index < 0 || index >= len(labels) {
		options = append(append([]string{}, labels...), "Unknown · "+strconv.Itoa(*value))
		index = len(labels)
	}
	if dropdown(ctx, key, &index, options) && index < len(labels) {
		*value = index
	}
}

// presetChoice offers the presets of a Choice for a value.
func presetChoice(ctx *debugui.Context, key string, value *float64, c Choice) {
	options, index := c.Options(*value)
	if dropdown(ctx, key, &index, options) {
		*value = c.Pick(index, *value)
	}
}

// unitSlider is a 0 to 1 slider in steps of 0.05. A value outside the range is
// shown at the nearest end and kept until the slider is moved.
func unitSlider(ctx *debugui.Context, key string, value *float64) {
	shown := 0.0
	if !math.IsNaN(*value) {
		shown = math.Min(1, math.Max(0, *value))
	}
	v := shown
	ctx.IDScope(key, func() { ctx.SliderF(&v, 0, 1, 0.05, 2) })
	if v != shown {
		*value = Limits.Slider(v)
	}
}

func numberF(ctx *debugui.Context, key string, value *float64, step float64, digits int, limit func(float64) float64) {
	v := *value
	ctx.IDScope(key, func() { ctx.NumberFieldF(&v, step, digits) })
	if v != *value {
		*value = limit(v)
	}
}

func numberI(ctx *debugui.Context, key string, value *int, limit func(int) int) {
	v := *value
	ctx.IDScope(key, func() { ctx.NumberField(&v, 1) })
	if v != *value {
		*value = limit(v)
	}
}

// section is a collapsible group. It remembers whether it was open, so that
// the group keeps its state when a new window size rebuilds the widgets.
func (g *Game) section(ctx *debugui.Context, key, label string, f func()) {
	open := false
	ctx.IDScope(key, func() {
		ctx.Header(label, g.sectionInit[key], func() {
			open = true
			f()
		})
	})
	g.sectionOpen[key] = open
	ctx.SetGridLayout(nil, nil)
}

func (g *Game) playbackPanel(ctx *debugui.Context, act *actions) {
	s := g.session
	ctx.SetGridLayout([]int{86, -1, 70, 66}, nil)
	label := "▶ Play"
	if g.playing {
		label = "Ⅱ Pause"
	}
	ctx.Button(label).On(func() { act.play = true })
	step := s.Step()
	ctx.Slider(&step, 0, chamber.Steps, 1)
	if s.Loaded() && step != s.Step() {
		act.seek, act.hasSeek = step, true
	}
	ctx.Text(Clock(s.Step()))
	dropdown(ctx, "speed", &g.speed, SpeedLabels)

	if g.cameraOn() {
		ctx.SetGridLayout([]int{52, 206, -1}, nil)
		ctx.Text("2D view")
		dropdown(ctx, "view", &g.view, ViewLabels)
		ctx.Text("")
		ctx.SetGridLayout(nil, nil)
		ctx.Text("Anonymous detections: the camera does not know which gel is which.")
		return
	}
	ctx.SetGridLayout([]int{52, 206, 104, 124, -1}, nil)
	ctx.Text("2D view")
	dropdown(ctx, "view", &g.view, ViewLabels)
	ctx.Text("Inspect particle")
	particles := s.Frame().Particles
	options := make([]string, 1, len(particles)+1)
	options[0] = "Choose a particle"
	index := 0
	selected, hasSel := s.Selected()
	for i, p := range particles {
		options = append(options, ParticleOption(p))
		if hasSel && p.ID == selected.ID {
			index = i + 1
		}
	}
	if dropdown(ctx, "particle", &index, options) {
		if index == 0 {
			act.deselect = true
		} else {
			act.selectID, act.hasSelect = particles[index-1].ID, true
		}
	}
	ctx.Text("")
	ctx.SetGridLayout(nil, nil)
	ctx.Text(s.Detail())
}

func (g *Game) conditionsPanel(ctx *debugui.Context, act *actions) {
	c := &g.controls
	ctx.SetGridLayout([]int{112, -1}, nil)
	ctx.Text("Water history")
	indexChoice(ctx, "profile", &c.Profile, ProfileLabels)
	ctx.Text("Bridging ions")
	unitSlider(ctx, "ions", &c.Ions)
	ctx.Text("Shear")
	unitSlider(ctx, "shear", &c.Shear)
	ctx.Text("Polymer exchange")
	unitSlider(ctx, "exchange", &c.Exchange)

	ctx.Text("Founder packing")
	indexChoice(ctx, "founders", &c.Founders, FounderLabels)
	ctx.SetGridLayout(nil, nil)
	ctx.Text("Replacement rule (model assumption)")
	presetChoice(ctx, "feedback", &c.Feedback, Feedback)

	ctx.SetGridLayout([]int{-3, -2}, nil)
	ctx.Text("Random seed")
	numberI(ctx, "seed", &c.Seed, Limits.Seed)

	g.section(ctx, "sensitivity", "Camera & model sensitivity", func() {
		ctx.Text("Recruitment response")
		exponent := float64(c.Cooperativity)
		presetChoice(ctx, "cooperativity", &exponent, Cooperativity)
		c.Cooperativity = int(exponent)

		ctx.SetGridLayout([]int{-3, -2}, nil)
		ctx.Text("Reference incubation (°C)")
		numberF(ctx, "temperature", &c.Temperature, 0.1, 1, Limits.Temperature)
		ctx.Text("Reference pH")
		numberF(ctx, "ph", &c.PH, 0.01, 2, Limits.PH)
		ctx.Text("Minimum diameter (µm)")
		numberF(ctx, "diameter_floor", &c.DiameterFloor, 0.1, 1, Limits.DiameterFloor)
		ctx.Text("Steps per exposure")
		numberI(ctx, "cadence", &c.Cadence, Limits.Cadence)

		ctx.SetGridLayout(nil, nil)
		ctx.Text("Signal per unit of old core")
		presetChoice(ctx, "core_weight", &c.CoreWeight, CoreWeight)
	})

	ctx.Checkbox(&g.live, "Live changes")
	ctx.Button("Run experiment →").On(func() { act.run = true })
	ctx.Text(g.status)
	ctx.SetGridLayout([]int{-2, -3}, nil)
	ctx.Button("Export run ↓").On(func() { act.exportRun = true })
	ctx.Button("Export camera detections ↓").On(func() { act.exportCamera = true })
}

func (g *Game) resultsPanel(ctx *debugui.Context) {
	r := g.session.Readouts()
	// Three values side by side, each label above its value, as in the browser view.
	triple := func(labels, values [3]string) {
		ctx.SetGridLayout([]int{-5, -5, -8}, nil)
		for _, s := range labels {
			ctx.Text(s)
		}
		for _, s := range values {
			ctx.Text(s)
		}
		ctx.SetGridLayout(nil, nil)
	}
	ctx.Text(r.Verdict)
	triple([3]string{"Family A − B", "Passive control", "Excess packing"}, [3]string{r.Observed, r.Control, r.Excess})
	ctx.Text(r.Sample)

	g.section(ctx, "audit", "Could an old core explain the signal?", func() {
		ctx.Text(AuditNote)
		triple([3]string{"Selected bulk", "Old-core control", "New material − local water"},
			[3]string{r.AuditBulk, r.AuditCore, r.AuditFresh})
		ctx.Text(r.AuditCount)
	})
	g.section(ctx, "camera", "What could the camera resolve?", func() {
		ctx.Text(r.CameraResult)
		ctx.Text(r.SizeReference)
		ctx.Text(SizeSource)
	})
}
