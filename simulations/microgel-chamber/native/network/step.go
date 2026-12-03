package network

import (
	"math"
	"math/rand/v2"
)

// uniform returns a number in [0, 1) with 53 random bits, the same mapping
// as math/rand/v2's Float64, without the interface call.
func uniform(src *rand.PCG) float64 {
	return float64(src.Uint64()>>11) * (1.0 / (1 << 53))
}

// advanceOne takes one time step. The order of the passes is described on World.
func (w *World) advanceOne() {
	w.buildGrid()
	clear(w.fx)
	clear(w.fy)
	w.bondPass()
	w.pairPass()
	if len(w.cand) > 0 {
		w.formBonds()
	}
	if len(w.breaks) > 0 {
		w.applyBreaks()
	}
	if !w.frozen {
		w.move()
	}
	w.step++
}

// buildGrid sorts the blobs by cell with a counting sort. Cells are numbered
// row by row (cy*nx + cx), and within a cell the blobs keep ascending index
// order, so the traversal is deterministic.
func (w *World) buildGrid() {
	nx, ny := w.nx, w.ny
	start := w.cellStart
	clear(start)
	for i := 0; i < w.n; i++ {
		cx := int(w.x[i] * w.invCw)
		if cx >= nx {
			cx = nx - 1
		} else if cx < 0 {
			cx = 0
		}
		cy := int(w.y[i] * w.invCh)
		if cy >= ny {
			cy = ny - 1
		} else if cy < 0 {
			cy = 0
		}
		c := cy*nx + cx
		w.cellOf[i] = int32(c)
		start[c+1]++
	}
	for c := 1; c < len(start); c++ {
		start[c] += start[c-1]
	}
	copy(w.cellCursor, start)
	canBond := w.pOn > 0
	val := int8(w.val)
	for i := 0; i < w.n; i++ {
		c := w.cellOf[i]
		s := w.cellCursor[c]
		w.cellCursor[c] = s + 1
		w.order[s] = int32(i)
		w.scell[s] = c
		w.sx[s] = w.x[i]
		w.sy[s] = w.y[i]
		w.sr[s] = w.rad[i]
		w.sfree[s] = canBond && w.nb[i] < val
	}
	clear(w.sfx)
	clear(w.sfy)
}

// bondPass adds the spring force of every bond and draws its rupture.
//
// The rupture probability of a bond in one step is 1 - exp(-k Dt) with
// k = k0 * exp(max(tension, 0) / F), k0 = OffRate + OffRateNoIons (1 - Ions)^3
// and F = RuptureForce, times TightStrength when both blobs are tight. One
// uniform number is drawn per bond per step, in bond-list order, whenever
// k0 > 0. The exponential is evaluated only when the draw could be a
// rupture: since 1 - exp(-a) <= a and exp(e) <= 1 + e + e² on [0, 1.5], a
// draw at or above k0 Dt (1 + e + e²) cannot be one. The shortcut changes no
// outcome.
func (w *World) bondPass() {
	w.breaks = w.breaks[:0]
	kb := w.p.BondStiffness
	k0dt := w.k0dt
	width, half := w.p.Width, 0.5*w.p.Width
	invForce := 1 / w.p.RuptureForce
	invForceTight := invForce / w.p.TightStrength
	strong := w.p.TightStrength != 1
	x, y, rad, fx, fy := w.x, w.y, w.rad, w.fx, w.fy
	src := w.srcBonds
	for k, b := range w.bondList {
		i, j := b.a, b.b
		dx := x[j] - x[i]
		if dx > half {
			dx -= width
		} else if dx < -half {
			dx += width
		}
		dy := y[j] - y[i]
		d := math.Sqrt(dx*dx + dy*dy)
		tension := kb * (d - rad[i] - rad[j])
		if d > 0 {
			g := tension / d
			gx, gy := g*dx, g*dy
			fx[i] += gx
			fy[i] += gy
			fx[j] -= gx
			fy[j] -= gy
		}
		if k0dt <= 0 {
			continue
		}
		u := uniform(src)
		pull := 0.5 * (tension + math.Abs(tension)) // max(tension, 0)
		e := pull * invForce
		if strong && w.tight[i] && w.tight[j] {
			e = pull * invForceTight
		}
		if e < 1.5 && u >= k0dt*(1+e+e*e) {
			continue
		}
		if e > maxBellExponent {
			e = maxBellExponent
		}
		if u < -math.Expm1(-k0dt*math.Exp(e)) {
			w.breaks = append(w.breaks, int32(k))
		}
	}
}

