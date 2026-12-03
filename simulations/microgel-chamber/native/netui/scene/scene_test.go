package scene

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// trace splats blobs into a fresh grid and returns the loops at a level.
func trace(t *testing.T, minHole float64, level float32, blobs ...Point) (*Contours, *Grid) {
	t.Helper()
	var g Grid
	g.Reset(30, 30, 0.4, 3)
	for _, b := range blobs {
		g.Splat(b.X, b.Y, 1.5)
	}
	var c Contours
	c.Trace(&g, level, 0, minHole)
	return &c, &g
}

func TestContourDisc(t *testing.T) {
	c, _ := trace(t, 0, 0.5, Point{15, 15})
	if len(c.Loops) != 1 || c.Loops[0].Area <= 0 {
		t.Fatalf("a lone blob should give one outer loop, got %+v", c.Loops)
	}
	// The bump (1-u²)³ is 0.5 at u² = 1-0.5^(1/3), so the radius is 1.5·sqrt of that.
	want := math.Pi * 1.5 * 1.5 * (1 - math.Cbrt(0.5))
	if got := c.Loops[0].Area; math.Abs(got-want)/want > 0.10 {
		t.Errorf("disc area %.3f, want %.3f", got, want)
	}
}

func TestContourRingHasHole(t *testing.T) {
	var blobs []Point
	for k := range 24 {
		a := 2 * math.Pi * float64(k) / 24
		blobs = append(blobs, Point{15 + 4*math.Cos(a), 15 + 4*math.Sin(a)})
	}
	c, _ := trace(t, 0, 0.5, blobs...)
	outer, holes := 0, 0
	for _, l := range c.Loops {
		if l.Area > 0 {
			outer++
		} else {
			holes++
		}
	}
	if outer != 1 || holes != 1 {
		t.Fatalf("a ring should give one outer loop and one hole, got %d and %d", outer, holes)
	}
	// A hole below the size limit is dropped.
	c, _ = trace(t, 1e6, 0.5, blobs...)
	if len(c.Loops) != 1 {
		t.Errorf("a small hole should be left out, got %d loops", len(c.Loops))
	}
}

func TestContourTouchingDiscs(t *testing.T) {
	joined, _ := trace(t, 0, 0.5, Point{14.5, 15}, Point{15.5, 15})
	if len(joined.Loops) != 1 {
		t.Errorf("discs 1 µm apart should join into one outline, got %d", len(joined.Loops))
	}
	apart, _ := trace(t, 0, 0.5, Point{12, 15}, Point{18, 15})
	if len(apart.Loops) != 2 {
		t.Errorf("discs 6 µm apart should stay two outlines, got %d", len(apart.Loops))
	}
}

func TestContourFollowsMovementSmoothly(t *testing.T) {
	area := func(dx float64) float64 {
		c, _ := trace(t, 0, 0.5, Point{15 + dx, 15}, Point{16.2 + dx, 15.4})
		if len(c.Loops) != 1 {
			t.Fatalf("expected one loop, got %d", len(c.Loops))
		}
		return c.Loops[0].Area
	}
	prev := area(0)
	for k := 1; k <= 40; k++ {
		a := area(0.01 * float64(k))
		if math.Abs(a-prev) > 0.03*prev {
			t.Fatalf("outline area jumped from %.3f to %.3f for a 0.01 µm step", prev, a)
		}
		prev = a
	}
}

func TestAppendSmoothIsClosed(t *testing.T) {
	loop := []Point{{0, 0}, {2, 0}, {2, 2}, {0, 2}}
	path := AppendSmooth(nil, loop)
	if len(path) != 1+len(loop)+1 || path[0].Kind != MoveTo || path[len(path)-1].Kind != Close {
		t.Fatalf("unexpected path %+v", path)
	}
	// A quadratic B-spline stays inside the hull of its control polygon.
	for _, s := range path[1 : len(path)-1] {
		if s.P.X < 0 || s.P.X > 2 || s.P.Y < 0 || s.P.Y > 2 {
			t.Errorf("end point %v outside the control polygon", s.P)
		}
	}
	if got := AppendSmooth(nil, loop[:2]); len(got) != 0 {
		t.Errorf("two points are not a loop")
	}
}

func TestWrapDelta(t *testing.T) {
	for _, c := range []struct{ in, want float64 }{{0, 0}, {10, 10}, {70, -10}, {-70, 10}, {-30, -30}} {
		if got := WrapDelta(c.in, 80); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("WrapDelta(%g) = %g, want %g", c.in, got, c.want)
		}
	}
}

