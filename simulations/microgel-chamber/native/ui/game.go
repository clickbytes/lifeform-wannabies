package ui

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// Title is the window title, the same as the browser tab's.
const Title = "Microgel chamber · Project LIFE"

// FirstStep is the step shown after the first run, as in the browser view.
const FirstStep = 80

// Views of the particle field.
const (
	ViewState  = "state"
	ViewCamera = "camera"
)

// Options configure the window. The zero value of Step and Select means
// "not given" when the matching Has field is false.
type Options struct {
	Params     chamber.Params
	Instrument observe.Instrument

	// Live starts in live mode. Schedule replays earlier live changes.
	Live     bool
	Schedule []chamber.ScheduleEntry

	// Fixture names a recorded run to show instead of computing one.
	Fixture string

	Step      int
	HasStep   bool
	Select    int
	HasSelect bool
	View      string

	// ExportDir receives the exported files. Empty means the current directory.
	ExportDir string

	// Screenshot, when set, renders the window once into this PNG file and exits.
	Screenshot string
	// ScreenshotAfter is the number of updates to run before the screenshot.
	// The default lets the widgets settle. A larger number together with
	// Autoplay records where playback has got to after that many ticks.
	ScreenshotAfter int
	// Autoplay starts playback as soon as the window opens.
	Autoplay bool
	// ExpandSensitivity opens the "Camera & model sensitivity" group at the start.
	ExpandSensitivity bool

	Width  int
	Height int
}

// Game is the window: it owns the session, the widgets' state and the painter.
type Game struct {
	opts     Options
	session  *Session
	controls Controls

	live    bool // the "Live changes" choice for the next run
	view    int  // index into ViewLabels
	speed   int  // index into SpeedLabels
	playing bool
	clock   float64 // milliseconds since the last playback step
	status  string

	ui      debugui.DebugUI
	painter *painter
	size    image.Point
	layout  Layout
	epoch   string
	// sectionOpen is the state of each collapsible group as last drawn, and
	// sectionInit the state it starts from when the layout is rebuilt.
	sectionOpen map[string]bool
	sectionInit map[string]bool
	// panels holds the bounds and content size of each debugui window as of
	// the last update. A content size larger than the body means a scroll bar.
	panels map[string]debugui.ContainerLayout

	ticks    int
	shotDone bool
	shotErr  error
	startErr error
}

// NewGame prepares the window state and loads or computes the first run. A
// run that fails leaves the window usable, with the error on the status line.
func NewGame(o Options) (*Game, error) {
	if o.Width <= 0 {
		o.Width = DefaultWidth
	}
	if o.Height <= 0 {
		o.Height = DefaultHeight
	}
	o.ScreenshotAfter = max(o.ScreenshotAfter, settleTicks)
	p, err := newPainter()
	if err != nil {
		return nil, err
	}
	g := &Game{
		opts:        o,
		session:     NewSession(),
		controls:    ControlsFrom(o.Params, o.Instrument),
		live:        o.Live,
		speed:       1,
		painter:     p,
		size:        image.Pt(o.Width, o.Height),
		sectionOpen: map[string]bool{},
		panels:      map[string]debugui.ContainerLayout{},
		sectionInit: map[string]bool{"sensitivity": o.ExpandSensitivity, "audit": true, "camera": true},
		status:      StatusNoRun,
	}
	if o.View == ViewCamera {
		g.view = 1
	}
	g.start()
	if o.Autoplay {
		g.togglePlay()
	}
	return g, nil
}

// settleTicks is how many updates debugui needs before its windows have their
// final content size and scroll bars.
const settleTicks = 4

