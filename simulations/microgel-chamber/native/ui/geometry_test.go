package ui

import (
	"math"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-12*math.Max(1, math.Abs(b)) }

func TestRadius(t *testing.T) {
	if got, want := Radius(5, 900, 445), 445*0.041; !near(got, want) {
		t.Errorf("Radius(5, 900, 445) = %v, want %v", got, want)
	}
	if got, want := Radius(20, 400, 900), 400*0.041*2; !near(got, want) {
		t.Errorf("Radius(20, 400, 900) = %v, want %v", got, want)
	}
	if got := Radius(0.01, 100, 100); got != 4 {
		t.Errorf("a tiny gel has radius %v, want the 4 pixel floor", got)
	}
}

func TestOutline(t *testing.T) {
	const id, r = 7, 10.0
	out := Outline(id, r)
	if len(out) != OutlineVertices {
		t.Fatalf("%d vertices, want %d", len(out), OutlineVertices)
	}
	// Vertex 0 lies on the positive x axis.
	want := r * (1 + 0.11*math.Cos(7) + 0.07*math.Sin(7*0.7))
	if !near(out[0].X, want) || out[0].Y != 0 {
		t.Errorf("vertex 0 = %+v, want (%v, 0)", out[0], want)
	}
	// Vertex 15 is a quarter turn on: angle pi/2.
	a := math.Pi / 2
	shape := r * (1 + 0.11*math.Cos(3*a+7) + 0.07*math.Sin(5*a+7*0.7))
	if !near(out[15].Y, shape*math.Sin(a)) {
		t.Errorf("vertex 15 y = %v, want %v", out[15].Y, shape)
	}
	for i, v := range out {
		if d := math.Hypot(v.X, v.Y); d < 0.82*r-1e-9 || d > 1.18*r+1e-9 {
			t.Errorf("vertex %d lies %v from the centre, outside 0.82r..1.18r", i, d)
		}
	}
	if other := Outline(8, r); other[0] == out[0] {
		t.Error("two IDs share an outline")
	}
}

func TestPackingDots(t *testing.T) {
	for _, c := range []struct {
		packing float64
		want    int
	}{{0, 2}, {0.04, 2}, {0.05, 3}, {0.25, 5}, {0.47, 7}, {1, 12}} {
		if got := DotCount(c.packing); got != c.want {
			t.Errorf("DotCount(%v) = %d, want %d", c.packing, got, c.want)
		}
	}
	dots := PackingDots(3, 0.47, 20)
	if len(dots) != 7 {
		t.Fatalf("%d dots, want 7", len(dots))
	}
	rad := 20 * 0.72 * math.Sqrt(0.5/7)
	if !near(dots[0].X, math.Cos(3)*rad) || !near(dots[0].Y, math.Sin(3)*rad) {
		t.Errorf("dot 0 = %+v", dots[0])
	}
	for i, d := range dots {
		if math.Hypot(d.X, d.Y) > 20*0.72 {
			t.Errorf("dot %d lies outside 0.72 r", i)
		}
	}
}

func TestSpecks(t *testing.T) {
	if got := SpeckCount(100); got != 200 {
		t.Errorf("SpeckCount(100) = %d, want 200", got)
	}
	if got := SpeckCount(3.727194123483263); got != 7 {
		t.Errorf("SpeckCount(3.73) = %d, want 7", got)
	}
	if got := SpeckCount(-1); got != 0 {
		t.Errorf("SpeckCount(-1) = %d, want 0", got)
	}
	if p := Speck(0, 0); p != (Point{0, 0}) {
		t.Errorf("Speck(0, 0) = %+v, want the origin", p)
	}
	want := math.Mod(3*0.618034+0.0014*80*math.Sin(4)+2, 1)
	if p := Speck(3, 80); !near(p.X, want) {
		t.Errorf("Speck(3, 80).X = %v, want %v", p.X, want)
	}
	for i := 0; i < 200; i++ {
		for _, step := range []int{0, 80, 160} {
			if p := Speck(i, step); p.X < 0 || p.X >= 1 || p.Y < 0 || p.Y >= 1 {
				t.Fatalf("Speck(%d, %d) = %+v lies outside the field", i, step, p)
			}
		}
	}
}

