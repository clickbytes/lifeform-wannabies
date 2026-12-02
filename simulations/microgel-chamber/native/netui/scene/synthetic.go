package scene

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// SyntheticState is a made-up state of the model for developing and checking
// the picture without the engine. It is not a result of the model: the
// clusters are grown by a drawing rule so that the picture meets every case
// it must handle.
type SyntheticState struct {
	Snapshot network.Snapshot
	Gels     []lineage.Gel
	// Ancestry gives, for each gel ID, the made-up chain of IDs from its
	// earliest ancestor to itself.
	Ancestry map[int][]int
}

// SyntheticTime is the time stamp of the synthetic state in seconds.
const SyntheticTime = 240.0

// shapes of a synthetic cluster.
const (
	shapeRound = iota
	shapeRing
	shapeNeck // two lobes joined by a thin bridge
)

type clusterSpec struct {
	x, y       float64 // centre in µm
	n          int
	shape      int
	family     int
	generation int
	ancestry   []int   // chain of IDs ending in the gel's own
	core       [2]int  // founder blobs of origin A and B, placed first
	tight      float64 // probability that a blob is tight
	stretch    float64 // extra tension of the bonds in pN
}

// syntheticSpecs lists the gels of the default synthetic state: a compact
// founder-rich gel of each family, a gel with a neck whose founder blobs sit
// in one lobe, a ring with a hole, a gel across the periodic boundary, a pair
// of touching gels of one family and a pair of different families, two young
// nuclei, a mixed gel and a gel against a wall.
var syntheticSpecs = []clusterSpec{
	{x: 13, y: 12.5, n: 150, family: lineage.FamilyA, ancestry: []int{1}, core: [2]int{46, 0}, tight: 0.8},
	{x: 56, y: 10.5, n: 140, family: lineage.FamilyB, ancestry: []int{2}, core: [2]int{0, 42}, tight: 0.2},
	{x: 31.5, y: 13, n: 170, shape: shapeNeck, family: lineage.FamilyA, generation: 2, ancestry: []int{1, 3, 7}, core: [2]int{14, 0}, tight: 0.72, stretch: 0.3},
	{x: 79.4, y: 26.5, n: 120, family: lineage.FamilyA, generation: 1, ancestry: []int{1, 4}, core: [2]int{20, 0}, tight: 0.75},
	{x: 23, y: 33.5, n: 150, shape: shapeRing, family: lineage.FamilyB, generation: 1, ancestry: []int{2, 5}, core: [2]int{0, 10}, tight: 0.25},
	{x: 48.5, y: 31.5, n: 90, family: lineage.FamilyB, generation: 2, ancestry: []int{2, 5, 8}, core: [2]int{0, 4}, tight: 0.3},
	{x: 54.6, y: 34.4, n: 80, family: lineage.FamilyA, generation: 2, ancestry: []int{1, 3, 9}, core: [2]int{5, 0}, tight: 0.7},
	{x: 65, y: 40.5, n: 70, family: lineage.FamilyA, generation: 3, ancestry: []int{1, 3, 7, 12}, tight: 0.78},
	{x: 70.1, y: 41.6, n: 60, family: lineage.FamilyA, generation: 3, ancestry: []int{1, 3, 7, 13}, core: [2]int{2, 0}, tight: 0.74},
	{x: 36.5, y: 42, n: 45, family: lineage.FamilyNew, ancestry: []int{10}, tight: 0.5},
	{x: 9, y: 41.5, n: 28, family: lineage.FamilyNew, ancestry: []int{11}, tight: 0.45},
	{x: 68, y: 22.5, n: 110, family: lineage.FamilyMixed, generation: 1, ancestry: []int{2, 6}, core: [2]int{9, 11}, tight: 0.5},
	{x: 44.5, y: 48.2, n: 42, family: lineage.FamilyB, generation: 3, ancestry: []int{2, 5, 8, 14}, tight: 0.22},
}

type synth struct {
	rng     *rand.Rand
	w, h    float64
	rt, rl  float64
	blobs   []network.Blob
	bonds   []network.Bond
	cluster []int32 // per blob: cluster number, or -1
	cells   map[[2]int][]int32
}

const synthCell = 0.7

func (s *synth) cell(x, y float64) [2]int {
	n := int(math.Ceil(s.w / synthCell))
	i := int(math.Floor(wrap(x, s.w) / synthCell))
	return [2]int{((i % n) + n) % n, int(math.Floor(y / synthCell))}
}

