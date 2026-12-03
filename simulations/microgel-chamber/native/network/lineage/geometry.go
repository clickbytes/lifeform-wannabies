package lineage

import (
	"math"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// graph is the bond graph of one snapshot with the scratch space to walk it.
type graph struct {
	s     *network.Snapshot
	start []int32 // neighbours of blob i are nbr[start[i]:start[i+1]]
	nbr   []int32
	pos   []int32 // position of a blob in the set being unwrapped, -1 outside it
}

// newGraph indexes the bonds of a snapshot. A bond that names a blob outside
// the snapshot, or joins a blob to itself, is ignored.
func newGraph(s *network.Snapshot) graph {
	n := len(s.Blobs)
	g := graph{s: s, start: make([]int32, n+1), pos: make([]int32, n)}
	valid := func(b network.Bond) bool {
		return b.A >= 0 && b.B >= 0 && int(b.A) < n && int(b.B) < n && b.A != b.B
	}
	for _, b := range s.Bonds {
		if valid(b) {
			g.start[b.A+1]++
			g.start[b.B+1]++
		}
	}
	for i := 0; i < n; i++ {
		g.start[i+1] += g.start[i]
		g.pos[i] = -1
	}
	g.nbr = make([]int32, g.start[n])
	fill := append([]int32(nil), g.start[:n]...)
	for _, b := range s.Bonds {
		if valid(b) {
			g.nbr[fill[b.A]] = b.B
			fill[b.A]++
			g.nbr[fill[b.B]] = b.A
			fill[b.B]++
		}
	}
	return g
}

// components returns the connected components with at least minBlobs blobs,
// found by union-find over the bonds. Each lists its blobs in ascending order,
// and the components are ordered by their first blob.
func (g *graph) components(minBlobs int) [][]int32 {
	n := len(g.s.Blobs)
	parent := make([]int32, n)
	size := make([]int32, n)
	for i := range parent {
		parent[i], size[i] = int32(i), 1
	}
	find := func(i int32) int32 {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for i := 0; i < n; i++ {
		for _, j := range g.nbr[g.start[i]:g.start[i+1]] {
			a, b := find(int32(i)), find(j)
			if a == b {
				continue
			}
			if size[a] < size[b] {
				a, b = b, a
			}
			parent[b] = a
			size[a] += size[b]
		}
	}
	index := make([]int32, n) // root to component number plus one
	var comps [][]int32
	for i := 0; i < n; i++ {
		root := find(int32(i))
		if int(size[root]) < minBlobs {
			continue
		}
		if index[root] == 0 {
			comps = append(comps, make([]int32, 0, size[root]))
			index[root] = int32(len(comps))
		}
		comps[index[root]-1] = append(comps[index[root]-1], int32(i))
	}
	return comps
}

// minimumImage folds a displacement along x into [-width/2, width/2].
func minimumImage(dx, width float64) float64 {
	if width > 0 {
		dx -= width * math.Round(dx/width)
	}
	return dx
}

// unwrap writes into x and y the positions of the blobs with the periodic
// boundary removed. It walks the bonds from the first blob, breadth first, and
// places each blob at the minimum-image displacement from the blob it was
// reached from. Only bonds between blobs of the set are followed. A blob the
// walk does not reach is placed at its minimum image from the first blob and
// starts a walk of its own.
//
// A gel that is bonded to itself around the whole period has no consistent
// unwrapping. The walk still gives every blob one position.
func (g *graph) unwrap(blobs []int32, x, y []float64) {
	s := g.s
	for i, b := range blobs {
		g.pos[b] = int32(i)
	}
	done := make([]bool, len(blobs))
	queue := make([]int32, 0, len(blobs))
	for i, b := range blobs {
		if done[i] {
			continue
		}
		done[i] = true
		x[i], y[i] = s.Blobs[b].X, s.Blobs[b].Y
		if i > 0 {
			x[i] = x[0] + minimumImage(s.Blobs[b].X-s.Blobs[blobs[0]].X, s.Width)
		}
		queue = append(queue[:0], int32(i))
		for len(queue) > 0 {
			at := queue[0]
			queue = queue[1:]
			from := blobs[at]
			for _, to := range g.nbr[g.start[from]:g.start[from+1]] {
				k := g.pos[to]
				if k < 0 || done[k] {
					continue
				}
				done[k] = true
				x[k] = x[at] + minimumImage(s.Blobs[to].X-s.Blobs[from].X, s.Width)
				y[k] = s.Blobs[to].Y
				queue = append(queue, k)
			}
		}
	}
	for _, b := range blobs {
		g.pos[b] = -1
	}
}

// describe measures a gel: packing, founder blobs, centroid and radius of gyration.
func (g *graph) describe(blobs []int32) Gel {
	rec := Gel{Blobs: blobs, Parents: []int{}}
	tight := 0
	for _, b := range blobs {
		blob := g.s.Blobs[b]
		if blob.Tight {
			tight++
		}
		switch blob.Origin {
		case network.OriginA:
			rec.Founder[0]++
		case network.OriginB:
			rec.Founder[1]++
		}
	}
	if len(blobs) > 0 {
		rec.Tight = float64(tight) / float64(len(blobs))
	}
	x, y := make([]float64, len(blobs)), make([]float64, len(blobs))
	g.unwrap(blobs, x, y)
	rec.CX, rec.CY, rec.Rg = centre(x, y, g.s.Width)
	return rec
}

// centre returns the centroid, with x folded into [0, width), and the radius
// of gyration of unwrapped positions.
func centre(x, y []float64, width float64) (cx, cy, rg float64) {
	if len(x) == 0 {
		return 0, 0, 0
	}
	n := float64(len(x))
	for i := range x {
		cx += x[i]
		cy += y[i]
	}
	cx /= n
	cy /= n
	for i := range x {
		rg += (x[i]-cx)*(x[i]-cx) + (y[i]-cy)*(y[i]-cy)
	}
	rg = math.Sqrt(rg / n)
	if width > 0 {
		cx = math.Mod(cx, width)
		if cx < 0 {
			cx += width
		}
		if cx >= width {
			cx = 0
		}
	}
	return cx, cy, rg
}

// Unwrap returns the positions of the given blobs with the periodic x boundary
// removed, in the order of the blobs. The first blob keeps its recorded
// position and the others are placed by walking the bonds among the given
// blobs and adding minimum-image displacements, so x may lie outside
// [0, Width). It is the unwrapping used for Gel.CX, Gel.CY and Gel.Rg.
func Unwrap(s network.Snapshot, blobs []int32) (x, y []float64) {
	g := newGraph(&s)
	x, y = make([]float64, len(blobs)), make([]float64, len(blobs))
	g.unwrap(blobs, x, y)
	return x, y
}

// Geometry returns the centroid and radius of gyration of the given blobs,
// unwrapped as by Unwrap. The centroid's x is folded into [0, Width).
func Geometry(s network.Snapshot, blobs []int32) (cx, cy, rg float64) {
	x, y := Unwrap(s, blobs)
	return centre(x, y, s.Width)
}
