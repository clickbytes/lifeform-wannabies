package netui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
)

// Renderer rasterises a scene with Ebitengine. Paths go through the vector
// package with anti-aliasing. The thousands of discs and line segments are
// turned into triangles here, each with a one-pixel fringe that fades to
// nothing, and are sent in a single draw call per run of such items: one
// vector path per blob would cost a draw call each.
type Renderer struct {
	fonts  *fonts
	verts  []ebiten.Vertex
	index  []uint32
	path   vector.Path
	parts  []subPath
	groups []int
	pts    [][2]float32
	// rings holds the unit circles used for discs, by number of corners.
	rings map[int][]float32
}

// NewRenderer loads the fonts.
func NewRenderer() (*Renderer, error) {
	f, err := newFonts()
	if err != nil {
		return nil, err
	}
	return &Renderer{fonts: f, rings: map[int][]float32{}}, nil
}

// view maps field coordinates to pixels.
type view struct {
	x0, y0 float64
	scale  float64
}

func (v view) x(x float64) float32 { return float32(v.x0 + x*v.scale) }
func (v view) y(y float64) float32 { return float32(v.y0 + y*v.scale) }

// Draw paints a scene into the rectangle r of the screen. The field is
// scaled to the width of r, and whatever falls outside r is cut off.
func (r *Renderer) Draw(screen *ebiten.Image, rect image.Rectangle, s *scene.Scene) {
	if rect.Empty() || !(s.Width > 0) {
		return
	}
	dst := screen.SubImage(rect).(*ebiten.Image)
	v := view{float64(rect.Min.X), float64(rect.Min.Y), float64(rect.Dx()) / s.Width}

	r.verts, r.index = r.verts[:0], r.index[:0]
	r.background(v, s, rect)
	for i := range s.Items {
		it := &s.Items[i]
		switch it.Kind {
		case scene.KindCircles:
			c := colour(it.Fill)
			for _, d := range it.Circles {
				r.disc(v.x(d.X), v.y(d.Y), float32(d.R*v.scale), c)
			}
		case scene.KindLines:
			c := colour(it.Stroke)
			w := float32(it.Width * v.scale)
			for _, l := range it.Lines {
				r.line(v.x(l.X0), v.y(l.Y0), v.x(l.X1), v.y(l.Y1), w, c)
			}
		case scene.KindPath:
			r.flush(dst)
			r.drawPath(dst, v, it)
		case scene.KindText:
			r.flush(dst)
			face := r.fonts.face(r.fonts.mono, it.Size*v.scale)
			x := float64(v.x(it.At.X))
			switch it.Anchor {
			case scene.AnchorMiddle:
				x -= textWidth(it.Text, face) / 2
			case scene.AnchorEnd:
				x -= textWidth(it.Text, face)
			}
			drawTextBaseline(dst, it.Text, face, x, float64(v.y(it.At.Y)), nrgba(it.Fill))
		}
	}
	r.flush(dst)
}

// rgba is a straight-alpha vertex colour.
type rgba struct{ r, g, b, a float32 }

func colour(p scene.Paint) rgba {
	return rgba{float32(p.Color.R) / 255, float32(p.Color.G) / 255, float32(p.Color.B) / 255,
		float32(math.Min(1, math.Max(0, p.Opacity)))}
}

func (r *Renderer) vertex(x, y float32, c rgba, a float32) {
	r.verts = append(r.verts, ebiten.Vertex{DstX: x, DstY: y, SrcX: 1, SrcY: 1,
		ColorR: c.r, ColorG: c.g, ColorB: c.b, ColorA: a})
}

// flush sends the collected triangles in one draw call.
func (r *Renderer) flush(dst *ebiten.Image) {
	if len(r.index) > 0 {
		dst.DrawTriangles32(r.verts, r.index, whitePixel(), nil)
	}
	r.verts, r.index = r.verts[:0], r.index[:0]
}

// background fills the rectangle with the radial light of the field: a fan
// from the centre to a ring at the gradient's radius, where the blend between
// the vertex colours is the gradient itself, and a band of the outer colour
// beyond it.
func (r *Renderer) background(v view, s *scene.Scene, rect image.Rectangle) {
	const corners = 72
	g := s.Background
	cx, cy := v.x(g.Centre.X), v.y(g.Centre.Y)
	inner := rgba{float32(g.Inner.R) / 255, float32(g.Inner.G) / 255, float32(g.Inner.B) / 255, 1}
	outer := rgba{float32(g.Outer.R) / 255, float32(g.Outer.G) / 255, float32(g.Outer.B) / 255, 1}
	rad := float32(g.Radius * v.scale)
	far := rad + float32(rect.Dx()+rect.Dy())
	ring := r.ring(corners)
	base := uint32(len(r.verts))
	r.vertex(cx, cy, inner, 1)
	for k := range corners {
		r.vertex(cx+rad*ring[2*k], cy+rad*ring[2*k+1], outer, 1)
		r.vertex(cx+far*ring[2*k], cy+far*ring[2*k+1], outer, 1)
	}
	for k := range uint32(corners) {
		n := (k + 1) % corners
		a, b, c, d := base+1+2*k, base+2+2*k, base+1+2*n, base+2+2*n
		r.index = append(r.index, base, a, c, a, b, d, a, d, c)
	}
}