// start loads the recorded run or computes the first one.
func (g *Game) start() {
	o := g.opts
	step := FirstStep
	if o.HasStep {
		step = o.Step
	}
	switch {
	case o.Fixture != "":
		rec, err := LoadRecording(o.Fixture)
		if err == nil {
			err = g.session.LoadRecording(rec)
		}
		if err != nil {
			g.fail(err)
			return
		}
		g.controls = ControlsFrom(rec.Params, rec.Instrument)
		g.status = StatusShowing(rec.Params) + " · recorded run " + rec.Name
	case o.Live:
		if !o.HasStep {
			step = 0
		}
		if err := g.session.ReplayLive(o.Params, o.Instrument, o.Schedule, step); err != nil {
			g.fail(err)
			return
		}
		g.status = StatusShowing(o.Params)
	default:
		if err := g.session.RunReference(o.Params, o.Instrument); err != nil {
			g.fail(err)
			return
		}
		g.status = StatusShowing(o.Params)
	}
	g.session.SetStep(step)
	if o.HasSelect && !g.session.Select(o.Select) {
		g.startErr = fmt.Errorf("gel #%d does not exist at step %d", o.Select, g.session.Step())
	}
}

func (g *Game) fail(err error) {
	g.startErr = err
	g.status = StatusFailed(err)
}

// Layout reports the logical screen size. A screenshot always has the
// requested size, whatever the monitor allowed the window to be.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	if g.opts.Screenshot != "" {
		return g.opts.Width, g.opts.Height
	}
	g.size = image.Pt(max(outsideWidth, 1), max(outsideHeight, 1))
	return g.size.X, g.size.Y
}

// relayout recomputes the layout. debugui windows keep the bounds they were
// created with, so a new window size starts a new ID scope, which recreates
// them at their new places.
func (g *Game) relayout() {
	g.layout = ComputeLayout(g.size.X, g.size.Y)
	epoch := strconv.Itoa(g.size.X) + "x" + strconv.Itoa(g.size.Y)
	if epoch == g.epoch {
		return
	}
	if g.epoch != "" {
		for key, open := range g.sectionOpen {
			g.sectionInit[key] = open
		}
	}
	g.epoch = epoch
}

// Update advances the window by one tick.
func (g *Game) Update() error {
	if g.shotDone {
		return ebiten.Termination
	}
	g.ticks++
	g.relayout()
	// Playback moves first, so that the widgets built below and the field
	// drawn afterwards show the same step.
	g.playback()

	// During a live run the four changeable controls show what is in force at
	// the step on display.
	if g.session.Mode() == ModeLive {
		g.controls = g.controls.WithConditions(g.session.Conditions())
	}
	before, wasLive := g.controls, g.live
	var act actions
	capture, err := g.ui.Update(func(ctx *debugui.Context) error {
		g.widgets(ctx, &act)
		return nil
	})
	if err != nil {
		return err
	}
	g.controlsChanged(before, wasLive)
	g.perform(act)
	// A screenshot must not depend on where the pointer or the keyboard
	// happen to be, so only the widgets and playback run in that mode.
	if g.opts.Screenshot == "" {
		if capture&debugui.InputCapturingStateFocus == 0 {
			g.keys()
		}
		if capture&debugui.InputCapturingStateHover == 0 {
			g.pointer()
		}
	}
	return nil
}

// controlsChanged reacts to edits on the control panel. A live run takes ions,
// shear, exchange and feedback at once. Everything else waits for a new run.
func (g *Game) controlsChanged(before Controls, wasLive bool) {
	after := g.controls
	if after == before && g.live == wasLive {
		return
	}
	if g.session.Mode() != ModeLive {
		g.status = StatusChanged
		return
	}
	if next := after.Conditions(); next != before.Conditions() {
		if err := g.session.ApplyConditions(next); err != nil {
			g.status = "Change rejected. " + err.Error()
		} else {
			g.status = "From step " + strconv.Itoa(g.session.Step()+1) + ": ions " + ToFixed(next.Ions, 2) +
				" · shear " + ToFixed(next.Shear, 2) + " · exchange " + ToFixed(next.Exchange, 2) +
				" · feedback " + ToFixed(next.Feedback, 2)
		}
	}
	if NeedsRestart(before, after) || g.live != wasLive {
		g.status = StatusChanged
	}
}

// actions are what the widgets asked for during one update.
type actions struct {
	play         bool
	seek         int
	hasSeek      bool
	selectID     int
	hasSelect    bool
	deselect     bool
	run          bool
	exportRun    bool
	exportCamera bool
}

