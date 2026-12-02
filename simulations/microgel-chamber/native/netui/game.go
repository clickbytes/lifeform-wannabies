package netui

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// DefaultSeed is the random seed the window starts with. Seeds 1 to 32 are
// reserved for the planned comparison of the model.
const DefaultSeed = 900

// Title is the window title.
const Title = "Gel network · Project LIFE"

// Options configure the window.
type Options struct {
	Params network.Params
	// Interval is the simulated time between lineage observations in seconds.
	Interval float64
	// Seconds is the simulated time to compute before the window opens.
	Seconds float64
	// Speed is the requested multiple of real time. Paused opens the window
	// with the model at rest.
	Speed  float64
	Paused bool

	Mode        scene.Mode
	ShowTension bool
	Select      int
	HasSelect   bool

	// Synthetic shows the built-in synthetic scene instead of the engine.
	Synthetic bool
	// Snapshot, when set, is shown as a fixed state. SnapshotName is its file.
	Snapshot     *network.Snapshot
	SnapshotName string

	// Screenshot, when set, renders the window once into this PNG file and exits.
	Screenshot string
	// ScreenshotAfter is the number of updates to run before the screenshot.
	ScreenshotAfter int
	// BenchFrames, when positive, measures that many frames and exits.
	BenchFrames int
	// LiteralFamilies reads a gel that nucleated from the bath as a family of
	// its own, so that a merger with it is mixed. Off by default: the protocol's
	// comparison treats bath gels as neutral.
	LiteralFamilies bool
	// ExpandAssumed opens the "Assumed rates and sizes" group at the start.
	ExpandAssumed bool

	Width  int
	Height int
}

// Notes on the stamp of a state that is not a run of the model.
const (
	NoteSynthetic = "synthetic scene, not a model result"
	NoteSnapshot  = "snapshot file"
)

// Open prepares the state the options ask for: the synthetic scene, a
// snapshot, or a world advanced to the requested time. note marks a fixed
// state on the stamp.
func Open(o Options) (sim *Sim, note string, err error) {
	switch {
	case o.Synthetic:
		st := scene.Synthetic(o.Params.Blobs, o.Params.Seed)
		return NewStatic(st.Snapshot, st.Gels, st.Ancestry), NoteSynthetic, nil
	case o.Snapshot != nil:
		return NewFromSnapshot(*o.Snapshot), NoteSnapshot, nil
	}
	sim, err = NewSimRule(o.Params, o.Interval, o.LiteralFamilies)
	if err != nil {
		return nil, "", err
	}
	sim.AdvanceTo(o.Seconds)
	return sim, "", nil
}

// SceneOptions are the picture options for a run with inputs p, drawn so
// that the field is fieldPixels wide.
func SceneOptions(p network.Params, mode scene.Mode, tension bool, fieldWidth float64, fieldPixels int, note string) scene.Options {
	o := scene.Options{Mode: mode, ShowTension: tension, TensionScale: p.RuptureForce,
		RadiusTight: p.RadiusTight, RadiusLoose: p.RadiusLoose, Note: note}
	if fieldPixels > 0 && fieldWidth > 0 {
		o.Hairline = fieldWidth / float64(fieldPixels)
		o.LabelSize = 12 * o.Hairline
	}
	return o
}

