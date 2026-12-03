package network

import (
	"errors"
	"math"
	"math/rand/v2"
)

// Axial directions of the hexagonal lattice, 60 degrees apart.
var hexDirs = [6][2]int{{1, 0}, {0, 1}, {-1, 1}, {-1, 0}, {0, -1}, {1, -1}}

func hexAdjacent(a, b [2]int) bool {
	d := [2]int{b[0] - a[0], b[1] - a[1]}
	for _, h := range hexDirs {
		if d == h {
			return true
		}
	}
	return false
}

// hexSpiral returns n lattice sites, ring by ring around the origin, ordered
// so that consecutive sites are lattice neighbours. Bonding consecutive sites
// therefore gives one connected chain whatever the valence.
func hexSpiral(n int) [][2]int {
	sites := make([][2]int, 0, n+6*founderRings(n))
	sites = append(sites, [2]int{0, 0})
	for k := 1; len(sites) < n; k++ {
		ring := make([][2]int, 0, 6*k)
		h := [2]int{hexDirs[4][0] * k, hexDirs[4][1] * k}
		for side := 0; side < 6; side++ {
			for s := 0; s < k; s++ {
				ring = append(ring, h)
				h = [2]int{h[0] + hexDirs[side][0], h[1] + hexDirs[side][1]}
			}
		}
		last := sites[len(sites)-1]
		first := 0
		for i, site := range ring {
			if hexAdjacent(last, site) {
				first = i
				break
			}
		}
		for i := range ring {
			sites = append(sites, ring[(first+i)%len(ring)])
		}
	}
	return sites[:n]
}

// place sets the initial state: founder A in blobs [0, FounderBlobs), founder
// B in [FounderBlobs, 2 FounderBlobs), then the unbound bath blobs.
//
// Draws from the placement stream, in order: the packing states of founder A,
// those of founder B, then x and y of each bath blob (repeated for a blob
// that would overlap a founder blob).
func (w *World) place() error {
	p := w.p
	rng := rand.New(rand.NewPCG(p.Seed, streamPlace))
	nf := p.FounderBlobs
	// A sits a quarter of the height above the lower wall and B a quarter
	// below the upper wall, so the shear flow carries them in opposite
	// directions on separate streamlines. Both at mid height, where the flow
	// is at rest, touched and fused within a minute in every tuning seed
	// (iterations/plan-gel-network.md, clarification 5).
	centres := [2][2]float64{{0.25 * p.Width, 0.25 * p.Height}, {0.75 * p.Width, 0.75 * p.Height}}
	share := [2]float64{0.8, 0.2}
	for f := 0; f < 2; f++ {
		first := f * nf
		tight := make([]bool, nf)
		if p.Founders == 0 {
			count := int(math.Round(share[f] * float64(nf)))
			for k := 0; k < count; k++ {
				tight[k] = true
			}
			rng.Shuffle(nf, func(a, b int) { tight[a], tight[b] = tight[b], tight[a] })
		} else {
			prob := BathPreference(p.Ions)
			for k := range tight {
				tight[k] = rng.Float64() < prob
			}
		}
		for k := 0; k < nf; k++ {
			i := int32(first + k)
			w.origin[i] = int8(f)
			w.joined[i] = 0
			w.setTight(i, tight[k])
		}
		w.buildFounder(first, nf, centres[f])
	}

	// Bath blobs: uniform over the field, clear of every founder blob.
	founders := 2 * nf
	const maxTries = 1 << 20
	tries := 0
	for i := founders; i < w.n; i++ {
		for {
			x := rng.Float64() * p.Width
			y := rng.Float64() * p.Height
			if !w.overlapsFounder(x, y, founders) {
				w.x[i], w.y[i] = x, y
				break
			}
			if tries++; tries > maxTries+w.n {
				return errors.New("network: no room to place the bath blobs clear of the founder gels")
			}
		}
	}
	return nil
}

