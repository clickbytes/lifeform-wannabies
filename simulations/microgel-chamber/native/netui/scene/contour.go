package scene

import "math"

// Grid is a density field sampled on a square lattice. Its nodes sit at whole
// multiples of the cell size in field coordinates, whatever the field holds,
// so a blob that moves a little changes the node values a little and the
// outline follows it without jumping. The outermost ring of nodes is never
// written, which closes every contour inside the grid.
type Grid struct {
	Cell   float64 // node spacing in micrometres
	X0, Y0 float64 // position of node (0, 0)
	NX, NY int
	V      []float32

	// Bounds of the nodes written since the last Reset, inclusive.
	i0, i1, j0, j1 int
}

// Reset sizes the grid to cover the rectangle from (0, 0) to (width, height)
// with a margin on every side, and clears it.
func (g *Grid) Reset(width, height, cell, margin float64) {
	pad := int(math.Ceil(margin/cell)) + 1
	nx := int(math.Ceil(width/cell)) + 2*pad + 1
	ny := int(math.Ceil(height/cell)) + 2*pad + 1
	switch {
	case cap(g.V) < nx*ny:
		g.V = make([]float32, nx*ny)
	case nx == g.NX && ny == g.NY:
		// Only the nodes written since the last Reset hold anything.
		for j := g.j0; j <= g.j1; j++ {
			clear(g.V[j*nx+g.i0 : j*nx+g.i1+1])
		}
	default:
		g.V = g.V[:cap(g.V)]
		clear(g.V)
		g.V = g.V[:nx*ny]
	}
	g.Cell = cell
	g.X0, g.Y0 = -float64(pad)*cell, -float64(pad)*cell
	g.NX, g.NY = nx, ny
	g.i0, g.j0, g.i1, g.j1 = nx, ny, -1, -1
}

// Empty reports whether nothing was added since the last Reset.
func (g *Grid) Empty() bool { return g.i1 < g.i0 }

// Splat adds one blob to the field: the smooth bump (1 − d²/reach²)³ of the
// distance d from (x, y), which is 1 at the centre and reaches 0 with zero
// slope at the given reach.
func (g *Grid) Splat(x, y, reach float64) {
	fi, fj := (x-g.X0)/g.Cell, (y-g.Y0)/g.Cell
	span := reach / g.Cell
	i0, i1 := max(int(math.Ceil(fi-span)), 1), min(int(math.Floor(fi+span)), g.NX-2)
	j0, j1 := max(int(math.Ceil(fj-span)), 1), min(int(math.Floor(fj+span)), g.NY-2)
	if i0 > i1 || j0 > j1 {
		return
	}
	g.i0, g.i1 = min(g.i0, i0), max(g.i1, i1)
	g.j0, g.j1 = min(g.j0, j0), max(g.j1, j1)
	inv := 1 / (span * span)
	for j := j0; j <= j1; j++ {
		dy := float64(j) - fj
		row := g.V[j*g.NX : (j+1)*g.NX]
		for i := i0; i <= i1; i++ {
			dx := float64(i) - fi
			if u := 1 - (dx*dx+dy*dy)*inv; u > 0 {
				row[i] += float32(u * u * u)
			}
		}
	}
}

// Loop is one closed contour: a range of Contours.Points. Area is signed. It
// is positive for an outer boundary and negative for a hole.
type Loop struct {
	Start, End int
	Area       float64
}

// Contours traces the level lines of a Grid by marching squares. It keeps its
// buffers, so tracing every frame does not allocate once they have grown.
type Contours struct {
	Points []Point
	Loops  []Loop

	next   []int32 // per cell edge: the edge the contour goes to, or -1
	starts []int32
}

// Edges of a cell: the contour enters and leaves through their crossing points.
const (
	edgeBottom = iota
	edgeRight
	edgeTop
	edgeLeft
)

// squares lists, for each of the 16 corner patterns, the directed pieces of
// contour in a cell as pairs of edges (from, to). Corner bits: 1 = (i, j),
// 2 = (i+1, j), 4 = (i+1, j+1), 8 = (i, j+1). The inside is on the same hand
// in every piece, which gives outer boundaries one sense and holes the other.
// Patterns 5 and 10 are saddles and are settled by the mean of the corners.
var squares = [16][]uint8{
	1:  {edgeBottom, edgeLeft},
	2:  {edgeRight, edgeBottom},
	3:  {edgeRight, edgeLeft},
	4:  {edgeTop, edgeRight},
	6:  {edgeTop, edgeBottom},
	7:  {edgeTop, edgeLeft},
	8:  {edgeLeft, edgeTop},
	9:  {edgeBottom, edgeTop},
	11: {edgeRight, edgeTop},
	12: {edgeLeft, edgeRight},
	13: {edgeBottom, edgeRight},
	14: {edgeLeft, edgeBottom},
}

var (
	saddle5Joined  = []uint8{edgeBottom, edgeRight, edgeTop, edgeLeft}
	saddle5Split   = []uint8{edgeBottom, edgeLeft, edgeTop, edgeRight}
	saddle10Joined = []uint8{edgeLeft, edgeBottom, edgeRight, edgeTop}
	saddle10Split  = []uint8{edgeRight, edgeBottom, edgeLeft, edgeTop}
)

