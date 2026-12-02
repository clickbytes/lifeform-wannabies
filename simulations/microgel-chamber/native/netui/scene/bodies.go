package scene

import (
	"math"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// Body is a gel as the picture shows it: a connected component of the bond
// graph of the snapshot on display with at least the minimum number of blobs.
// The lineage tracker observes less often than the window draws, so a body
// takes its identity from the tracked gel that most of its blobs belonged to.
type Body struct {
	// Gel is the ID of the tracked gel. Tracked is false for a body none of
	// whose blobs were in a gel at the last observation.
	Gel     int
	Tracked bool
	Family  int // a lineage family, or FamilyUntracked
	Size    int // blobs

	// CX, CY is the centroid, with CX in [0, Width). The extent is measured
	// with the body unwrapped across the periodic boundary, so MinX can be
	// negative and MaxX larger than the width.
	CX, CY     float64
	MinX, MaxX float64
	MinY, MaxY float64
}

// bodies labels the connected components of the bond graph. It keeps its
// buffers between calls.
type bodies struct {
	parent []int32
	size   []int32
	label  []int32 // per blob: index into list, or -1
	degree []int8  // per blob: bonds in the snapshot's bond list
	list   []Body

	votes     []int32 // per body: blobs shared with the gel being counted
	best      []int32 // per body: index of the gel with most shared blobs, or -1
	bestVotes []int32
	touched   []int32
	sumCos    []float64
	sumSin    []float64
	sumY      []float64
}

func (b *bodies) find(i int32) int32 {
	for b.parent[i] != i {
		b.parent[i] = b.parent[b.parent[i]]
		i = b.parent[i]
	}
	return i
}

// build finds the bodies of a snapshot and matches them with the tracked gels.
func (b *bodies) build(s *network.Snapshot, gels []lineage.Gel, minBlobs int, width float64) {
	n := len(s.Blobs)
	b.parent = grow(b.parent, n)
	b.size = grow(b.size, n)
	b.label = grow(b.label, n)
	b.degree = grow(b.degree, n)
	for i := range b.parent {
		b.parent[i], b.size[i], b.label[i], b.degree[i] = int32(i), 1, -1, 0
	}
	for _, bond := range s.Bonds {
		if bond.A < 0 || bond.B < 0 || int(bond.A) >= n || int(bond.B) >= n || bond.A == bond.B {
			continue
		}
		b.degree[bond.A]++
		b.degree[bond.B]++
		ra, rb := b.find(bond.A), b.find(bond.B)
		if ra == rb {
			continue
		}
		if b.size[ra] < b.size[rb] {
			ra, rb = rb, ra
		}
		b.parent[rb] = ra
		b.size[ra] += b.size[rb]
	}

	// Bodies are numbered by their lowest blob index, which does not depend
	// on the order of the bonds.
	b.list = b.list[:0]
	for i := range n {
		root := b.find(int32(i))
		if int(b.size[root]) < max(minBlobs, 1) || b.degree[i] == 0 {
			continue
		}
		if b.label[root] < 0 {
			b.label[root] = int32(len(b.list))
			b.list = append(b.list, Body{Family: FamilyUntracked, Size: int(b.size[root])})
		}
		b.label[i] = b.label[root]
	}

	b.identify(gels, n)
	b.measure(s, width)
}

// identify gives each body the tracked gel that holds most of its blobs. On
// a tie the gel that comes first in the list, which the tracker orders by ID,
// wins.
func (b *bodies) identify(gels []lineage.Gel, n int) {
	if len(gels) == 0 || len(b.list) == 0 {
		return
	}
	m := len(b.list)
	b.votes, b.best, b.bestVotes = grow(b.votes, m), grow(b.best, m), grow(b.bestVotes, m)
	for i := range m {
		b.votes[i], b.best[i], b.bestVotes[i] = 0, -1, 0
	}
	for g := range gels {
		b.touched = b.touched[:0]
		for _, blob := range gels[g].Blobs {
			if blob < 0 || int(blob) >= n || b.label[blob] < 0 {
				continue
			}
			body := b.label[blob]
			if b.votes[body] == 0 {
				b.touched = append(b.touched, body)
			}
			b.votes[body]++
		}
		for _, body := range b.touched {
			if b.votes[body] > b.bestVotes[body] {
				b.best[body], b.bestVotes[body] = int32(g), b.votes[body]
			}
			b.votes[body] = 0
		}
	}
	for i := range b.list {
		if b.best[i] < 0 {
			continue
		}
		g := &gels[b.best[i]]
		b.list[i].Gel, b.list[i].Tracked, b.list[i].Family = g.ID, true, g.Family
	}
}

// measure finds the centroid and the extent of each body, unwrapped across
// the periodic boundary by the circular mean of x.
func (b *bodies) measure(s *network.Snapshot, width float64) {
	m := len(b.list)
	b.sumCos, b.sumSin, b.sumY = grow(b.sumCos, m), grow(b.sumSin, m), grow(b.sumY, m)
	clear(b.sumCos)
	clear(b.sumSin)
	clear(b.sumY)
	turn := 2 * math.Pi / width
	for i, blob := range s.Blobs {
		if l := b.label[i]; l >= 0 {
			sin, cos := math.Sincos(blob.X * turn)
			b.sumCos[l] += cos
			b.sumSin[l] += sin
			b.sumY[l] += blob.Y
		}
	}
	for l := range b.list {
		body := &b.list[l]
		cx := math.Atan2(b.sumSin[l], b.sumCos[l]) / turn
		if cx < 0 {
			cx += width
		}
		body.CX, body.CY = cx, b.sumY[l]/float64(body.Size)
		body.MinX, body.MaxX = math.Inf(1), math.Inf(-1)
		body.MinY, body.MaxY = math.Inf(1), math.Inf(-1)
	}
	for i, blob := range s.Blobs {
		l := b.label[i]
		if l < 0 {
			continue
		}
		body := &b.list[l]
		x := body.CX + WrapDelta(blob.X-body.CX, width)
		body.MinX, body.MaxX = math.Min(body.MinX, x), math.Max(body.MaxX, x)
		body.MinY, body.MaxY = math.Min(body.MinY, blob.Y), math.Max(body.MaxY, blob.Y)
	}
}

// WrapDelta returns a difference in x by the shortest way round a periodic
// field: a value in [-width/2, width/2).
func WrapDelta(dx, width float64) float64 {
	if width <= 0 {
		return dx
	}
	dx = math.Mod(dx, width)
	switch {
	case dx >= width/2:
		dx -= width
	case dx < -width/2:
		dx += width
	}
	return dx
}

// grow returns a slice of length n, reusing the storage when it is large enough.
func grow[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	return s[:n]
}