func (w *World) overlapsFounder(x, y float64, founders int) bool {
	for k := 0; k < founders; k++ {
		dx := w.wrapDx(w.x[k] - x)
		dy := w.y[k] - y
		rs := w.radL + w.rad[k]
		if dx*dx+dy*dy < rs*rs {
			return true
		}
	}
	return false
}

// buildFounder lays n blobs, starting at index first, on a hexagonal spiral of
// spacing twice the larger radius, bonds the chain of consecutive sites and
// then every other pair of lattice neighbours that the valence allows (lower
// index first), and relaxes the cluster: springs and repulsion only, without
// noise, shear or bond kinetics, until no blob would move by more than
// 1e-7 µm in a relaxation step. Mixed sizes leave some residual tension.
func (w *World) buildFounder(first, n int, centre [2]float64) {
	a := 2 * math.Max(w.radL, w.radT)
	sites := hexSpiral(n)
	x := make([]float64, n)
	y := make([]float64, n)
	for k, s := range sites {
		x[k] = a * (float64(s[0]) + 0.5*float64(s[1]))
		y[k] = a * (math.Sqrt(3) / 2) * float64(s[1])
	}
	for k := 0; k+1 < n; k++ {
		w.link(int32(first+k), int32(first+k+1))
	}
	val := int8(w.val)
	for i := 0; i < n; i++ {
		for j := i + 2; j < n; j++ {
			gi, gj := int32(first+i), int32(first+j)
			if w.nb[gi] >= val {
				break
			}
			if w.nb[gj] < val && hexAdjacent(sites[i], sites[j]) && !w.bonded(gi, gj) {
				w.link(gi, gj)
			}
		}
	}

	kb, kr := w.p.BondStiffness, w.p.RepulsionStiffness
	// A displacement of force / (4 S) per step, S the largest stiffness one
	// blob can carry, is the same margin as StabilityLimit.
	gain := StabilityLimit / 2 / (float64(w.val)*kb + 6*kr)
	var springs []pair
	for i := 0; i < n; i++ {
		gi := first + i
		for s := 0; s < int(w.nb[gi]); s++ {
			if j := int(w.adj[gi*w.val+s]) - first; j > i {
				springs = append(springs, pair{int32(i), int32(j)})
			}
		}
	}
	fx := make([]float64, n)
	fy := make([]float64, n)
	for iter := 0; iter < 20000; iter++ {
		clear(fx)
		clear(fy)
		for _, s := range springs {
			i, j := int(s.a), int(s.b)
			dx := x[j] - x[i]
			dy := y[j] - y[i]
			d := math.Sqrt(dx*dx + dy*dy)
			if d == 0 {
				continue
			}
			g := kb * (d - w.rad[first+i] - w.rad[first+j]) / d
			fx[i] += g * dx
			fy[i] += g * dy
			fx[j] -= g * dx
			fy[j] -= g * dy
		}
		for i := 0; i < n; i++ {
			ri := w.rad[first+i]
			for j := i + 1; j < n; j++ {
				dx := x[j] - x[i]
				dy := y[j] - y[i]
				rs := ri + w.rad[first+j]
				d2 := dx*dx + dy*dy
				if d2 >= rs*rs || d2 == 0 {
					continue
				}
				d := math.Sqrt(d2)
				g := kr * (rs - d) / d
				fx[i] -= g * dx
				fy[i] -= g * dy
				fx[j] += g * dx
				fy[j] += g * dy
			}
		}
		worst := 0.0
		for i := 0; i < n; i++ {
			x[i] += gain * fx[i]
			y[i] += gain * fy[i]
			worst = math.Max(worst, gain*math.Hypot(fx[i], fy[i]))
		}
		if worst < 1e-7 {
			break
		}
	}

	// Centre the relaxed cluster on the requested point.
	mx, my := 0.0, 0.0
	for i := 0; i < n; i++ {
		mx += x[i]
		my += y[i]
	}
	mx /= float64(n)
	my /= float64(n)
	for i := 0; i < n; i++ {
		w.x[first+i] = centre[0] + x[i] - mx
		w.y[first+i] = centre[1] + y[i] - my
	}
}