// WriteSVG writes the field of the state the options ask for as a standalone
// SVG file, pixelWidth pixels wide. It needs no window.
func WriteSVG(o Options, path string, pixelWidth int) error {
	sim, note, err := Open(o)
	if err != nil {
		return err
	}
	var front network.Snapshot
	sim.Sync(&front)
	gels := sim.Observed().Gels
	so := SceneOptions(sim.Params(), o.Mode, o.ShowTension, front.Width, pixelWidth, note)
	if o.HasSelect {
		if _, ok := FindGel(gels, o.Select); !ok {
			return fmt.Errorf("gel #%d does not exist at %s s", o.Select, Fixed(front.Time, 1))
		}
		so.Selected, so.HasSelected = o.Select, true
	}
	var b scene.Builder
	sc := b.Build(&front, gels, so)
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := scene.WriteSVG(f, sc, pixelWidth); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// sceneKey is everything besides the snapshot that the scene depends on.
type sceneKey struct {
	mode        int
	tension     bool
	selected    int
	hasSel      bool
	fieldPixels int
	observation uint64
}

// Game is the window: it owns the run, the widgets' state and the renderer.
type Game struct {
	opts Options
	sim  *Sim
	note string
	// panel holds the inputs as the controls show them. The three live
	// inputs reach the run at once, the others at the next restart.
	panel network.Params

	front   network.Snapshot
	obs     Observed
	status  Status
	builder scene.Builder
	scene   *scene.Scene
	key     sceneKey

	mode     int
	tension  bool
	speed    int
	selected int
	hasSel   bool
	gel      GelReadout
	ages     [AgeBins]int
	aged     int
	message  string

	ui       debugui.DebugUI
	renderer *Renderer
	size     image.Point
	layout   Layout
	epoch    string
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
	bench    *benchRun
}

// compact reports whether a window of this height is too short for every
// group of the right column to start open. The essential rows stay in view
// and the groups open on demand.
func compact(height int) bool { return height < CompactBelow }

// CompactBelow is the window height under which the groups with the notes and
// the selected gel start closed.
const CompactBelow = 800

// settleTicks is how many updates debugui needs before its windows have their
// final content size and scroll bars.
const settleTicks = 4

// NewGame prepares the window and the first state. A state that cannot be
// prepared leaves the window usable, with the error on the status line.
func NewGame(o Options) (*Game, error) {
	if o.Width <= 0 {
		o.Width = DefaultWidth
	}
	if o.Height <= 0 {
		o.Height = DefaultHeight
	}
	if !(o.Speed > 0) {
		o.Speed = 1
	}
	o.ScreenshotAfter = max(o.ScreenshotAfter, settleTicks)
	r, err := NewRenderer()
	if err != nil {
		return nil, err
	}
	g := &Game{
		opts:        o,
		panel:       o.Params,
		mode:        int(o.Mode),
		tension:     o.ShowTension,
		speed:       SpeedIndex(o.Speed),
		renderer:    r,
		size:        image.Pt(o.Width, o.Height),
		gel:         NoGel,
		sectionOpen: map[string]bool{},
		sectionInit: map[string]bool{"assumed": o.ExpandAssumed, "selected": !compact(o.Height), "notes": !compact(o.Height)},
		panels:      map[string]debugui.ContainerLayout{},
	}
	sim, note, err := Open(o)
	if err != nil {
		g.startErr = err
		g.message = "The model did not start. " + err.Error()
		sim = NewStatic(network.Snapshot{Width: o.Params.Width, Height: o.Params.Height}, nil, nil)
	}
	g.attach(sim, note)
	if o.HasSelect {
		if _, ok := FindGel(g.obs.Gels, o.Select); ok {
			g.selected, g.hasSel = o.Select, true
		} else if g.startErr == nil {
			g.startErr = fmt.Errorf("gel #%d does not exist at %s s", o.Select, Fixed(g.front.Time, 1))
			g.message = g.startErr.Error()
		}
	}
	g.refreshGel()
	if o.BenchFrames > 0 {
		g.bench = newBenchRun(o.BenchFrames, &g.front)
	}
	// A screenshot and a benchmark show the prepared state. Otherwise the
	// model starts to run.
	if o.Screenshot == "" && o.BenchFrames == 0 {
		g.sim.SetSpeed(Speeds[g.speed])
		g.sim.SetPaused(o.Paused)
		g.sim.Start()
	}
	return g, nil
}

// attach makes a run the one on display.
func (g *Game) attach(sim *Sim, note string) {
	g.sim, g.note = sim, note
	g.front = network.Snapshot{}
	g.sim.Sync(&g.front)
	g.obs, g.status = g.sim.Observed(), g.sim.Status()
	g.panel = WithConditions(g.panel, g.sim.Conditions())
	g.scene = nil
}

// Close stops the stepping. The window calls it when it ends.
func (g *Game) Close() { g.sim.Stop() }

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
	aspect := FieldAspect
	if g.front.Width > 0 && g.front.Height > 0 {
		aspect = g.front.Width / g.front.Height
	}
	g.layout = ComputeLayout(g.size.X, g.size.Y, aspect)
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
	if g.shotDone || (g.bench != nil && g.bench.done) {
		return ebiten.Termination
	}
	g.ticks++
	g.relayout()

	changed := g.sim.Sync(&g.front)
	g.status = g.sim.Status()
	if obs := g.sim.Observed(); obs.Version != g.obs.Version {
		g.obs = obs
		g.follow()
		changed = true
	}
	if g.bench != nil {
		g.bench.jiggle(&g.front)
		changed = true
	}

	before := g.panel
	var act actions
	capture, err := g.ui.Update(func(ctx *debugui.Context) error {
		g.widgets(ctx, &act)
		return nil
	})
	if err != nil {
		return err
	}
	g.conditionsChanged(before)
	g.perform(act)
	// A screenshot and a benchmark must not depend on where the pointer or
	// the keyboard happen to be.
	if g.opts.Screenshot == "" && g.bench == nil {
		if capture&debugui.InputCapturingStateFocus == 0 && inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			g.sim.SetPaused(!g.status.Paused)
		}
		if capture&debugui.InputCapturingStateHover == 0 {
			g.pointer()
		}
	}
	g.rebuild(changed)
	return nil
}

