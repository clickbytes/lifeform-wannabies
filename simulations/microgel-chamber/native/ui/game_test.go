package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// These tests drive the window's state without opening a window: they call
// the same methods that Update calls after the widgets have run.

func defaults() Options {
	return Options{Params: chamber.DefaultParams(), Instrument: observe.DefaultInstrument()}
}

func newGame(t *testing.T, o Options) *Game {
	t.Helper()
	g, err := NewGame(o)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// ticks runs the playback clock for n updates at 60 per second.
func ticks(g *Game, n int) {
	for i := 0; i < n; i++ {
		g.playback()
	}
}

func TestFirstRunOpensAtStep80(t *testing.T) {
	g := newGame(t, defaults())
	if g.startErr != nil {
		t.Fatal(g.startErr)
	}
	if g.session.Mode() != ModeReference || g.session.Step() != FirstStep {
		t.Errorf("mode %v at step %d, want a reference run at step %d", g.session.Mode(), g.session.Step(), FirstStep)
	}
	if g.status != "Showing seed 7 · Constant water" {
		t.Errorf("status %q", g.status)
	}
	if g.opts.Width != DefaultWidth || g.opts.Height != DefaultHeight || SpeedLabels[g.speed] != "1×" {
		t.Errorf("defaults: %d × %d, speed %s", g.opts.Width, g.opts.Height, SpeedLabels[g.speed])
	}

	// A later run keeps the step, like the browser view.
	g.perform(actions{seek: 33, hasSeek: true})
	g.controls.Seed = 2
	g.perform(actions{run: true})
	if g.session.Step() != 33 || g.session.Params().Seed != 2 || g.status != "Showing seed 2 · Constant water" {
		t.Errorf("after a second run: step %d, seed %d, status %q", g.session.Step(), g.session.Params().Seed, g.status)
	}
}

func TestStartOptions(t *testing.T) {
	o := defaults()
	o.Fixture, o.Step, o.HasStep, o.Select, o.HasSelect, o.View = "reversed-patches-seed2", 100, true, 30, true, ViewCamera
	g := newGame(t, o)
	if g.startErr != nil {
		t.Fatal(g.startErr)
	}
	if g.session.Mode() != ModeRecorded || g.session.Step() != 100 || !g.cameraOn() {
		t.Errorf("mode %v, step %d, camera %v", g.session.Mode(), g.session.Step(), g.cameraOn())
	}
	if p, ok := g.session.Selected(); !ok || p.ID != 30 {
		t.Errorf("selected %v, %v", p.ID, ok)
	}
	// The controls show the inputs of the recorded run.
	if g.controls.Profile != 4 || g.controls.Seed != 2 || g.controls.Founders != 1 || g.controls.Cooperativity != 2 || g.controls.CoreWeight != 10 {
		t.Errorf("controls %+v", g.controls)
	}
	if want := "Showing seed 2 · Reversed solvent patches · recorded run reversed-patches-seed2"; g.status != want {
		t.Errorf("status %q, want %q", g.status, want)
	}
	if got := g.modeNote(); got != "Recorded run · reversed-patches-seed2" {
		t.Errorf("mode note %q", got)
	}

	o.Select = 9999
	if g := newGame(t, o); g.startErr == nil {
		t.Error("selecting a gel that does not exist went unreported")
	}
	o = defaults()
	o.Fixture = "no-such-case"
	if g := newGame(t, o); g.startErr == nil || g.session.Loaded() || !strings.HasPrefix(g.status, "Run failed. ") {
		t.Errorf("a missing recording: err %v, status %q", g.startErr, g.status)
	}
}

func TestInvalidInputShowsTheModelError(t *testing.T) {
	o := defaults()
	o.Params.Ions = 2
	g := newGame(t, o)
	if g.status != "Run failed. ions must be a number from 0 to 1" || g.session.Loaded() {
		t.Errorf("status %q, loaded %v", g.status, g.session.Loaded())
	}
	// The value stays on the panel, so pressing Run again reports it again.
	if g.controls.Ions != 2 {
		t.Errorf("the panel changed the rejected value to %v", g.controls.Ions)
	}
	g.togglePlay()
	if g.playing {
		t.Error("playback started without a run")
	}
	// Once the value is corrected the run opens at step 80, as a first run.
	g.controls.Ions = 0.75
	g.perform(actions{run: true})
	if !g.session.Loaded() || g.session.Step() != FirstStep {
		t.Errorf("after correcting the input: loaded %v, step %d", g.session.Loaded(), g.session.Step())
	}
}

func TestPlayback(t *testing.T) {
	g := newGame(t, defaults())
	g.perform(actions{seek: 150, hasSeek: true})
	g.perform(actions{play: true})
	if !g.playing {
		t.Fatal("Play did not start playback")
	}
	// One step per 110 ms: 66 updates at 60 per second are 1100 ms.
	ticks(g, 66)
	if got := g.session.Step(); got != 160 {
		t.Errorf("after 1.1 s from step 150: step %d, want 160", got)
	}
	if g.playing {
		t.Error("playback did not stop at the last step")
	}
	// Play at the end restarts from step 0.
	g.perform(actions{play: true})
	if !g.playing || g.session.Step() != 0 {
		t.Errorf("Play at the end: playing %v, step %d", g.playing, g.session.Step())
	}
	g.speed = 3 // 4×: 27.5 ms per step
	ticks(g, 33)
	if got := g.session.Step(); got != 20 {
		t.Errorf("after 0.55 s at 4×: step %d, want 20", got)
	}
	// Pause, and a drag of the step slider, stop playback.
	g.perform(actions{play: true})
	if g.playing {
		t.Error("Pause did not stop playback")
	}
	g.perform(actions{play: true})
	g.perform(actions{seek: 5, hasSeek: true})
	if g.playing || g.session.Step() != 5 {
		t.Errorf("after a seek: playing %v, step %d", g.playing, g.session.Step())
	}
}

func TestControlChangesNeedARunInReferenceMode(t *testing.T) {
	g := newGame(t, defaults())
	before := g.controls
	g.controls.Shear = 0.3
	g.controlsChanged(before, g.live)
	if g.status != StatusChanged {
		t.Errorf("status %q, want %q", g.status, StatusChanged)
	}
	if g.session.Frame().Shear != 0.65 || g.session.Exploratory() {
		t.Error("a control change altered a reference run")
	}
	g.perform(actions{run: true})
	if g.session.Frame().Shear != 0.3 || g.status != "Showing seed 7 · Constant water" {
		t.Errorf("after Run: shear %v, status %q", g.session.Frame().Shear, g.status)
	}
	// Ticking "Live changes" also waits for Run.
	g.live = true
	g.controlsChanged(g.controls, false)
	if g.status != StatusChanged || g.session.Mode() != ModeReference {
		t.Errorf("after ticking Live changes: status %q, mode %v", g.status, g.session.Mode())
	}
}

func TestLiveMode(t *testing.T) {
	o := defaults()
	o.Live = true
	g := newGame(t, o)
	if g.session.Mode() != ModeLive || g.session.Step() != 0 || g.session.Head() != 0 || !g.live {
		t.Fatalf("mode %v, step %d, head %d", g.session.Mode(), g.session.Step(), g.session.Head())
	}
	g.perform(actions{play: true})
	ticks(g, 66) // ten steps
	if g.session.Head() != 10 || g.session.Step() != 10 || !g.playing {
		t.Fatalf("after ten steps: head %d, step %d, playing %v", g.session.Head(), g.session.Step(), g.playing)
	}
	if got := g.modeNote(); got != "Live run · computed to step 10 of 160" {
		t.Errorf("mode note %q", got)
	}

	// Moving a slider applies from the next step and is recorded.
	before := g.controls
	g.controls.Shear = 1
	g.controlsChanged(before, true)
	if !g.session.Exploratory() || len(g.session.Schedule()) != 1 || g.session.Schedule()[0].Step != 10 {
		t.Fatalf("schedule %+v", g.session.Schedule())
	}
	if want := "From step 11: ions 0.75 · shear 1.00 · exchange 0.65 · feedback 0.85"; g.status != want {
		t.Errorf("status %q, want %q", g.status, want)
	}
	ticks(g, 7)
	if g.session.Step() != 11 || g.session.Frame().Shear != 1 {
		t.Errorf("step %d with shear %v", g.session.Step(), g.session.Frame().Shear)
	}

	// The profile, founders, seed and exponent need a restart.
	before = g.controls
	g.controls.Profile = 2
	g.controlsChanged(before, true)
	if g.status != StatusChanged || len(g.session.Schedule()) != 1 || g.session.Params().Profile != 0 {
		t.Errorf("after changing the profile: status %q, schedule %+v", g.status, g.session.Schedule())
	}
	g.perform(actions{run: true})
	if g.session.Mode() != ModeLive || g.session.Head() != 0 || g.session.Exploratory() || g.session.Params().Profile != 2 || g.playing {
		t.Errorf("after a restart: head %d, exploratory %v, profile %d", g.session.Head(), g.session.Exploratory(), g.session.Params().Profile)
	}
	// The restart begins from the conditions on the panel, here the changed shear.
	if g.session.Params().Shear != 1 {
		t.Errorf("the restart used shear %v", g.session.Params().Shear)
	}
}

func TestExportActionsReportThePath(t *testing.T) {
	o := defaults()
	o.ExportDir = t.TempDir()
	g := newGame(t, o)
	g.perform(actions{exportRun: true})
	if want := "Saved " + filepath.Join(o.ExportDir, "microgel-chamber-seed-7.json"); g.status != want {
		t.Errorf("status %q, want %q", g.status, want)
	}
	g.perform(actions{exportCamera: true})
	if want := "Saved " + filepath.Join(o.ExportDir, "camera-detections.json"); g.status != want {
		t.Errorf("status %q, want %q", g.status, want)
	}

	o.Fixture = "default-seed7"
	g = newGame(t, o)
	g.perform(actions{exportRun: true})
	if !strings.HasPrefix(g.status, "Export failed. ") {
		t.Errorf("exporting a recorded run: status %q", g.status)
	}
}

func TestSelectionActions(t *testing.T) {
	o := defaults()
	o.Fixture = "default-seed7"
	g := newGame(t, o)
	g.perform(actions{selectID: 35, hasSelect: true})
	if p, ok := g.session.Selected(); !ok || p.ID != 35 {
		t.Fatalf("selected %v, %v", p.ID, ok)
	}
	g.perform(actions{deselect: true})
	if _, ok := g.session.Selected(); ok {
		t.Error("the selection was not cleared")
	}
}

func TestControls(t *testing.T) {
	p, in := chamber.DefaultParams(), observe.DefaultInstrument()
	c := ControlsFrom(p, in)
	if c.Params() != p || c.Instrument() != in {
		t.Errorf("controls do not round-trip: %+v", c)
	}
	next := chamber.Conditions{Ions: 0.1, Shear: 0.2, Exchange: 0.3, Feedback: 0.35}
	if got := c.WithConditions(next); got.Conditions() != next || NeedsRestart(c, got) {
		t.Errorf("WithConditions: %+v", got)
	}
	other := c
	other.Cadence = 8
	if !NeedsRestart(c, other) {
		t.Error("a cadence change does not need a restart")
	}

	labels, index := Feedback.Options(0.85)
	if len(labels) != 4 || labels[index] != "Strong mesh feedback · 0.85" {
		t.Errorf("Feedback.Options(0.85) = %v, %d", labels, index)
	}
	labels, index = Feedback.Options(0.5)
	if len(labels) != 5 || labels[index] != "Mesh feedback · 0.50" {
		t.Errorf("Feedback.Options(0.5) = %v, %d", labels, index)
	}
	if Feedback.Pick(0, 0.5) != 0 || Feedback.Pick(4, 0.5) != 0.5 || Feedback.Pick(-1, 0.5) != 0.5 {
		t.Error("Feedback.Pick")
	}
	if labels, index = Cooperativity.Options(4); labels[index] != "Cooperative · exponent 4" {
		t.Errorf("Cooperativity.Options(4) = %v, %d", labels, index)
	}
	if labels, index = CoreWeight.Options(25); labels[index] != "25 × bulk material" {
		t.Errorf("CoreWeight.Options(25) = %v, %d", labels, index)
	}
	if len(ProfileLabels) != len(chamber.Profiles) || len(SpeedLabels) != len(SpeedFactors) {
		t.Error("label lists and their values differ in length")
	}

	// A slider value is the float64 that the browser's text "0.15" parses to.
	if got := Limits.Slider(0.05 * 3); got != 0.15 {
		t.Errorf("Limits.Slider(0.05*3) = %v", got)
	}
	for v, want := range map[float64]float64{-0.2: 0, 1.7: 1, 0.674: 0.65, 0.676: 0.7} {
		if got := Limits.Slider(v); got != want {
			t.Errorf("Limits.Slider(%v) = %v, want %v", v, got, want)
		}
	}
	if Limits.Seed(-4) != 0 || Limits.Seed(2000000) != 1000000 || Limits.Cadence(0) != 1 || Limits.Cadence(99) != 40 {
		t.Error("integer limits")
	}
	if Limits.Temperature(50) != 40 || Limits.Temperature(21.96) != 22 || Limits.PH(7.2) != 7.3 || Limits.PH(7.456) != 7.46 ||
		Limits.DiameterFloor(0) != 0.1 || Limits.DiameterFloor(12) != 10 {
		t.Error("float limits")
	}
}

// update runs the real Update, widgets included, for n ticks. No window is
// open, so the pointer and the keyboard report nothing.
func update(t *testing.T, g *Game, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := g.Update(); err != nil {
			t.Fatalf("Update %d: %v", i, err)
		}
	}
}

