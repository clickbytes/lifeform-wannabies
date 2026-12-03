package netui

import (
	"image"
	"math"
	"strconv"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
)

// widgets builds the three debugui windows: the transport bar under the
// field, and the controls and readouts in the right column.
func (g *Game) widgets(ctx *debugui.Context, act *actions) {
	l := g.layout
	ctx.IDScope(g.epoch, func() {
		ctx.Window("Transport & view", l.Transport, func(c debugui.ContainerLayout) {
			g.panels["transport"] = c
			g.transportPanel(ctx, act)
		})
		ctx.Window("Chamber conditions & model inputs", l.Controls, func(c debugui.ContainerLayout) {
			g.panels["controls"] = c
			g.controlsPanel(ctx, act)
		})
		ctx.Window("Lineage & readouts", l.Readouts, func(c debugui.ContainerLayout) {
			g.panels["readouts"] = c
			g.readoutsPanel(ctx)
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

// presetChoice offers the presets of a Choice for a value.
func presetChoice(ctx *debugui.Context, key string, value *float64, c Choice) {
	options, index := c.Options(*value)
	if dropdown(ctx, key, &index, options) {
		*value = c.Pick(index, *value)
	}
}

// slider is a slider over a range. A value outside the range, which only a
// flag can supply, is shown at the nearest end and kept until the slider moves.
func slider(ctx *debugui.Context, key string, value *float64, high, step float64, digits int) {
	shown := 0.0
	if !math.IsNaN(*value) {
		shown = math.Min(high, math.Max(0, *value))
	}
	v := shown
	ctx.IDScope(key, func() { ctx.SliderF(&v, 0, high, step, digits) })
	if v != shown {
		*value = math.Round(v/step) * step
	}
}

func numberF(ctx *debugui.Context, key string, value *float64, step float64, digits int) {
	v := *value
	ctx.IDScope(key, func() { ctx.NumberFieldF(&v, step, digits) })
	if v != *value {
		*value = math.Max(0, v)
	}
}

func numberI(ctx *debugui.Context, key string, value *int) {
	v := *value
	ctx.IDScope(key, func() { ctx.NumberField(&v, 1) })
	if v != *value {
		*value = max(0, v)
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

func (g *Game) transportPanel(ctx *debugui.Context, act *actions) {
	ctx.SetGridLayout([]int{84, 50, 50, 70, 44, 76, -1}, nil)
	label := "Ⅱ Pause"
	if g.status.Paused || !g.status.Live {
		label = "▶ Resume"
	}
	ctx.Button(label).On(func() { act.toggle = true })
	ctx.Button("Step").On(func() { act.step = true })
	ctx.Button("+1 s").On(func() { act.second = true })
	ctx.Button("Restart").On(func() { act.restart = true })
	ctx.Text("Speed")
	if dropdown(ctx, "speed", &g.speed, SpeedLabels) {
		g.sim.SetSpeed(Speeds[g.speed])
	}
	ctx.Text(SpeedText(g.status) + " · " + CostText(g.status))

	ctx.SetGridLayout([]int{44, 150, 112, 28, -1}, nil)
	ctx.Text("Colour")
	dropdown(ctx, "mode", &g.mode, scene.ModeLabels)
	ctx.Checkbox(&g.tension, "Show tension")
	ctx.Text("Gel")
	options := make([]string, 1, len(g.obs.Gels)+1)
	options[0] = "No selection"
	index := 0
	for i, gel := range g.obs.Gels {
		options = append(options, GelOption(gel))
		if g.hasSel && gel.ID == g.selected {
			index = i + 1
		}
	}
	if dropdown(ctx, "gel", &index, options) {
		if index == 0 {
			act.deselect = true
		} else {
			act.selectID, act.hasSelect = g.obs.Gels[index-1].ID, true
		}
	}
}

func (g *Game) controlsPanel(ctx *debugui.Context, act *actions) {
	p := &g.panel
	ctx.SetGridLayout([]int{124, -1}, nil)
	ctx.Text("Bridging ions")
	slider(ctx, "ions", &p.Ions, 1, 0.05, 2)
	ctx.Text("Shear rate (1/s)")
	slider(ctx, "shear", &p.ShearRate, MaxShearRate, 0.5, 1)
	ctx.SetGridLayout(nil, nil)
	ctx.Text("Recruitment rule (model assumption)")
	presetChoice(ctx, "feedback", &p.Feedback, Feedback)

	ctx.Text("Applied at the next restart:")
	ctx.SetGridLayout([]int{124, -1}, nil)
	ctx.Text("Founder packing")
	dropdown(ctx, "founders", &p.Founders, FounderLabels)
	ctx.Text("Response exponent")
	exponent := float64(p.Cooperativity)
	presetChoice(ctx, "exponent", &exponent, Exponent)
	p.Cooperativity = int(exponent)
	ctx.SetGridLayout([]int{-3, -2}, nil)
	ctx.Text("Random seed")
	seed := int(min(p.Seed, math.MaxInt32))
	numberI(ctx, "seed", &seed)
	p.Seed = uint64(seed)
	ctx.Text("Blob count (assumed)")
	numberI(ctx, "blobs", &p.Blobs)

	g.section(ctx, "assumed", "Assumed rates and sizes", func() {
		ctx.SetGridLayout([]int{-3, -2}, nil)
		for _, in := range AssumedInts {
			ctx.Text(in.Label + " · assumed")
			numberI(ctx, in.Flag, in.Field(p))
		}
		for _, in := range AssumedFloats {
			ctx.Text(in.Label + " · assumed")
			numberF(ctx, in.Flag, in.Field(p), in.Step, in.Digits)
		}
	})

	label := "Restart with these inputs →"
	if g.status.Live && NeedsRestart(g.sim.Params(), g.panel) {
		label = "Restart to apply the changed inputs →"
	}
	ctx.Button(label).On(func() { act.restart = true })
	if g.message != "" {
		ctx.Text(g.message)
	}
	ctx.SetGridLayout(nil, nil)
	g.section(ctx, "notes", "Measured and assumed inputs", func() {
		ctx.Text(MeasuredNote(g.sim.Params()))
		ctx.Text(AssumedNote)
	})
}

func (g *Game) readoutsPanel(ctx *debugui.Context) {
	// Values side by side, each label above its value.
	row := func(widths []int, labels, values []string) {
		ctx.SetGridLayout(widths, nil)
		for _, s := range labels {
			ctx.Text(s)
		}
		for _, s := range values {
			ctx.Text(s)
		}
		ctx.SetGridLayout(nil, nil)
	}
	stats := g.builder.Stats()
	bound, ok := stats.BoundFraction()
	value, sample := ContrastText(g.obs)
	row([]int{-1, -1, -1, -1},
		[]string{"Time", "Gels", "Bound blobs", "Family A − B"},
		[]string{Fixed(g.front.Time, 1) + " s", strconv.Itoa(stats.Gels), Percent(bound, ok), value})
	e, known := g.obs.Events, g.obs.HasEvents
	row([]int{-1, -1, -1, -1},
		[]string{"Splits", "Mergers", "Assemblies", "Dissolutions"},
		[]string{Count(e.Splits, known), Count(e.Mergers, known), Count(e.Assemblies, known), Count(e.Dissolutions, known)})
	ctx.Text(sample + " " + FounderText(g.obs) + ".")
	if rule := g.sim.FamilyRule(); rule != "" {
		ctx.Text(rule)
	}

	g.section(ctx, "selected", "Selected gel", func() {
		ctx.Text(g.gel.Title)
		pairs := func(widths []int, cells ...string) {
			ctx.SetGridLayout(widths, nil)
			for _, s := range cells {
				ctx.Text(s)
			}
		}
		pairs([]int{84, -1}, "Ancestry", g.gel.Ancestry)
		pairs([]int{84, -1, 104, -1}, "Family", g.gel.Family, "Lineage splits", g.gel.Generation,
			"Blobs", g.gel.Blobs, "Tight fraction", g.gel.Tight)
		pairs([]int{84, -1}, "Founder blobs", g.gel.Founder, "Comparison", g.gel.Eligible)
		ctx.SetGridLayout(nil, nil)
		ctx.Text("Blob ages: share of the run spent in a gel")
		ctx.SetGridLayout(nil, []int{58})
		ctx.GridCell(func(bounds image.Rectangle) {
			ctx.DrawOnlyWidget(func(screen *ebiten.Image) {
				k := ctx.Scale()
				cell := image.Rect(bounds.Min.X*k, bounds.Min.Y*k, bounds.Max.X*k, bounds.Max.Y*k)
				g.renderer.drawAgeBars(screen, cell, g.ages, g.aged)
			})
		})
	})
}