// pairPass visits every pair of blobs in the same or adjacent cells once: for
// a blob, the later blobs of its own cell, the cell to its right, and the
// three cells of the row above. Cells of one row are contiguous in the sorted
// arrays, so those are two ranges, plus separate ranges where the neighbour
// cell lies across the periodic boundary and x is shifted by the width.
// Repulsion is summed per sorted position and added to the blob forces at
// the end.
func (w *World) pairPass() {
	w.cand = w.cand[:0]
	n := int32(w.n)
	nx, ny := int32(w.nx), int32(w.ny)
	start := w.cellStart
	width := w.p.Width
	for a0 := int32(0); a0 < n; {
		c := w.scell[a0]
		a1 := start[c+1]
		cy := c / nx
		cx := c - cy*nx
		row := c - cx
		if cx+1 < nx {
			w.pairsAhead(a0, a1, start[c+2])
		} else {
			w.pairsAhead(a0, a1, a1)
			w.pairsBlock(a0, a1, start[row], start[row+1], width)
		}
		if cy+1 < ny {
			up := row + nx
			switch {
			case cx == 0:
				w.pairsBlock(a0, a1, start[up], start[up+2], 0)
				w.pairsBlock(a0, a1, start[up+nx-1], start[up+nx], -width)
			case cx == nx-1:
				w.pairsBlock(a0, a1, start[up+cx-1], start[up+cx+1], 0)
				w.pairsBlock(a0, a1, start[up], start[up+1], width)
			default:
				w.pairsBlock(a0, a1, start[up+cx-1], start[up+cx+2], 0)
			}
		}
		a0 = a1
	}
	for s, i := range w.order {
		w.fx[i] += w.sfx[s]
		w.fy[i] += w.sfy[s]
	}
}

// pairsAhead pairs each sorted position a in [a0, a1) with the positions
// after it up to end.
func (w *World) pairsAhead(a0, a1, end int32) {
	sx, sy, sr, sfx, sfy, sfree := w.sx, w.sy, w.sr, w.sfx, w.sfy, w.sfree
	rc2 := w.rcut2
	kr, gap := w.p.RepulsionStiffness, w.p.CaptureGap
	for a := a0; a < a1; a++ {
		xa, ya, ra := sx[a], sy[a], sr[a]
		fxa, fya := 0.0, 0.0
		for b := a + 1; b < end; b++ {
			dx := sx[b] - xa
			dy := sy[b] - ya
			d2 := dx*dx + dy*dy
			if d2 >= rc2 {
				continue
			}
			rs := ra + sr[b]
			if d2 < rs*rs {
				if d := math.Sqrt(d2); d > 0 {
					g := kr * (rs - d) / d
					gx, gy := g*dx, g*dy
					fxa -= gx
					fya -= gy
					sfx[b] += gx
					sfy[b] += gy
				}
			} else if lim := rs + gap; d2 >= lim*lim {
				continue
			}
			if sfree[a] && sfree[b] {
				w.candidate(w.order[a], w.order[b])
			}
		}
		sfx[a] += fxa
		sfy[a] += fya
	}
}

// pairsBlock pairs each sorted position in [a0, a1) with each in [b0, b1).
// shift is added to the x of the second blob: zero, or plus or minus the
// width when its cell lies across the periodic boundary.
func (w *World) pairsBlock(a0, a1, b0, b1 int32, shift float64) {
	if b0 == b1 {
		return
	}
	sx, sy, sr, sfx, sfy, sfree := w.sx, w.sy, w.sr, w.sfx, w.sfy, w.sfree
	rc2 := w.rcut2
	kr, gap := w.p.RepulsionStiffness, w.p.CaptureGap
	for a := a0; a < a1; a++ {
		xa, ya, ra := sx[a]-shift, sy[a], sr[a]
		fxa, fya := 0.0, 0.0
		for b := b0; b < b1; b++ {
			dx := sx[b] - xa
			dy := sy[b] - ya
			d2 := dx*dx + dy*dy
			if d2 >= rc2 {
				continue
			}
			rs := ra + sr[b]
			if d2 < rs*rs {
				if d := math.Sqrt(d2); d > 0 {
					g := kr * (rs - d) / d
					gx, gy := g*dx, g*dy
					fxa -= gx
					fya -= gy
					sfx[b] += gx
					sfy[b] += gy
				}
			} else if lim := rs + gap; d2 >= lim*lim {
				continue
			}
			if sfree[a] && sfree[b] {
				w.candidate(w.order[a], w.order[b])
			}
		}
		sfx[a] += fxa
		sfy[a] += fya
	}
}