func wrap(x, w float64) float64 {
	x = math.Mod(x, w)
	if x < 0 {
		x += w
	}
	return x
}

func (s *synth) radius(tight bool) float64 {
	if tight {
		return s.rt
	}
	return s.rl
}

// near calls f for each blob within reach of a point, with its distance.
func (s *synth) near(x, y, reach float64, f func(i int32, d float64)) {
	c := s.cell(x, y)
	span := int(math.Ceil(reach/synthCell)) + 1
	n := int(math.Ceil(s.w / synthCell))
	for dj := -span; dj <= span; dj++ {
		for di := -span; di <= span; di++ {
			for _, i := range s.cells[[2]int{((c[0]+di)%n + n) % n, c[1] + dj}] {
				b := &s.blobs[i]
				if d := math.Hypot(WrapDelta(b.X-x, s.w), b.Y-y); d <= reach {
					f(i, d)
				}
			}
		}
	}
}

// free reports whether a blob of radius r fits at a point.
func (s *synth) free(x, y, r float64) bool {
	if y < r || y > s.h-r {
		return false
	}
	ok := true
	s.near(x, y, r+s.rl, func(i int32, d float64) {
		if d < 0.97*(r+s.radius(s.blobs[i].Tight)) {
			ok = false
		}
	})
	return ok
}

func (s *synth) add(x, y float64, tight bool, origin int8, joined float64, cluster int32) int32 {
	i := int32(len(s.blobs))
	x = wrap(x, s.w)
	s.blobs = append(s.blobs, network.Blob{X: x, Y: y, Tight: tight, Origin: origin, Joined: joined})
	s.cluster = append(s.cluster, cluster)
	c := s.cell(x, y)
	s.cells[c] = append(s.cells[c], i)
	return i
}

func (s *synth) bond(a, b int32, tension float64) {
	if a > b {
		a, b = b, a
	}
	s.bonds = append(s.bonds, network.Bond{A: a, B: b, Tension: tension})
	s.blobs[a].Bonds++
	s.blobs[b].Bonds++
}

// accept is the chance that a cluster of a shape takes a blob at an offset
// from its centre. scale is the radius a round cluster of that size fills.
func accept(shape int, dx, dy, scale float64) float64 {
	d := math.Hypot(dx, dy)
	switch shape {
	case shapeRing:
		// An annulus: the growth runs round it both ways and closes.
		mid, half := 0.8*scale, 0.3*scale
		return math.Exp(-math.Pow((d-mid)/half, 6))
	case shapeNeck:
		// Two lobes, 2.3 radii apart, with a bridge three blobs thick.
		lobe := 0.74 * scale
		sep := 1.15 * scale
		a := math.Exp(-math.Pow(math.Hypot(dx+sep, dy)/lobe, 6))
		b := math.Exp(-math.Pow(math.Hypot(dx-sep, dy)/lobe, 6))
		bridge := 0.0
		if math.Abs(dx) < sep {
			bridge = math.Exp(-math.Pow(dy/(0.11*scale), 4))
		}
		return math.Max(math.Max(a, b), bridge)
	}
	return math.Exp(-math.Pow(d/scale, 6))
}