func TestWidgetsBuildInEveryState(t *testing.T) {
	recordedRun := defaults()
	recordedRun.Fixture = "default-seed7"
	selected := recordedRun
	selected.Select, selected.HasSelect = 35, true
	camera := recordedRun
	camera.View = ViewCamera
	expanded := recordedRun
	expanded.ExpandSensitivity = true
	small := expanded
	small.Width, small.Height = 1100, 700
	live := defaults()
	live.Live, live.Step, live.HasStep = true, 60, true
	live.Schedule = []chamber.ScheduleEntry{{Step: 40, Conditions: chamber.Conditions{Ions: 0.3, Shear: 1, Exchange: 0.65, Feedback: 0.35}}}
	invalid := defaults()
	invalid.Params.Profile, invalid.Params.Feedback, invalid.Params.Cooperativity, invalid.Instrument.CoreWeight = 9, 0.5, 3, 25

	for name, o := range map[string]Options{
		"computed": defaults(), "recorded": recordedRun, "selected": selected, "camera": camera,
		"expanded": expanded, "small": small, "live": live, "invalid": invalid,
	} {
		g := newGame(t, o)
		before := g.controls
		update(t, g, 5)
		if name == "live" {
			// A live run shows the conditions in force at the step on display.
			if g.controls.Conditions() != o.Schedule[0].Conditions || len(g.session.Schedule()) != 1 {
				t.Errorf("live: controls %+v, schedule %+v", g.controls.Conditions(), g.session.Schedule())
			}
			before = before.WithConditions(g.controls.Conditions())
		}
		if g.controls != before {
			t.Errorf("%s: building the widgets changed the controls from %+v to %+v", name, before, g.controls)
		}
		for _, panel := range []string{"playback", "conditions", "results"} {
			if g.panels[panel].Bounds.Empty() {
				t.Errorf("%s: the %s window was not built", name, panel)
			}
		}
		if name == "expanded" != g.sectionOpen["sensitivity"] && name != "small" {
			t.Errorf("%s: sensitivity group open = %v", name, g.sectionOpen["sensitivity"])
		}
	}
}

