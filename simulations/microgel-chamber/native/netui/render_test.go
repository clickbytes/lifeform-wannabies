package netui

import (
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
)

func square(x, y, s float64) []scene.Seg {
	return []scene.Seg{
		{Kind: scene.MoveTo, P: scene.Point{X: x, Y: y}}, {Kind: scene.LineTo, P: scene.Point{X: x + s, Y: y}},
		{Kind: scene.LineTo, P: scene.Point{X: x + s, Y: y + s}}, {Kind: scene.LineTo, P: scene.Point{X: x, Y: y + s}},
		{Kind: scene.Close},
	}
}

func TestSubPathGroups(t *testing.T) {
	v := view{scale: 10}
	var path []scene.Seg
	path = append(path, square(0, 0, 10)...)   // outline
	path = append(path, square(300, 0, 5)...)  // a gel far away
	path = append(path, square(3, 3, 2)...)    // a hole inside the first
	path = append(path, square(300, 40, 5)...) // another far away
	parts := splitSubPaths(nil, path, v, 1)
	if len(parts) != 4 {
		t.Fatalf("pieces: %d", len(parts))
	}
	groups := groupSubPaths(parts, nil)
	if len(groups) != 3 || groups[0] != 2 || groups[1] != 3 || groups[2] != 4 {
		t.Fatalf("groups %v", groups)
	}
	// The hole travels with its outline.
	if a, b := parts[0], parts[1]; a.from != 0 || b.from != 10 {
		t.Errorf("pieces after grouping: %+v %+v", a, b)
	}
}

func TestFlattenAndStrip(t *testing.T) {
	v := view{scale: 10}
	path := scene.AppendSmooth(nil, []scene.Point{{X: 0, Y: 0}, {X: 5, Y: 0}, {X: 5, Y: 5}, {X: 0, Y: 5}})
	pts := flatten(nil, path, v)
	if len(pts) < 8 {
		t.Fatalf("a curve of 50 px should be cut into several points, got %d", len(pts))
	}
	r := &Renderer{}
	r.strip(pts, true, 2, rgba{r: 1, g: 1, b: 1, a: 1})
	if len(r.verts) != 4*len(pts) || len(r.index) != 3*6*len(pts) {
		t.Errorf("strip has %d vertices and %d indices for %d points", len(r.verts), len(r.index), len(pts))
	}
	for _, i := range r.index {
		if int(i) >= len(r.verts) {
			t.Fatalf("index %d out of range", i)
		}
	}
	r = &Renderer{}
	r.strip(pts[:1], false, 2, rgba{a: 1})
	if len(r.verts) != 0 {
		t.Error("one point is not a line")
	}
}