// ring returns the corners of a regular polygon on the unit circle as x, y pairs.
func (r *Renderer) ring(corners int) []float32 {
	if t, ok := r.rings[corners]; ok {
		return t
	}
	t := make([]float32, 2*corners)
	for k := range corners {
		sin, cos := math.Sincos(2 * math.Pi * float64(k) / float64(corners))
		t[2*k], t[2*k+1] = float32(cos), float32(sin)
	}
	r.rings[corners] = t
	return t
}

// discCorners is the number of corners that keeps a disc of a radius in
// pixels round to within about a tenth of a pixel.
func discCorners(radius float32) int {
	switch {
	case radius < 1.5:
		return 8
	case radius < 4:
		return 12
	case radius < 9:
		return 18
	case radius < 20:
		return 28
	}
	return 48
}

// disc adds an anti-aliased disc: a solid core half a pixel inside the edge
// and a fringe that fades out half a pixel beyond it.
func (r *Renderer) disc(cx, cy, radius float32, c rgba) {
	if !(radius > 0) || c.a <= 0 {
		return
	}
	n := discCorners(radius)
	ring := r.ring(n)
	in, out, alpha := radius-0.5, radius+0.5, c.a
	if in < 0 {
		// Smaller than the fringe: a cone whose volume is the disc's coverage.
		in = 0
		alpha *= min(1, 3*radius*radius/(out*out))
	}
	base := uint32(len(r.verts))
	r.vertex(cx, cy, c, alpha)
	for k := range n {
		ux, uy := ring[2*k], ring[2*k+1]
		r.vertex(cx+in*ux, cy+in*uy, c, alpha)
		r.vertex(cx+out*ux, cy+out*uy, c, 0)
	}
	for k := range uint32(n) {
		m := (k + 1) % uint32(n)
		a, b, c2, d := base+1+2*k, base+2+2*k, base+1+2*m, base+2+2*m
		r.index = append(r.index, base, a, c2, a, b, d, a, d, c2)
	}
}

// line adds an anti-aliased segment of a width in pixels with butt ends. A
// line thinner than a pixel keeps the full fringe and loses opacity instead,
// which is what a thinner line looks like once it is sampled.
func (r *Renderer) line(x0, y0, x1, y1, width float32, c rgba) {
	dx, dy := x1-x0, y1-y0
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if !(length > 0) || !(width > 0) || c.a <= 0 {
		return
	}
	nx, ny := -dy/length, dx/length
	core, alpha := (width-1)/2, c.a
	if core < 0 {
		core, alpha = 0, alpha*width
	}
	edge := core + 1
	base := uint32(len(r.verts))
	for _, p := range [2][2]float32{{x0, y0}, {x1, y1}} {
		r.vertex(p[0]+nx*edge, p[1]+ny*edge, c, 0)
		r.vertex(p[0]+nx*core, p[1]+ny*core, c, alpha)
		r.vertex(p[0]-nx*core, p[1]-ny*core, c, alpha)
		r.vertex(p[0]-nx*edge, p[1]-ny*edge, c, 0)
	}
	for k := uint32(0); k < 3; k++ {
		if k == 1 && core == 0 {
			continue // the two middle vertices coincide
		}
		a, b := base+k, base+k+1
		r.index = append(r.index, a, b, b+4, a, b+4, a+4)
	}
}

// subPath is one piece of an item's path, a range of Item.Path from a MoveTo
// to the next, with the pixel rectangle it covers.
type subPath struct {
	from, to       int
	x0, y0, x1, y1 float32
}

func (s *subPath) grow(x, y, pad float32) {
	s.x0, s.y0, s.x1, s.y1 = min(s.x0, x-pad), min(s.y0, y-pad), max(s.x1, x+pad), max(s.y1, y+pad)
}

func (s *subPath) overlaps(o *subPath) bool {
	return s.x0 < o.x1 && o.x0 < s.x1 && s.y0 < o.y1 && o.y0 < s.y1
}