// chain returns a snapshot with n bonded blobs in a row, starting at x0 and
// wrapping at the field's width.
func chain(n int, x0, y, spacing float64) *network.Snapshot {
	s := &network.Snapshot{Width: 80, Height: 50, Time: 10}
	for i := range n {
		x := math.Mod(x0+float64(i)*spacing+80, 80)
		s.Blobs = append(s.Blobs, network.Blob{X: x, Y: y, Tight: i%2 == 0, Origin: network.OriginA, Joined: 1, Bonds: 2})
		if i > 0 {
			s.Bonds = append(s.Bonds, network.Bond{A: int32(i - 1), B: int32(i)})
		}
	}
	return s
}

func TestBodiesAcrossPeriodicBoundary(t *testing.T) {
	s := chain(14, 76.5, 20, 0.5) // from 76.5 to 83: crosses x = 80
	var b Builder
	sc := b.Build(s, nil, Options{})
	if got := len(b.Bodies()); got != 1 {
		t.Fatalf("one gel across the boundary, got %d bodies", got)
	}
	body := b.Bodies()[0]
	if body.Size != 14 || body.CX < 0 || body.CX >= 80 {
		t.Errorf("body %+v", body)
	}
	if !(body.MaxX > 80 || body.MinX < 0) {
		t.Errorf("extent should run over the boundary: %+v", body)
	}
	var left, right bool
	for _, it := range sc.Items {
		switch {
		case it.Layer == LayerBody && it.Kind == KindPath:
			for _, seg := range it.Path {
				left = left || seg.P.X < 0
				right = right || seg.P.X > 80
			}
		}
	}
	if !left && !right {
		t.Error("the outline should be drawn on both sides of the boundary")
	}
	// Bonds that wrap are drawn the short way: no line is longer than half the field.
	for _, it := range sc.Items {
		if it.Kind != KindLines || it.Layer != LayerBond {
			continue
		}
		for _, l := range it.Lines {
			if math.Hypot(l.X1-l.X0, l.Y1-l.Y0) > 5 {
				t.Fatalf("bond drawn the long way round: %+v", l)
			}
		}
	}
}

func TestDiscImageAtEdge(t *testing.T) {
	got := appendWrapped(nil, 0.1, 5, 0.3, 80)
	if len(got) != 2 || got[1].X != 80.1 {
		t.Errorf("left edge: %+v", got)
	}
	got = appendWrapped(nil, 79.9, 5, 0.3, 80)
	if len(got) != 2 || math.Abs(got[1].X-(-0.1)) > 1e-9 {
		t.Errorf("right edge: %+v", got)
	}
	if got = appendWrapped(nil, 40, 5, 0.3, 80); len(got) != 1 {
		t.Errorf("middle: %+v", got)
	}
}

func TestSmallComponentsAreNotGels(t *testing.T) {
	s := chain(5, 10, 10, 0.5)
	var b Builder
	b.Build(s, nil, Options{})
	if len(b.Bodies()) != 0 {
		t.Errorf("five blobs are below the minimum, got %d bodies", len(b.Bodies()))
	}
	if st := b.Stats(); st.Bound != 5 || st.Gels != 0 {
		t.Errorf("stats %+v", st)
	}
}

func TestAgeRamp(t *testing.T) {
	if AgeColour(0) != ageStops[0] || AgeColour(1) != ageStops[len(ageStops)-1] {
		t.Error("ramp endpoints")
	}
	prev := -1.0
	for k := 0; k <= 20; k++ {
		l := Luminance(AgeColour(float64(k) / 20))
		if l < prev {
			t.Fatalf("luminance falls at step %d", k)
		}
		prev = l
	}
	if AgeColour(-3) != AgeColour(0) || AgeColour(9) != AgeColour(1) {
		t.Error("the ramp should clamp")
	}
	// The darkest step must still be visible on the field.
	if r := (Luminance(AgeColour(0)) + 0.05) / (Luminance(FieldCentre) + 0.05); r < 1.5 {
		t.Errorf("contrast of the youngest material against the field is %.2f", r)
	}
}

func TestAgeFraction(t *testing.T) {
	cases := []struct {
		joined, now, want float64
		ok                bool
	}{
		{-1, 100, 0, false}, {0, 100, 1, true}, {100, 100, 0, true}, {75, 100, 0.25, true}, {0, 0, 1, true},
	}
	for _, c := range cases {
		got, ok := AgeFraction(c.joined, c.now)
		if got != c.want || ok != c.ok {
			t.Errorf("AgeFraction(%g, %g) = %g, %v", c.joined, c.now, got, ok)
		}
	}
}