// candidate lists blobs i and j as a pair that may bond in this step: within
// the capture gap, each with a free bond slot, not bonded to each other.
func (w *World) candidate(i, j int32) {
	if w.bonded(i, j) {
		return
	}
	if i > j {
		i, j = j, i
	}
	w.cand = append(w.cand, pair{i, j})
}

// bonded reports whether blobs i and j share a bond.
func (w *World) bonded(i, j int32) bool {
	base := int(i) * w.val
	for s := 0; s < int(w.nb[i]); s++ {
		if w.adj[base+s] == j {
			return true
		}
	}
	return false
}

// formBonds turns listed pairs into bonds with the per-step probability.
//
// For a pair (i, j), i < j, that bonds: every endpoint that held no bond is
// recruited. Both endpoints sense their surroundings before the bond exists,
// i first, then j. So two unbound blobs that bond with each other do not
// sense each other, and each sees the other bonded blobs in range, if any.
// The bond is then made, and the states are drawn in the order i, then j.
// Bonds made earlier in the same step are already in place and are sensed.
// Joined is the time at the end of this step, the first time at which a
// snapshot shows the bond.
func (w *World) formBonds() {
	val := int8(w.val)
	now := float64(w.step+1) * w.p.Dt
	for _, c := range w.cand {
		i, j := c.a, c.b
		if w.nb[i] >= val || w.nb[j] >= val {
			continue
		}
		if uniform(w.srcBonds) >= w.pOn {
			continue
		}
		freeI, freeJ := w.nb[i] == 0, w.nb[j] == 0
		var seenI, tightI, seenJ, tightJ int
		if freeI {
			seenI, tightI = w.sense(i)
		}
		if freeJ {
			seenJ, tightJ = w.sense(j)
		}
		w.link(i, j)
		w.counters.BondsFormed++
		if freeI {
			w.recruit(i, seenI, tightI, now)
		}
		if freeJ {
			w.recruit(j, seenJ, tightJ, now)
		}
	}
}

// sense counts the blobs that hold at least one bond within SenseRange of
// blob i, itself excluded, and how many of them are tight. It reads the grid
// built at the start of the step. Positions have not changed since.
func (w *World) sense(i int32) (seen, tight int) {
	xi, yi := w.x[i], w.y[i]
	r := w.p.SenseRange
	r2 := r * r
	nx, ny := w.nx, w.ny
	width, half := w.p.Width, 0.5*w.p.Width

	cy0 := 0
	if yi-r > 0 {
		cy0 = int((yi - r) * w.invCh)
	}
	cy1 := int((yi + r) * w.invCh)
	if cy1 >= ny {
		cy1 = ny - 1
	}
	cx0 := int(math.Floor((xi - r) * w.invCw))
	cx1 := int(math.Floor((xi + r) * w.invCw))
	if cx1-cx0+1 > nx {
		cx0, cx1 = 0, nx-1
	}
	for cy := cy0; cy <= cy1; cy++ {
		for cxu := cx0; cxu <= cx1; cxu++ {
			cx := cxu
			if cx < 0 {
				cx += nx
			} else if cx >= nx {
				cx -= nx
			}
			c := cy*nx + cx
			for s := w.cellStart[c]; s < w.cellStart[c+1]; s++ {
				k := w.order[s]
				if k == i || w.nb[k] == 0 {
					continue
				}
				dx := w.sx[s] - xi
				if dx > half {
					dx -= width
				} else if dx < -half {
					dx += width
				}
				dy := w.sy[s] - yi
				if dx*dx+dy*dy <= r2 {
					seen++
					if w.tight[k] {
						tight++
					}
				}
			}
		}
	}
	return seen, tight
}