// grow places one cluster by accretion: each new blob touches a blob already
// there, so the first blobs end up in the interior. It returns the indices.
func (s *synth) grow(spec clusterSpec, number int32) []int32 {
	const valence, gap = 5, 0.11
	// Radius of a disc that n blobs fill at a random-accretion density.
	mean := spec.tight*s.rt + (1-spec.tight)*s.rl
	scale := mean * math.Sqrt(float64(spec.n)/0.62)
	startX, startY := spec.x, spec.y
	switch spec.shape {
	case shapeRing:
		startX += 0.8 * scale
	case shapeNeck:
		startX -= 1.15 * scale
	}

	members := make([]int32, 0, spec.n)
	place := func(x, y float64, parent int32) {
		k := len(members)
		tight := s.rng.Float64() < spec.tight
		origin, joined := network.OriginBath, 0.0
		switch {
		case k < spec.core[0]:
			origin = network.OriginA
		case k < spec.core[0]+spec.core[1]:
			origin = network.OriginB
		default:
			// Later blobs joined later, with some scatter.
			f := math.Pow(float64(k)/float64(spec.n), 0.75)
			joined = SyntheticTime * math.Min(0.995, math.Max(0.02, f+0.08*s.rng.NormFloat64()))
		}
		i := s.add(x, y, tight, origin, joined, number)
		members = append(members, i)
		r := s.radius(tight)
		tension := func(d, rest float64) float64 {
			return 0.5*(d-rest) + 0.035*s.rng.NormFloat64() + spec.stretch*s.rng.Float64()*s.rng.Float64()
		}
		if parent >= 0 {
			s.bond(parent, i, tension(r+s.radius(s.blobs[parent].Tight), r+s.radius(s.blobs[parent].Tight)))
		}
		s.near(x, y, r+s.rl+gap, func(j int32, d float64) {
			if j == i || j == parent || s.cluster[j] != number {
				return
			}
			rest := r + s.radius(s.blobs[j].Tight)
			if d <= rest+gap && s.blobs[i].Bonds < valence && s.blobs[j].Bonds < valence {
				s.bond(j, i, tension(d, rest))
			}
		})
	}

	// The first blob may have to move a little to find free water.
	for try := 0; try < 400 && len(members) == 0; try++ {
		x := startX + 0.02*float64(try)*s.rng.NormFloat64()
		y := math.Min(math.Max(startY+0.02*float64(try)*s.rng.NormFloat64(), s.rl), s.h-s.rl)
		if s.free(x, y, s.rl) {
			place(x, y, -1)
		}
	}
	if len(members) == 0 {
		return nil
	}
	for tries := 0; len(members) < spec.n && tries < 400*spec.n; tries++ {
		parent := members[s.rng.IntN(len(members))]
		p := s.blobs[parent]
		if p.Bonds >= valence {
			continue
		}
		// The size of the new blob is not known before it is placed, so the
		// spot is tested for the larger radius and used for either.
		angle := 2 * math.Pi * s.rng.Float64()
		reach := s.radius(p.Tight) + s.rl
		// Offsets are measured the short way from the centre: a cluster may
		// lie across the periodic boundary.
		px := spec.x + WrapDelta(p.X-spec.x, s.w)
		x, y := px+reach*math.Cos(angle), p.Y+reach*math.Sin(angle)
		if s.rng.Float64() > accept(spec.shape, x-spec.x, y-spec.y, scale) || !s.free(x, y, s.rl) {
			continue
		}
		place(x, y, parent)
	}
	return members
}