func TestTensionAndModes(t *testing.T) {
	if TensionLevel(-1, 0.5) != 0 || TensionLevel(0, 0.5) != 0 || TensionLevel(5, 0.5) != TensionLevels-1 {
		t.Error("tension steps")
	}
	p0, w0 := TensionPaint(0)
	p1, w1 := TensionPaint(TensionLevels - 1)
	if w1 <= w0 || p1.Color == p0.Color || p1.Opacity < p0.Opacity {
		t.Errorf("a stretched bond should be warmer and thicker: %v %v %v %v", p0, w0, p1, w1)
	}
	for i, name := range ModeNames {
		if m, err := ParseMode(name); err != nil || int(m) != i {
			t.Errorf("ParseMode(%q) = %v, %v", name, m, err)
		}
	}
	if _, err := ParseMode("nope"); err == nil {
		t.Error("an unknown mode should fail")
	}
	if Mix(RGB{0, 0, 0}, RGB{200, 100, 50}, 0.5) != (RGB{100, 50, 25}) {
		t.Error("Mix")
	}
}

func TestFamilyColours(t *testing.T) {
	if FamilyColour(lineage.FamilyA) != Hex(0x78e2ca) || FamilyColour(lineage.FamilyB) != Hex(0xffba81) || FamilyColour(lineage.FamilyNew) != Hex(0xcbcaf6) {
		t.Error("family colours differ from the established look")
	}
	if FamilyColour(lineage.FamilyMixed) == FamilyColour(FamilyUntracked) {
		t.Error("mixed and untracked should be told apart")
	}
}

func syntheticScene(t *testing.T, o Options) (*Builder, *Scene, SyntheticState) {
	t.Helper()
	st := Synthetic(3000, 900)
	var b Builder
	sc := b.Build(&st.Snapshot, st.Gels, o)
	return &b, sc, st
}

func TestSyntheticBuildsEveryLayer(t *testing.T) {
	for mode := range Mode(len(ModeNames)) {
		_, sc, _ := syntheticScene(t, Options{Mode: mode, ShowTension: true})
		for _, c := range []struct {
			layer Layer
			kind  Kind
		}{{LayerBody, KindPath}, {LayerBlob, KindCircles}, {LayerBond, KindLines}, {LayerBath, KindCircles}, {LayerWall, KindLines}, {LayerOverlay, KindText}} {
			if items, _ := sc.Count(c.layer, c.kind); items == 0 {
				t.Errorf("mode %s: nothing on layer %s", ModeNames[mode], c.layer)
			}
		}
	}
}

func TestBuildIsRepeatable(t *testing.T) {
	st := Synthetic(3000, 900)
	var a, b Builder
	one := a.Build(&st.Snapshot, st.Gels, Options{Mode: ModeAge})
	n := len(one.Items)
	b.Build(&st.Snapshot, st.Gels, Options{Mode: ModeState})
	two := a.Build(&st.Snapshot, st.Gels, Options{Mode: ModeAge})
	if len(two.Items) != n {
		t.Errorf("a builder that is reused gives %d items, then %d", n, len(two.Items))
	}
}

func TestHit(t *testing.T) {
	b, _, st := syntheticScene(t, Options{})
	g := st.Gels[0]
	blob := st.Snapshot.Blobs[g.Blobs[0]]
	i, ok := b.Hit(&st.Snapshot, blob.X+0.1, blob.Y, 1)
	if !ok || b.Bodies()[i].Gel != g.ID {
		t.Errorf("a click on a blob should pick its gel, got %d %v", i, ok)
	}
	if _, ok := b.Hit(&st.Snapshot, -500, -500, 1); ok {
		t.Error("a click far from every gel should pick nothing")
	}
	// The hit works across the periodic boundary: a point just past x = 80 is near x ≈ 0 blobs.
	for _, body := range b.Bodies() {
		if body.MaxX > 80 {
			if _, ok := b.Hit(&st.Snapshot, 0.05, body.CY, 2); !ok && body.MaxX > 80.5 {
				t.Errorf("no hit across the boundary at y = %.1f", body.CY)
			}
			break
		}
	}
}

func TestSelectionHighlight(t *testing.T) {
	st := Synthetic(3000, 900)
	var b Builder
	sc := b.Build(&st.Snapshot, st.Gels, Options{Selected: st.Gels[2].ID, HasSelected: true})
	items, _ := sc.Count(LayerSelection, KindPath)
	_, labels := sc.Count(LayerSelection, KindText)
	if items != 1 || labels != 1 {
		t.Errorf("a selected gel needs an outline and an ID: %d, %d", items, labels)
	}
	sc = b.Build(&st.Snapshot, st.Gels, Options{Selected: 9999, HasSelected: true})
	if items, _ := sc.Count(LayerSelection, KindPath); items != 0 {
		t.Error("an unknown gel gets no highlight")
	}
}