// fieldPixels is the width of the field on the screen.
func (g *Game) fieldPixels() int { return g.layout.Field.Dx() }

// rebuild makes a new scene when the state or what is shown of it changed.
func (g *Game) rebuild(changed bool) {
	key := sceneKey{g.mode, g.tension, g.selected, g.hasSel, g.fieldPixels(), g.obs.Version}
	if !changed && g.scene != nil && key == g.key {
		return
	}
	o := SceneOptions(g.sim.Params(), scene.Mode(g.mode), g.tension, g.front.Width, g.fieldPixels(), g.note)
	o.Selected, o.HasSelected = g.selected, g.hasSel
	start := time.Now()
	g.scene = g.builder.Build(&g.front, g.obs.Gels, o)
	if g.bench != nil {
		g.bench.built(time.Since(start))
	}
	g.key = key
	if g.hasSel {
		g.refreshAges()
	}
}

// follow keeps the selection on its lineage after a new observation.
func (g *Game) follow() {
	if g.hasSel {
		if next, ok := FollowSelection(g.obs.Gels, g.selected); ok {
			g.selected = next
		}
	}
	g.refreshGel()
}

// refreshGel rereads the record of the selected gel.
func (g *Game) refreshGel() {
	g.ages, g.aged = [AgeBins]int{}, 0
	if !g.hasSel {
		g.gel = NoGel
		return
	}
	gel, live := FindGel(g.obs.Gels, g.selected)
	if !live {
		var known bool
		if gel, known = g.sim.Gel(g.selected); !known {
			g.gel = NoGel
			g.gel.Title = "Gel #" + strconv.Itoa(g.selected) + " is not known to the lineage tracker."
			return
		}
	}
	g.gel = ReadGel(gel, live, g.sim.Ancestry(g.selected))
	g.refreshAges()
}

func (g *Game) refreshAges() {
	if gel, ok := FindGel(g.obs.Gels, g.selected); ok {
		g.ages, g.aged = AgeHistogram(gel, &g.front)
	}
}

// conditionsChanged sends an edit of ions, shear rate or feedback to the run.
func (g *Game) conditionsChanged(before network.Params) {
	next := Conditions(g.panel)
	if next == Conditions(before) {
		return
	}
	switch err := g.sim.SetConditions(next); {
	case errors.Is(err, ErrStatic):
		g.message = "A fixed state does not respond to the conditions. Restart to run the model with them."
	case err != nil:
		g.panel = WithConditions(g.panel, g.sim.Conditions())
		g.message = "Change rejected. " + err.Error()
	default:
		g.message = "From " + Fixed(g.status.Time, 1) + " s: ions " + Fixed(next.Ions, 2) +
			" · shear " + Fixed(next.ShearRate, 1) + " /s · feedback " + Fixed(next.Feedback, 2)
	}
}

// actions are what the widgets asked for during one update.
type actions struct {
	toggle    bool
	step      bool
	second    bool
	restart   bool
	selectID  int
	hasSelect bool
	deselect  bool
}

func (g *Game) perform(act actions) {
	if act.toggle {
		g.sim.SetPaused(!g.status.Paused)
	}
	if act.step {
		g.sim.StepOnce(1)
	}
	if act.second {
		g.sim.StepOnce(int(1/g.sim.Params().Dt + 0.5))
	}
	if act.deselect {
		g.hasSel = false
		g.refreshGel()
	}
	if act.hasSelect {
		g.selected, g.hasSel = act.selectID, true
		g.refreshGel()
	}
	if act.restart {
		g.restart()
	}
}

// restart begins a new run from the inputs on the panel. When the engine
// refuses them the run on display stays.
func (g *Game) restart() {
	sim, err := NewSimRule(g.panel, g.opts.Interval, g.opts.LiteralFamilies)
	if err != nil {
		g.message = "Restart failed. " + err.Error()
		return
	}
	paused := g.status.Paused && g.status.Live
	g.sim.Stop()
	g.attach(sim, "")
	g.hasSel = false
	g.refreshGel()
	g.sim.SetSpeed(Speeds[g.speed])
	g.sim.SetPaused(paused)
	if g.opts.Screenshot == "" && g.bench == nil {
		g.sim.Start()
	}
	g.message = "New run · seed " + strconv.FormatUint(g.panel.Seed, 10) + " · " + strconv.Itoa(g.panel.Blobs) + " blobs"
}