// splitSubPaths cuts a path at its MoveTo segments and measures each piece in
// pixels, control points included, grown by pad.
func splitSubPaths(dst []subPath, path []scene.Seg, v view, pad float32) []subPath {
	dst = dst[:0]
	for i, seg := range path {
		if seg.Kind == scene.MoveTo {
			if n := len(dst); n > 0 {
				dst[n-1].to = i
			}
			dst = append(dst, subPath{from: i, x0: 1e30, y0: 1e30, x1: -1e30, y1: -1e30})
		}
		if len(dst) == 0 || seg.Kind == scene.Close {
			continue
		}
		s := &dst[len(dst)-1]
		switch seg.Kind {
		case scene.QuadTo:
			s.grow(v.x(seg.C1.X), v.y(seg.C1.Y), pad)
		case scene.CubicTo:
			s.grow(v.x(seg.C1.X), v.y(seg.C1.Y), pad)
			s.grow(v.x(seg.C2.X), v.y(seg.C2.Y), pad)
		}
		s.grow(v.x(seg.P.X), v.y(seg.P.Y), pad)
	}
	if n := len(dst); n > 0 {
		dst[n-1].to = len(path)
	}
	return dst
}

// groupSubPaths reorders the pieces so that those whose rectangles overlap,
// directly or through others, are adjacent, and appends the end of each
// group to groups. A hole stays with the outline that contains it, and a gel
// far from the rest forms a group of its own.
//
// Ebitengine fills a path through a stencil buffer as large as the path's
// bounds, so one path made of gels spread over the field costs the whole
// field for each fill and stroke. Filling group by group costs the area of
// the gels.
func groupSubPaths(parts []subPath, groups []int) []int {
	groups = groups[:0]
	for start := 0; start < len(parts); {
		box := parts[start]
		end := start + 1
		for changed := true; changed; {
			changed = false
			for j := end; j < len(parts); j++ {
				if box.overlaps(&parts[j]) {
					parts[end], parts[j] = parts[j], parts[end]
					box.grow(parts[end].x0, parts[end].y0, 0)
					box.grow(parts[end].x1, parts[end].y1, 0)
					end++
					changed = true
				}
			}
		}
		groups = append(groups, end)
		start = end
	}
	return groups
}

// drawPath fills a path item through the vector package, group by group, and
// strokes it with triangles of its own that join the batch of discs and lines.
//
// A fill that is faint and sits under a stroke is drawn without
// anti-aliasing: its jagged edge is hidden by the stroke, and anti-aliasing
// the soft fill of a gel body would cost a dozen stencil passes. The stroke
// is a strip along the flattened curve with a one-pixel fringe, which costs a
// few vertices per pixel of outline instead of the vector package's passes.
func (r *Renderer) drawPath(dst *ebiten.Image, v view, it *scene.Item) {
	pad := float32(it.Width*v.scale) + 2
	r.parts = splitSubPaths(r.parts, it.Path, v, pad)
	stroked := it.Stroke.On() && it.Width > 0
	if it.Fill.On() {
		r.groups = groupSubPaths(r.parts, r.groups)
		smooth := !stroked && it.Fill.Opacity > 0.25
		start := 0
		for _, end := range r.groups {
			p := &r.path
			p.Reset()
			for _, part := range r.parts[start:end] {
				r.addSegments(p, v, it.Path[part.from:part.to])
			}
			start = end
			op := &vector.DrawPathOptions{AntiAlias: smooth}
			op.ColorScale.ScaleWithColor(nrgba(it.Fill))
			vector.FillPath(dst, p, nil, op)
		}
	}
	if stroked {
		c := colour(it.Stroke)
		for _, part := range r.parts {
			r.pts = flatten(r.pts[:0], it.Path[part.from:part.to], v)
			closed := part.to > part.from && it.Path[part.to-1].Kind == scene.Close
			r.strip(r.pts, closed, float32(it.Width*v.scale), c)
		}
	}
}