func TestStripeShift(t *testing.T) {
	for profile := 0; profile < 3; profile++ {
		if got := StripeShift(10, profile, 100); got != 0 {
			t.Errorf("profile %d has stripe shift %v, want 0", profile, got)
		}
	}
	want := math.Sin(2 * math.Pi * 10.5 / 80)
	for _, c := range []struct {
		profile, step int
		want          float64
	}{{3, 0, want}, {3, 159, want}, {4, 79, want}, {4, 80, -want}, {4, 160, -want}} {
		if got := StripeShift(10, c.profile, c.step); !near(got, c.want) {
			t.Errorf("StripeShift(10, %d, %d) = %v, want %v", c.profile, c.step, got, c.want)
		}
	}
	if StripeShift(0, 3, 0) <= 0 || StripeShift(Stripes-1, 3, 0) >= 0 {
		t.Error("the left half should favour tight packing and the right half loose packing")
	}
}

func TestHitTest(t *testing.T) {
	particles := []chamber.Particle{
		{ID: 1, Mass: 5, X: 0.25, Y: 0.5},
		{ID: 2, Mass: 5, X: 0.30, Y: 0.5},
		{ID: 3, Mass: 20, X: 0.80, Y: 0.5},
	}
	const w, h = 1000.0, 500.0
	r := Radius(5, w, h) // 20.5
	for _, c := range []struct {
		name string
		x, y float64
		id   int
		ok   bool
	}{
		{"centre of 1", 250, 250, 1, true},
		{"within reach of both, nearer to 2", 275.2, 250, 2, true},
		{"within reach of both, nearer to 1", 274.8, 250, 1, true},
		{"within reach of 2 only", 280, 250, 2, true},
		{"just inside radius + 5", 250 - (r + 5) + 0.01, 250, 1, true},
		{"just outside radius + 5", 250 - (r + 5) - 0.01, 250, 0, false},
		{"empty water", 550, 100, 0, false},
		{"the large gel reaches further", 800 + Radius(20, w, h) + 4, 250, 3, true},
	} {
		id, ok := HitTest(particles, c.x, c.y, w, h)
		if id != c.id || ok != c.ok {
			t.Errorf("%s: got (%d, %v), want (%d, %v)", c.name, id, ok, c.id, c.ok)
		}
	}
	if _, ok := HitTest(nil, 10, 10, w, h); ok {
		t.Error("an empty field has a hit")
	}
}

func TestTrail(t *testing.T) {
	at := func(x, y float64) chamber.Frame {
		return chamber.Frame{Particles: []chamber.Particle{{ID: 9, X: x, Y: y}, {ID: 4, X: 0.5, Y: 0.5}}}
	}
	frames := []chamber.Frame{
		{},            // 0: not yet born
		at(0.90, 0.5), // 1
		at(0.95, 0.5), // 2
		at(0.99, 0.5), // 3
		at(0.02, 0.5), // 4: wrapped around in x
		at(0.05, 0.5), // 5
		{},            // 6: absent
		at(0.07, 0.9), // 7
		at(0.07, 0.1), // 8: wrapped around in y
	}
	runs := Trail(frames, 8, 9)
	want := [][]Point{{{0.90, 0.5}, {0.95, 0.5}, {0.99, 0.5}}, {{0.02, 0.5}, {0.05, 0.5}}, {{0.07, 0.9}}, {{0.07, 0.1}}}
	if len(runs) != len(want) {
		t.Fatalf("%d runs, want %d: %v", len(runs), len(want), runs)
	}
	for i := range want {
		if len(runs[i]) != len(want[i]) {
			t.Fatalf("run %d = %v, want %v", i, runs[i], want[i])
		}
		for j := range want[i] {
			if runs[i][j] != want[i][j] {
				t.Errorf("run %d point %d = %v, want %v", i, j, runs[i][j], want[i][j])
			}
		}
	}
	if got := Trail(frames, 3, 9); len(got) != 1 || len(got[0]) != 3 {
		t.Errorf("trail up to step 3 = %v, want one run of three points", got)
	}
	if got := Trail(frames, 8, 77); got != nil {
		t.Errorf("an unknown gel has the trail %v", got)
	}

	// The trail reaches back TrailSteps steps and no further.
	long := make([]chamber.Frame, 100)
	for i := range long {
		long[i] = at(0.3, 0.3+0.001*float64(i))
	}
	if got := Trail(long, 99, 9); len(got) != 1 || len(got[0]) != TrailSteps+1 {
		t.Errorf("a long trail has %d points, want %d", len(got[0]), TrailSteps+1)
	}
}