func TestFlowLength(t *testing.T) {
	if FlowLength(5, 25, 50) != 0 {
		t.Error("no flow at the centre line")
	}
	if a, b := FlowLength(5, 40, 50), FlowLength(5, 10, 50); a <= 0 || b != -a {
		t.Errorf("the profile should be antisymmetric: %g %g", a, b)
	}
	if FlowLength(5, 45, 50) <= FlowLength(5, 35, 50) {
		t.Error("longer marks towards the wall")
	}
	if got := FlowLength(1e6, 50, 50); got != FlowLimit {
		t.Errorf("limit %g", got)
	}
}

func TestStampAndScaleBar(t *testing.T) {
	got := Stamp(12.34, Stats{Blobs: 10, Bound: 5, Gels: 1}, "")
	if got != "t = 12.3 s · 1 gel · 50.0% bound" {
		t.Errorf("stamp %q", got)
	}
	if got := Stamp(0, Stats{}, "note"); got != "t = 0.0 s · 0 gels · note" {
		t.Errorf("stamp %q", got)
	}
	if ScaleBar(80) != 10 || ScaleBar(1000) != 100 {
		t.Errorf("scale bars %g %g", ScaleBar(80), ScaleBar(1000))
	}
}

func TestSVGIsWellFormedAndMatchesScene(t *testing.T) {
	b, sc, _ := syntheticScene(t, Options{Mode: ModeFamily, ShowTension: true})
	_ = b
	var buf bytes.Buffer
	if err := WriteSVG(&buf, sc, 1200); err != nil {
		t.Fatal(err)
	}
	var paths, circles, texts, groups int
	layers := map[string]bool{}
	dec := xml.NewDecoder(bytes.NewReader(buf.Bytes()))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("not well formed: %v", err)
		}
		if el, ok := tok.(xml.StartElement); ok {
			switch el.Name.Local {
			case "path":
				paths++
			case "circle":
				circles++
			case "text":
				texts++
			case "g":
				groups++
			}
			for _, a := range el.Attr {
				if a.Name.Local == "data-layer" {
					layers[a.Value] = true
				}
			}
		}
	}
	var wantPaths, wantCircles, wantTexts int
	for _, it := range sc.Items {
		switch it.Kind {
		case KindPath, KindLines:
			wantPaths++
		case KindCircles:
			wantCircles += len(it.Circles)
		case KindText:
			wantTexts++
		}
	}
	if paths != wantPaths || circles != wantCircles || texts != wantTexts {
		t.Errorf("svg has %d paths, %d circles, %d texts; scene has %d, %d, %d", paths, circles, texts, wantPaths, wantCircles, wantTexts)
	}
	if !layers["body"] || !layers["bond"] || !layers["blob"] {
		t.Errorf("layers %v", layers)
	}
	if !strings.Contains(buf.String(), `width="1200" height="750"`) || !strings.Contains(buf.String(), `viewBox="0 0 80 50"`) {
		t.Errorf("svg header: %.300s", buf.String())
	}
}

func TestSVGEscapesText(t *testing.T) {
	sc := &Scene{Width: 10, Height: 10, Items: []Item{{Kind: KindText, Text: "a < b & c", Fill: Paint{Hex(0xffffff), 1}, Size: 1}}}
	var buf bytes.Buffer
	if err := WriteSVG(&buf, sc, 100); err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal(buf.Bytes(), new(struct{})); err != nil {
		t.Fatalf("not well formed: %v", err)
	}
	if !strings.Contains(buf.String(), "a &lt; b &amp; c") {
		t.Error("text not escaped")
	}
}

func TestSyntheticHasTheCasesTheBrief(t *testing.T) {
	st := Synthetic(3000, 900)
	s := &st.Snapshot
	var unbound, tight, loose, a, bth, bathPolymer, across int
	for _, b := range s.Blobs {
		if b.Bonds == 0 {
			unbound++
		}
		if b.Tight {
			tight++
		} else {
			loose++
		}
		switch b.Origin {
		case network.OriginA:
			a++
		case network.OriginB:
			bth++
		default:
			bathPolymer++
		}
	}
	for _, bd := range s.Bonds {
		if math.Abs(s.Blobs[bd.A].X-s.Blobs[bd.B].X) > s.Width/2 {
			across++
		}
	}
	if unbound == 0 || tight == 0 || loose == 0 || a == 0 || bth == 0 || bathPolymer == 0 || across == 0 {
		t.Errorf("synthetic state lacks a case: unbound %d tight %d loose %d A %d B %d bath %d wrapped bonds %d",
			unbound, tight, loose, a, bth, bathPolymer, across)
	}
}