// recruit draws the packing state of a blob that has just formed its first bond.
func (w *World) recruit(i int32, seen, tight int, now float64) {
	q := 0.0
	if seen > 0 {
		q = float64(tight) / float64(seen)
	}
	prob := TightProbability(w.cond.Feedback, w.p.Cooperativity, w.cond.Ions, q, seen > 0)
	isTight := uniform(w.srcBonds) < prob
	w.setTight(i, isTight)
	w.joined[i] = now
	w.counters.Recruited++
	if isTight {
		w.counters.RecruitedTight++
	}
}

// setTight sets the packing state of a blob and the size that goes with it.
func (w *World) setTight(i int32, tight bool) {
	w.tight[i] = tight
	if tight {
		w.rad[i], w.mob[i], w.amp[i] = w.radT, w.mobT, w.ampT
	} else {
		w.rad[i], w.mob[i], w.amp[i] = w.radL, w.mobL, w.ampL
	}
}

// link adds a bond between i and j. The caller has checked the valence.
func (w *World) link(i, j int32) {
	if i > j {
		i, j = j, i
	}
	w.adj[int(i)*w.val+int(w.nb[i])] = j
	w.nb[i]++
	w.adj[int(j)*w.val+int(w.nb[j])] = i
	w.nb[j]++
	w.bondList = append(w.bondList, pair{i, j})
}

// unlinkHalf removes j from the slots of i by moving the last slot into its place.
func (w *World) unlinkHalf(i, j int32) {
	base := int(i) * w.val
	last := int(w.nb[i]) - 1
	for s := 0; s <= last; s++ {
		if w.adj[base+s] == j {
			w.adj[base+s] = w.adj[base+last]
			w.nb[i]--
			return
		}
	}
	panic("network: bond list out of step")
}

// applyBreaks removes the bonds that ruptured in this step, highest list
// position first, each by moving the last bond of the list into its place.
// A blob left without a bond becomes unbound: loose size, not tight,
// Joined = -1 (the lower-index blob of the bond first).
func (w *World) applyBreaks() {
	for m := len(w.breaks) - 1; m >= 0; m-- {
		k := w.breaks[m]
		b := w.bondList[k]
		last := len(w.bondList) - 1
		w.bondList[k] = w.bondList[last]
		w.bondList = w.bondList[:last]
		w.unlinkHalf(b.a, b.b)
		w.unlinkHalf(b.b, b.a)
		w.counters.BondsRuptured++
		if w.nb[b.a] == 0 {
			w.release(b.a)
		}
		if w.nb[b.b] == 0 {
			w.release(b.b)
		}
	}
}

func (w *World) release(i int32) {
	w.setTight(i, false)
	w.joined[i] = -1
	w.counters.Released++
}

// move applies dx = (F/drag) Dt + u(y) Dt + sqrt(2 D Dt) N(0,1) to every
// blob, with u_x = ShearRate (y - Height/2) taken at the start of the step.
// Two normal numbers are drawn per blob, x then y, in ascending blob order.
func (w *World) move() {
	width, height := w.p.Width, w.p.Height
	shearDt := w.cond.ShearRate * w.p.Dt
	mid := 0.5 * height
	rng := w.rngNoise
	noise := !w.noNoise
	for i := 0; i < w.n; i++ {
		m := w.mob[i]
		y := w.y[i]
		dx := w.fx[i]*m + shearDt*(y-mid)
		dy := w.fy[i] * m
		if noise {
			a := w.amp[i]
			dx += a * rng.NormFloat64()
			dy += a * rng.NormFloat64()
		}
		x := w.x[i] + dx
		if x >= width {
			x -= width
			if x >= width {
				x = math.Mod(x, width)
			}
		} else if x < 0 {
			x += width
			if x < 0 {
				x = math.Mod(x, width) + width
			}
			if x >= width {
				x = 0
			}
		}
		y += dy
		if y < 0 || y > height {
			y = reflect(y, height)
		}
		w.x[i] = x
		w.y[i] = y
	}
}

// reflect folds y back into [0, h] off walls at 0 and h.
func reflect(y, h float64) float64 {
	if y < 0 {
		y = -y
	}
	if y > h {
		y = math.Mod(y, 2*h)
		if y > h {
			y = 2*h - y
		}
	}
	return y
}