func (g *Game) perform(act actions) {
	if act.hasSeek {
		g.playing = false
		g.session.SetStep(act.seek)
	}
	if act.play {
		g.togglePlay()
	}
	if act.deselect {
		g.session.ClearSelection()
	}
	if act.hasSelect {
		g.session.Select(act.selectID)
	}
	if act.run {
		g.runExperiment()
	}
	if act.exportRun {
		g.report(g.session.ExportRun(g.opts.ExportDir))
	}
	if act.exportCamera {
		g.report(g.session.ExportCamera(g.opts.ExportDir))
	}
}

func (g *Game) report(path string, err error) {
	if err != nil {
		g.status = "Export failed. " + err.Error()
		return
	}
	g.status = "Saved " + path
}

// runExperiment computes a run from the control panel: all steps at once in
// reference mode, or a chamber at step 0 in live mode.
func (g *Game) runExperiment() {
	g.playing = false
	p, in := g.controls.Params(), g.controls.Instrument()
	first := !g.session.Loaded()
	var err error
	if g.live {
		err = g.session.StartLive(p, in)
	} else {
		err = g.session.RunReference(p, in)
	}
	if err != nil {
		g.status = StatusFailed(err)
		return
	}
	switch {
	case g.live:
		g.session.SetStep(0)
	case first:
		g.session.SetStep(FirstStep)
	}
	g.session.ClearSelection()
	g.status = StatusShowing(p)
}

func (g *Game) togglePlay() {
	if g.playing {
		g.playing = false
		return
	}
	if !g.session.Loaded() {
		return
	}
	if !g.session.CanAdvance() {
		g.session.SetStep(0)
	}
	g.playing, g.clock = true, 0
}

// stepForward moves one step and reports an error from a live step.
func (g *Game) stepForward() bool {
	moved, err := g.session.Advance()
	if err != nil {
		g.status = StatusFailed(err)
		return false
	}
	return moved
}

func (g *Game) playback() {
	if !g.playing {
		return
	}
	g.clock += 1000 / float64(ebiten.TPS())
	interval := StepInterval / SpeedFactors[min(max(g.speed, 0), len(SpeedFactors)-1)]
	for g.playing && g.clock >= interval {
		g.clock -= interval
		if !g.stepForward() || !g.session.CanAdvance() {
			g.playing = false
		}
	}
}

// repeating reports a key press and its auto-repeat while the key is held.
func repeating(key ebiten.Key) bool {
	d := inpututil.KeyPressDuration(key)
	return d == 1 || (d > 24 && d%3 == 0)
}

func (g *Game) keys() {
	if !g.session.Loaded() {
		return
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		g.togglePlay()
	case repeating(ebiten.KeyArrowLeft):
		g.playing = false
		g.session.SetStep(g.session.Step() - 1)
	case repeating(ebiten.KeyArrowRight):
		g.playing = false
		g.stepForward()
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		g.playing = false
		g.session.SetStep(0)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		g.playing = false
		g.session.SetStep(g.session.Head())
	}
}

// pointer selects the gel under a click in the particle view.
func (g *Game) pointer() {
	if g.view != 0 || !g.session.Loaded() || !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	x, y := ebiten.CursorPosition()
	f := g.layout.Field
	if !image.Pt(x, y).In(f) {
		return
	}
	g.session.SelectAt(float64(x-f.Min.X), float64(y-f.Min.Y), float64(f.Dx()), float64(f.Dy()))
}

// cameraOn reports whether the camera view is chosen.
func (g *Game) cameraOn() bool { return g.view == 1 }

// modeNote says where the run on display came from.
func (g *Game) modeNote() string {
	switch g.session.Mode() {
	case ModeReference:
		return "Reference run · all " + strconv.Itoa(chamber.Steps) + " steps computed"
	case ModeLive:
		return "Live run · computed to step " + strconv.Itoa(g.session.Head()) + " of " + strconv.Itoa(chamber.Steps)
	case ModeRecorded:
		return "Recorded run · " + g.session.Source()
	}
	return ""
}