// pointer selects the gel under a click on the field.
func (g *Game) pointer() {
	if g.scene == nil || !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	x, y := ebiten.CursorPosition()
	f := g.layout.Field
	if !image.Pt(x, y).In(f) {
		return
	}
	perPixel := g.front.Width / float64(f.Dx())
	index, ok := g.builder.Hit(&g.front, float64(x-f.Min.X)*perPixel, float64(y-f.Min.Y)*perPixel, HitReach)
	switch {
	case !ok:
		g.hasSel = false
	case !g.builder.Bodies()[index].Tracked:
		g.message = "That gel formed after the latest lineage observation. It gets an ID at the next one."
		return
	default:
		g.selected, g.hasSel = g.builder.Bodies()[index].Gel, true
	}
	g.refreshGel()
}

// HitReach is how far from the nearest blob centre a click still selects a
// gel, in micrometres: about the width of the soft edge of a body.
const HitReach = 1.2

// sourceNote says where the state on display came from.
func (g *Game) sourceNote() string {
	switch {
	case g.note == NoteSynthetic:
		return "Synthetic scene · not a model result"
	case g.note == NoteSnapshot:
		return "Snapshot · " + filepath.Base(g.opts.SnapshotName)
	case !g.status.Live:
		return "No model attached"
	}
	p := g.sim.Params()
	return "Live model · seed " + strconv.FormatUint(p.Seed, 10) + " · " + strconv.Itoa(len(g.front.Blobs)) + " blobs · step " + strconv.FormatInt(g.status.Step, 10)
}

// render paints the whole window.
func (g *Game) render(dst *ebiten.Image) {
	dst.Fill(colWindow)
	l, r := g.layout, g.renderer
	r.drawTitle(dst, l.FieldTitle, "Gel network", g.sourceNote())
	value, _ := ContrastText(g.obs)
	r.drawTitle(dst, l.ChartTitle, "Family contrast A − B", "tight fraction of eligible gels · latest "+value)

	f := l.Field
	if g.scene != nil {
		r.Draw(dst, f, g.scene)
	}
	vector.StrokeRect(dst, float32(f.Min.X)-0.5, float32(f.Min.Y)-0.5, float32(f.Dx())+1, float32(f.Dy())+1, 1, colPanelBorder, false)
	r.drawChart(dst, l.Chart, g.obs, g.front.Time)
	r.drawCaption(dst, l.Caption, HonestyNote)
	g.ui.Draw(dst)
}

// Draw paints the window, and in screenshot mode saves it once the widgets
// have settled.
func (g *Game) Draw(screen *ebiten.Image) {
	if g.bench != nil {
		start := time.Now()
		g.render(screen)
		g.bench.drawn(start, time.Since(start), g.builder.Stats())
		return
	}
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

// ErrStart wraps a failure to prepare the requested state in screenshot mode.
var ErrStart = errors.New("the requested state is not on display")

// Run opens the window and blocks until it closes. In screenshot mode it
// writes the PNG and returns. The PNG is written even when the state could
// not be prepared, so that the status line can be inspected, and the failure
// is returned as an error that wraps ErrStart. In benchmark mode it returns
// the measurement.
func Run(o Options) (*BenchResult, error) {
	g, err := NewGame(o)
	if err != nil {
		return nil, err
	}
	defer g.Close()
	ebiten.SetWindowTitle(Title)
	ebiten.SetWindowSize(g.opts.Width, g.opts.Height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(MinWidth, MinHeight, -1, -1)
	run := &ebiten.RunGameOptions{}
	if o.Screenshot != "" || o.BenchFrames > 0 {
		ebiten.SetRunnableOnUnfocused(true)
		run.InitUnfocused = true
		run.SkipTaskbar = true
	}
	if o.BenchFrames > 0 {
		// Without the wait for the display, the time from one frame to the
		// next is the full cost of a frame.
		ebiten.SetVsyncEnabled(false)
		ebiten.SetTPS(ebiten.SyncWithFPS)
	}
	if err := ebiten.RunGameWithOptions(g, run); err != nil {
		return nil, err
	}
	switch {
	case o.BenchFrames > 0:
		if !g.bench.done {
			return nil, errors.New("the window closed before the benchmark ended")
		}
		result := g.bench.result(g.opts.Width, g.opts.Height)
		return &result, nil
	case o.Screenshot == "":
		return nil, nil
	case g.shotErr != nil:
		return nil, g.shotErr
	case !g.shotDone:
		return nil, errors.New("the window closed before the screenshot was taken")
	case g.startErr != nil:
		return nil, fmt.Errorf("%w: %w", ErrStart, g.startErr)
	}
	return nil, nil
}