func TestDashes(t *testing.T) {
	got := Dashes([]Point{{0, 0}, {12, 0}}, 3, 3)
	want := [][2]Point{{{0, 0}, {3, 0}}, {{6, 0}, {9, 0}}}
	if len(got) != len(want) {
		t.Fatalf("dashes = %v, want %v", got, want)
	}
	for i := range want {
		if !near(got[i][0].X, want[i][0].X) || !near(got[i][1].X, want[i][1].X) {
			t.Errorf("dash %d = %v, want %v", i, got[i], want[i])
		}
	}

	// The pattern runs on around a corner: 2 drawn before it and 1 after.
	corner := Dashes([]Point{{0, 0}, {2, 0}, {2, 10}}, 3, 3)
	if len(corner) != 3 {
		t.Fatalf("dashes around a corner = %v", corner)
	}
	if !near(corner[1][1].Y, 1) || !near(corner[2][0].Y, 4) || !near(corner[2][1].Y, 7) {
		t.Errorf("dashes around a corner = %v", corner)
	}

	var drawn float64
	for _, d := range Dashes([]Point{{0, 0}, {30, 40}}, 5, 4) {
		drawn += math.Hypot(d[1].X-d[0].X, d[1].Y-d[0].Y)
	}
	if !near(drawn, 30) { // 50 long: five full dashes of 5 and one of 5 that ends at 50
		t.Errorf("drawn length = %v, want 30", drawn)
	}
	if Dashes([]Point{{1, 1}}, 3, 3) != nil || Dashes(nil, 3, 3) != nil || Dashes([]Point{{0, 0}, {5, 0}}, 0, 3) != nil {
		t.Error("a degenerate line or pattern has dashes")
	}
}

func TestGlow(t *testing.T) {
	const r = 20.0
	focus := GlowFocus(r)
	if focus != (Point{-5, -5}) {
		t.Fatalf("focus = %+v, want (-5, -5)", focus)
	}
	if got := GlowT(focus, r); got != 0 {
		t.Errorf("GlowT at the focus = %v, want 0", got)
	}
	// Every point of the outer circle (radius 1.25 r around the centre) is at 1.
	for _, a := range []float64{0, 1, 2.5, 4, 5.5} {
		p := Point{1.25 * r * math.Cos(a), 1.25 * r * math.Sin(a)}
		if got := GlowT(p, r); math.Abs(got-1) > 1e-9 {
			t.Errorf("GlowT on the outer circle at angle %v = %v, want 1", a, got)
		}
		// Half way from the focus to that point is at 0.5.
		half := Point{(focus.X + p.X) / 2, (focus.Y + p.Y) / 2}
		if got := GlowT(half, r); math.Abs(got-0.5) > 1e-9 {
			t.Errorf("GlowT half way at angle %v = %v, want 0.5", a, got)
		}
	}
	for _, c := range []struct{ t, want float64 }{
		{-1, 0xa8 / 255.0}, {0, 0xa8 / 255.0}, {0.68, 0x45 / 255.0}, {1, 0x08 / 255.0}, {2, 0x08 / 255.0},
		{0.34, (0xa8 + 0x45) / 2.0 / 255.0}, {0.84, (0x45 + 0x08) / 2.0 / 255.0},
	} {
		if got := GlowAlpha(c.t); math.Abs(got-c.want) > 1e-3 {
			t.Errorf("GlowAlpha(%v) = %v, want %v", c.t, got, c.want)
		}
	}
	if GlowKneeAlong(0.5) != 1 || !near(GlowKneeAlong(0.85), 0.8) {
		t.Errorf("GlowKneeAlong = %v, %v", GlowKneeAlong(0.5), GlowKneeAlong(0.85))
	}
	// The outline stays inside the outer circle, so every vertex has a colour.
	for id := 1; id < 40; id++ {
		for _, v := range Outline(id, r) {
			if tt := GlowT(v, r); tt <= 0 || tt >= 1 {
				t.Fatalf("gel %d has an outline vertex at gradient position %v", id, tt)
			}
		}
	}
}