// Synthetic returns the synthetic state with about the given number of
// blobs. The same arguments give the same state. With 3000 blobs it holds the
// thirteen gels of the specification, some forty small clusters below the
// size of a gel and an unbound bath. Larger counts add round gels.
func Synthetic(blobs int, seed uint64) SyntheticState {
	p := network.DefaultParams()
	s := &synth{
		rng: rand.New(rand.NewPCG(seed, 0x6e6574756973796e)),
		w:   p.Width, h: p.Height, rt: p.RadiusTight, rl: p.RadiusLoose,
		cells: map[[2]int][]int32{},
	}
	blobs = max(blobs, 60)
	scale := math.Min(1, float64(blobs)/3000)
	state := SyntheticState{Ancestry: map[int][]int{}}

	specs := slices.Clone(syntheticSpecs)
	nextID := 15
	// More blobs than the default: add round gels of mixed sizes until gels
	// hold the same share of the matter as in the default state.
	for extra := blobs*42/100 - 1255; extra > 40; {
		n := 40 + s.rng.IntN(120)
		family := s.rng.IntN(3)
		spec := clusterSpec{x: s.w * s.rng.Float64(), y: 4 + (s.h-8)*s.rng.Float64(), n: n,
			family: family, ancestry: []int{nextID}, tight: []float64{0.8, 0.2, 0.5}[family]}
		if family < 2 {
			spec.ancestry = []int{family + 1, nextID}
			spec.generation = 1
			spec.core[family] = s.rng.IntN(12)
		}
		nextID++
		specs = append(specs, spec)
		extra -= n
	}

	for number, spec := range specs {
		spec.n = max(int(math.Round(float64(spec.n)*scale)), 3)
		spec.core[0] = int(math.Round(float64(spec.core[0]) * scale))
		spec.core[1] = int(math.Round(float64(spec.core[1]) * scale))
		members := s.grow(spec, int32(number))
		if len(members) < DefaultMinBlobs {
			continue
		}
		id := spec.ancestry[len(spec.ancestry)-1]
		gel := lineage.Gel{ID: id, Family: spec.family, Generation: spec.generation, Blobs: members}
		if n := len(spec.ancestry); n > 1 {
			gel.Parents = []int{spec.ancestry[n-2]}
			gel.Born = SyntheticTime * (0.25 + 0.2*float64(spec.generation))
		}
		state.Ancestry[id] = spec.ancestry
		state.Gels = append(state.Gels, gel)
	}

	// Small clusters below the size of a gel, then single blobs.
	remaining := blobs - len(s.blobs)
	for k := 0; k < int(40*scale) && remaining > 8; k++ {
		before := len(s.blobs)
		s.grow(clusterSpec{x: s.w * s.rng.Float64(), y: 2 + (s.h-4)*s.rng.Float64(), n: 2 + s.rng.IntN(5), tight: 0.45}, int32(len(specs)+k))
		remaining -= len(s.blobs) - before
	}
	for tries := 0; len(s.blobs) < blobs && tries < 60*blobs; tries++ {
		x, y := s.w*s.rng.Float64(), s.h*s.rng.Float64()
		if !s.free(x, y, s.rl*1.6) {
			continue
		}
		origin := network.OriginBath
		// A few released founder blobs drift in the bath.
		if u := s.rng.Float64(); u < 0.012 {
			origin = network.OriginA
		} else if u < 0.024 {
			origin = network.OriginB
		}
		s.add(x, y, false, origin, -1, -1)
	}

	state.Snapshot = network.Snapshot{
		Step: int64(SyntheticTime / p.Dt), Time: SyntheticTime, Width: s.w, Height: s.h,
		Conditions: network.Conditions{Ions: p.Ions, ShearRate: p.ShearRate, Feedback: p.Feedback},
		Blobs:      s.blobs, Bonds: s.bonds,
	}
	slices.SortFunc(state.Snapshot.Bonds, func(a, b network.Bond) int {
		if a.A != b.A {
			return int(a.A - b.A)
		}
		return int(a.B - b.B)
	})
	for g := range state.Gels {
		measureGel(&state.Gels[g], &state.Snapshot)
	}
	slices.SortFunc(state.Gels, func(a, b lineage.Gel) int { return a.ID - b.ID })
	return state
}

// measureGel fills the summary fields of a gel record from its blobs.
func measureGel(g *lineage.Gel, s *network.Snapshot) {
	slices.Sort(g.Blobs)
	turn := 2 * math.Pi / s.Width
	var sumSin, sumCos, sumY float64
	tight := 0
	g.Founder = [2]int{}
	for _, i := range g.Blobs {
		b := &s.Blobs[i]
		sin, cos := math.Sincos(b.X * turn)
		sumSin, sumCos, sumY = sumSin+sin, sumCos+cos, sumY+b.Y
		if b.Tight {
			tight++
		}
		if b.Origin == network.OriginA || b.Origin == network.OriginB {
			g.Founder[b.Origin]++
		}
	}
	n := float64(len(g.Blobs))
	g.Tight = float64(tight) / n
	g.CX, g.CY = wrap(math.Atan2(sumSin, sumCos)/turn, s.Width), sumY/n
	sum := 0.0
	for _, i := range g.Blobs {
		dx, dy := WrapDelta(s.Blobs[i].X-g.CX, s.Width), s.Blobs[i].Y-g.CY
		sum += dx*dx + dy*dy
	}
	g.Rg = math.Sqrt(sum / n)
}

// Jiggle writes into dst a copy of base in which every blob is displaced by a
// small smooth function of the frame number. The window's benchmark uses it
// to make each frame a new picture.
func Jiggle(dst, base *network.Snapshot, frame int) {
	blobs, bonds := dst.Blobs[:0], dst.Bonds[:0]
	*dst = *base
	dst.Blobs, dst.Bonds = append(blobs, base.Blobs...), append(bonds, base.Bonds...)
	t := float64(frame) * 0.11
	for i := range dst.Blobs {
		b := &dst.Blobs[i]
		phase := float64(i%97) * 0.37
		b.X = wrap(b.X+0.06*math.Sin(t+phase), base.Width)
		b.Y = math.Min(math.Max(b.Y+0.06*math.Cos(1.3*t+phase), 0), base.Height)
	}
	dst.Time = base.Time + float64(frame)/60
}