// At the default window size every control and every readout is visible
// without scrolling, for a reference run and for a live run with its marker.
func TestPanelsFitTheDefaultWindow(t *testing.T) {
	live := defaults()
	live.Live, live.Step, live.HasStep = true, 60, true
	live.Schedule = []chamber.ScheduleEntry{{Step: 40, Conditions: chamber.Conditions{Ions: 0.3, Shear: 1, Exchange: 0.65, Feedback: 0.35}}}
	for name, o := range map[string]Options{"reference": defaults(), "live": live} {
		g := newGame(t, o)
		update(t, g, 5)
		for panel, c := range g.panels {
			// debugui adds its padding of 5 pixels on each side of the content.
			if c.ContentSize.Y+10 > c.BodyBounds.Dy() || c.ContentSize.X+10 > c.BodyBounds.Dx() {
				t.Errorf("%s: the %s window needs %v but shows %v", name, panel, c.ContentSize, c.BodyBounds.Size())
			}
		}
	}

	// The check can fail: at 1100 × 700 with the sensitivity group open the
	// conditions scroll, which is the intended behaviour there.
	small := defaults()
	small.Width, small.Height, small.ExpandSensitivity = 1100, 700, true
	g := newGame(t, small)
	update(t, g, 5)
	if c := g.panels["conditions"]; c.ContentSize.Y+10 <= c.BodyBounds.Dy() {
		t.Errorf("the small window shows all %v of the open conditions in %v", c.ContentSize, c.BodyBounds.Size())
	}
}

// A new window size rebuilds the debugui windows at their new places and
// keeps a collapsible group as the user left it.
func TestResizeRebuildsThePanels(t *testing.T) {
	o := defaults()
	o.ExpandSensitivity = true
	g := newGame(t, o)
	update(t, g, 3)
	wide := g.panels["conditions"].Bounds
	g.Layout(1100, 700)
	update(t, g, 3)
	narrow := g.panels["conditions"].Bounds
	if narrow == wide || narrow != g.layout.Conditions || g.layout.Size.X != 1100 {
		t.Errorf("conditions window at %v after a resize, layout wants %v", narrow, g.layout.Conditions)
	}
	if !g.sectionOpen["sensitivity"] || !g.sectionOpen["audit"] {
		t.Error("a resize closed an open group")
	}
}