// Trace finds the closed contours of the field at a level and appends them to
// Points and Loops. Call Reset first to start a new set. Outer boundaries
// smaller than minArea and holes smaller than minHole (both in µm²) are left
// out: a hole that small would open and close as single blobs move.
func (c *Contours) Trace(g *Grid, level float32, minArea, minHole float64) {
	if g.Empty() {
		return
	}
	nx := g.NX
	if need := 2 * nx * g.NY; len(c.next) != need {
		if cap(c.next) < need {
			c.next = make([]int32, need)
		}
		c.next = c.next[:need]
		for i := range c.next {
			c.next[i] = -1
		}
	}
	// Edge numbers: 2·node for the edge from a node to its neighbour in x,
	// 2·node+1 for the edge to its neighbour in y.
	edge := func(i, j int, e uint8) int32 {
		switch e {
		case edgeBottom:
			return int32(2 * (j*nx + i))
		case edgeRight:
			return int32(2*(j*nx+i+1) + 1)
		case edgeTop:
			return int32(2 * ((j+1)*nx + i))
		}
		return int32(2*(j*nx+i) + 1)
	}

	c.starts = c.starts[:0]
	i0, i1 := max(g.i0-1, 0), min(g.i1, nx-2)
	j0, j1 := max(g.j0-1, 0), min(g.j1, g.NY-2)
	for j := j0; j <= j1; j++ {
		row, above := g.V[j*nx:(j+1)*nx], g.V[(j+1)*nx:(j+2)*nx]
		for i := i0; i <= i1; i++ {
			v00, v10, v11, v01 := row[i], row[i+1], above[i+1], above[i]
			pattern := 0
			if v00 >= level {
				pattern |= 1
			}
			if v10 >= level {
				pattern |= 2
			}
			if v11 >= level {
				pattern |= 4
			}
			if v01 >= level {
				pattern |= 8
			}
			if pattern == 0 || pattern == 15 {
				continue
			}
			pieces := squares[pattern]
			switch pattern {
			case 5:
				pieces = saddle5Split
				if (v00+v10+v11+v01)/4 >= level {
					pieces = saddle5Joined
				}
			case 10:
				pieces = saddle10Split
				if (v00+v10+v11+v01)/4 >= level {
					pieces = saddle10Joined
				}
			}
			for k := 0; k+1 < len(pieces); k += 2 {
				from := edge(i, j, pieces[k])
				c.next[from] = edge(i, j, pieces[k+1])
				c.starts = append(c.starts, from)
			}
		}
	}

	for _, start := range c.starts {
		if c.next[start] < 0 {
			continue
		}
		first := len(c.Points)
		e := start
		for {
			to := c.next[e]
			if to < 0 {
				break
			}
			c.next[e] = -1
			c.Points = append(c.Points, g.crossing(e, level))
			e = to
		}
		area := signedArea(c.Points[first:])
		closed := e == start && len(c.Points)-first >= 3
		if !closed || (area >= 0 && area < minArea) || (area < 0 && -area < minHole) {
			c.Points = c.Points[:first]
			continue
		}
		c.Loops = append(c.Loops, Loop{first, len(c.Points), area})
	}
}

// Reset forgets the contours traced so far.
func (c *Contours) Reset() { c.Points, c.Loops = c.Points[:0], c.Loops[:0] }

// crossing is the point where the level line cuts an edge, by linear
// interpolation between the two nodes of the edge.
func (g *Grid) crossing(e int32, level float32) Point {
	node := int(e >> 1)
	i, j := node%g.NX, node/g.NX
	a := g.V[node]
	var b float32
	if e&1 == 0 {
		b = g.V[node+1]
	} else {
		b = g.V[node+g.NX]
	}
	t := 0.5
	if d := b - a; d != 0 {
		t = math.Min(1, math.Max(0, float64((level-a)/d)))
	}
	x, y := g.X0+float64(i)*g.Cell, g.Y0+float64(j)*g.Cell
	if e&1 == 0 {
		return Point{x + t*g.Cell, y}
	}
	return Point{x, y + t*g.Cell}
}

// signedArea is the shoelace area of a closed polygon. It is positive for the
// sense in which Trace runs round an outer boundary.
func signedArea(p []Point) float64 {
	sum := 0.0
	for i, a := range p {
		b := p[(i+1)%len(p)]
		sum += a.X*b.Y - b.X*a.Y
	}
	return sum / 2
}

// AppendSmooth appends a closed loop to a path as a smooth curve: the uniform
// quadratic B-spline whose control polygon is the loop. The curve touches the
// middle of every side of the polygon and has a continuous tangent. It stays
// inside the polygon's hull, so points that lie close together, as marching
// squares produces near a grid node, cannot make it overshoot or loop.
func AppendSmooth(path []Seg, loop []Point) []Seg {
	n := len(loop)
	if n < 3 {
		return path
	}
	mid := func(a, b Point) Point { return Point{(a.X + b.X) / 2, (a.Y + b.Y) / 2} }
	path = append(path, Seg{Kind: MoveTo, P: mid(loop[n-1], loop[0])})
	for i, p := range loop {
		path = append(path, Seg{Kind: QuadTo, C1: p, P: mid(p, loop[(i+1)%n])})
	}
	return append(path, Seg{Kind: Close})
}