// render paints the whole window.
func (g *Game) render(dst *ebiten.Image) {
	dst.Fill(ColWindow)
	l, p, s := g.layout, g.painter, g.session
	p.drawTitle(dst, l.FieldTitle, "Particle field", g.modeNote())
	p.drawTitle(dst, l.ChartTitle, "Packing through time", "A − B · relative units")

	f := l.Field
	switch camera, ok := s.CameraFrame(); {
	case !s.Loaded():
		vector.FillRect(dst, float32(f.Min.X), float32(f.Min.Y), float32(f.Dx()), float32(f.Dy()), colCameraBack, false)
		p.drawStamp(dst, f, StatusNoRun)
	case g.cameraOn() && ok:
		p.drawCamera(dst, f, camera, s.Observation().FieldUM)
		p.drawStamp(dst, f, CameraStamp(camera))
	default:
		frame := s.Frame()
		selected, hasSel := s.Selected()
		var trail [][]Point
		if hasSel {
			trail = Trail(s.Frames(), s.Step(), selected.ID)
		}
		p.drawField(dst, f, frame, s.Params().Profile, s.Step(), selected.ID, hasSel, trail)
		p.drawStamp(dst, f, Stamp(frame))
		p.drawFamilyKey(dst, f)
	}
	if s.Exploratory() {
		stamp := Stamp(s.Frame())
		if camera, ok := s.CameraFrame(); g.cameraOn() && ok {
			stamp = CameraStamp(camera)
		}
		p.drawMarker(dst, f, LiveMarker, p.stampWidth(stamp))
	}
	vector.StrokeRect(dst, float32(f.Min.X)-0.5, float32(f.Min.Y)-0.5, float32(f.Dx())+1, float32(f.Dy())+1, 1, colPanelBorder, false)

	p.drawChart(dst, l.Chart, s.Frames(), s.Step())
	p.drawChartLegend(dst, l.ChartLegend)
	g.ui.Draw(dst)
}

// Draw paints the window, and in screenshot mode saves it once the widgets
// have settled.
func (g *Game) Draw(screen *ebiten.Image) {
	if g.opts.Screenshot == "" || g.shotDone || g.ticks < g.opts.ScreenshotAfter {
		g.render(screen)
		return
	}
	w, h := g.opts.Width, g.opts.Height
	off := ebiten.NewImage(w, h)
	defer off.Deallocate()
	g.render(off)
	screen.DrawImage(off, nil)
	pix := make([]byte, 4*w*h)
	off.ReadPixels(pix)
	for i := 3; i < len(pix); i += 4 {
		pix[i] = 0xff
	}
	g.shotErr = writePNG(g.opts.Screenshot, &image.RGBA{Pix: pix, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)})
	g.shotDone = true
}

func writePNG(path string, img image.Image) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// ErrStart wraps a failure to load or compute the first run in screenshot mode.
var ErrStart = errors.New("the requested run is not on display")

// Run opens the window and blocks until it closes. In screenshot mode it
// writes the PNG and returns. The PNG is written even when the first run
// failed, so that the status line can be inspected, and the failure is
// returned as an error that wraps ErrStart.
func Run(o Options) error {
	g, err := NewGame(o)
	if err != nil {
		return err
	}
	ebiten.SetWindowTitle(Title)
	ebiten.SetWindowSize(g.opts.Width, g.opts.Height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(MinWidth, MinHeight, -1, -1)
	run := &ebiten.RunGameOptions{}
	if o.Screenshot != "" {
		ebiten.SetRunnableOnUnfocused(true)
		run.InitUnfocused = true
		run.SkipTaskbar = true
	}
	if err := ebiten.RunGameWithOptions(g, run); err != nil {
		return err
	}
	if o.Screenshot == "" {
		return nil
	}
	if g.shotErr != nil {
		return g.shotErr
	}
	if !g.shotDone {
		return errors.New("the window closed before the screenshot was taken")
	}
	if g.startErr != nil {
		return fmt.Errorf("%w: %w", ErrStart, g.startErr)
	}
	return nil
}