// flatten turns a sub-path into a polyline of pixel positions, a point about
// every two pixels along a curve.
func flatten(dst [][2]float32, segs []scene.Seg, v view) [][2]float32 {
	var cx, cy float32
	for _, seg := range segs {
		x, y := v.x(seg.P.X), v.y(seg.P.Y)
		switch seg.Kind {
		case scene.MoveTo, scene.LineTo:
			dst = append(dst, [2]float32{x, y})
		case scene.QuadTo:
			c1x, c1y := v.x(seg.C1.X), v.y(seg.C1.Y)
			span := math.Hypot(float64(c1x-cx), float64(c1y-cy)) + math.Hypot(float64(x-c1x), float64(y-c1y))
			n := min(max(int(span/2), 1), 12)
			for k := 1; k <= n; k++ {
				t := float32(k) / float32(n)
				u := 1 - t
				dst = append(dst, [2]float32{u*u*cx + 2*u*t*c1x + t*t*x, u*u*cy + 2*u*t*c1y + t*t*y})
			}
		case scene.CubicTo:
			c1x, c1y, c2x, c2y := v.x(seg.C1.X), v.y(seg.C1.Y), v.x(seg.C2.X), v.y(seg.C2.Y)
			span := math.Hypot(float64(c1x-cx), float64(c1y-cy)) + math.Hypot(float64(c2x-c1x), float64(c2y-c1y)) + math.Hypot(float64(x-c2x), float64(y-c2y))
			n := min(max(int(span/2), 1), 16)
			for k := 1; k <= n; k++ {
				t := float32(k) / float32(n)
				u := 1 - t
				dst = append(dst, [2]float32{
					u*u*u*cx + 3*u*u*t*c1x + 3*u*t*t*c2x + t*t*t*x,
					u*u*u*cy + 3*u*u*t*c1y + 3*u*t*t*c2y + t*t*t*y})
			}
		}
		if seg.Kind != scene.Close {
			cx, cy = x, y
		}
	}
	// A closed path ends where it began: drop the repeated point.
	if n := len(dst); n > 1 && dst[0] == dst[n-1] {
		dst = dst[:n-1]
	}
	return dst
}

// strip adds a polyline as an anti-aliased band of a width in pixels with
// mitred joins, in the way line adds one segment.
func (r *Renderer) strip(p [][2]float32, closed bool, width float32, c rgba) {
	n := len(p)
	if n < 2 || !(width > 0) || c.a <= 0 {
		return
	}
	core, alpha := (width-1)/2, c.a
	if core < 0 {
		core, alpha = 0, alpha*width
	}
	edge := core + 1
	base := uint32(len(r.verts))
	dir := func(a, b [2]float32) (float32, float32) {
		dx, dy := b[0]-a[0], b[1]-a[1]
		l := float32(math.Hypot(float64(dx), float64(dy)))
		if l == 0 {
			return 0, 0
		}
		return dx / l, dy / l
	}
	for i := range n {
		var prev, next [2]float32
		switch {
		case closed:
			prev, next = p[(i+n-1)%n], p[(i+1)%n]
		default:
			prev, next = p[max(i-1, 0)], p[min(i+1, n-1)]
		}
		d0x, d0y := dir(prev, p[i])
		d1x, d1y := dir(p[i], next)
		if d0x == 0 && d0y == 0 {
			d0x, d0y = d1x, d1y
		}
		if d1x == 0 && d1y == 0 {
			d1x, d1y = d0x, d0y
		}
		// The mitre direction is the mean normal; its length is stretched so
		// that the band keeps its width round the corner, up to a limit.
		mx, my := -(d0y + d1y), d0x+d1x
		ml := float32(math.Hypot(float64(mx), float64(my)))
		if ml < 1e-3 {
			mx, my = -d1y, d1x
		} else {
			mx, my = mx/ml, my/ml
		}
		scale := min(1/max(mx*-d1y+my*d1x, 0.5), 2)
		mx, my = mx*scale, my*scale
		r.vertex(p[i][0]+mx*edge, p[i][1]+my*edge, c, 0)
		r.vertex(p[i][0]+mx*core, p[i][1]+my*core, c, alpha)
		r.vertex(p[i][0]-mx*core, p[i][1]-my*core, c, alpha)
		r.vertex(p[i][0]-mx*edge, p[i][1]-my*edge, c, 0)
	}
	last := n - 1
	if closed {
		last = n
	}
	for i := range last {
		j := (i + 1) % n
		for k := uint32(0); k < 3; k++ {
			if k == 1 && core == 0 {
				continue
			}
			a, b := base+uint32(4*i)+k, base+uint32(4*j)+k
			r.index = append(r.index, a, a+1, b, a+1, b+1, b)
		}
	}
}
func (r *Renderer) addSegments(p *vector.Path, v view, segs []scene.Seg) {
	for _, seg := range segs {
		switch seg.Kind {
		case scene.MoveTo:
			p.MoveTo(v.x(seg.P.X), v.y(seg.P.Y))
		case scene.LineTo:
			p.LineTo(v.x(seg.P.X), v.y(seg.P.Y))
		case scene.QuadTo:
			p.QuadTo(v.x(seg.C1.X), v.y(seg.C1.Y), v.x(seg.P.X), v.y(seg.P.Y))
		case scene.CubicTo:
			p.CubicTo(v.x(seg.C1.X), v.y(seg.C1.Y), v.x(seg.C2.X), v.y(seg.C2.Y), v.x(seg.P.X), v.y(seg.P.Y))
		case scene.Close:
			p.Close()
		}
	}
}
