package network

import (
	"math"
	"math/rand/v2"
)

// DefaultParams returns the default inputs. Temperature and viscosity are
// measured values for water. Every other matter, bond and integration value is
// an assumption chosen in the tuning step of iterations/plan-gel-network.md
// (passive recruitment, seeds 101-108, mechanics-level observables only).
//
// FROZEN on 2 December 2026 after the tuning step. With these values and the
// founders on separate streamlines (place.go), the eight tuning seeds at 600 s
// gave eligible descendants in 8 of 8 runs, unmixed descendants of both
// families in 7 of 8 and a pooled median gel size of 71 blobs. The values
// tried are in iterations/gel-network/tuning-log.txt. Changing a value here
// after the comparison on seeds 1-32 makes a new model, not a rerun.
func DefaultParams() Params {
	return Params{
		Width: 80, Height: 50,
		// 1200 loose blobs cover 8.5% of the field (3000 covered 21% and
		// gelled at once). Founders of 60 are 10% of all blobs, stable at
		// these rates, and leave a bath of 1080 blobs to dilute them.
		Blobs: 1200, FounderBlobs: 60,
		RadiusTight: 0.20, RadiusLoose: 0.30, // assumed, unchanged by tuning
		Valence:     5, // assumed; 4 broke gels too easily and mixed the families
		Temperature: 298.15, Viscosity: 0.00089, Ions: 0.75,
		// Shear rate (assumed): splits and collisions at a rate that keeps
		// median gel size in 30-150 blobs at RuptureForce 0.12.
		ShearRate: 3.7,
		// Springs (assumed): 0.15 pN/µm gives a thermal bond spread
		// sqrt(kT/k) = 0.17 µm and, with Valence 5, the stability ratio
		// Dt*(Valence*k_b + 6*k_r)/drag = 0.49 at Dt = 1 ms.
		BondStiffness: 0.15, RepulsionStiffness: 0.15,
		// Bond kinetics (assumed). Slow formation and near-permanent bonds at
		// zero tension: a gel-gel contact rarely forms more than one bond
		// before shear tears it, while gel interiors share the load. Faster
		// rupture (OffRate >= 1/s) melted the founders; faster formation with
		// OffRate near 0.5/s condensed the whole bath at once.
		CaptureGap: 0.092, OnRate: 8.6, OffRate: 0.013,
		OffRateNoIons: 5,    // assumed, unchanged by tuning; Ions = 0 dissolves gels
		RuptureForce:  0.12, // assumed Bell force scale; 0.15 left the median gel at 151 blobs
		TightStrength: 1,    // switch off: bond strength independent of packing
		Feedback:      0.85, // condition of the comparison, not tuned
		Cooperativity: 4,    // condition of the comparison, not tuned
		SenseRange:    1.2,  // assumed, unchanged by tuning
		Founders:      0, Seed: 7,
		Dt: 0.001, // largest 1-2-5 step under the stability limit; see the halving tests
	}
}

// Streams of the three generators a world owns. Placement, Brownian noise and
// bond kinetics draw from separate PCG streams of the same seed, so a change
// in the number of kinetic draws never shifts the noise sequence by itself.
const (
	streamPlace uint64 = 0x9e3779b97f4a7c15
	streamNoise uint64 = 0xbf58476d1ce4e5b9
	streamBonds uint64 = 0x94d049bb133111eb
)

// maxBellExponent caps tension / RuptureForce so the rate cannot overflow.
// exp(50) is about 5e21, far beyond any rate at which a bond survives a step.
const maxBellExponent = 50

type pair struct{ a, b int32 }

// World is one chamber. It is not safe for concurrent use. Separate worlds
// share no state and may run on separate goroutines.
//
// One call of step does, in this order:
//
//  1. sort the blobs into the cell grid at their current positions;
//  2. bonds: accumulate the spring force of every bond and decide, from its
//     tension now, whether it ruptures in this step (bond-list order);
//  3. pairs: accumulate the repulsion of every overlapping pair and list the
//     pairs within the capture gap that could bond (cell order);
//  4. form bonds among the listed pairs, in list order, recruiting unbound
//     blobs as they bond;
//  5. remove the bonds that ruptured in 2, releasing blobs left without a bond;
//  6. move every blob by drift, shear and noise, wrap x and reflect y.
//
// A bond therefore pulls during the step in which it ruptures, and a bond
// formed in a step first pulls and can first rupture in the next one.
type World struct {
	p    Params
	cond Conditions
	step int64

	n   int
	val int

	// Blob state, struct of arrays.
	x, y   []float64
	fx, fy []float64
	rad    []float64 // current radius
	mob    []float64 // Dt / drag
	amp    []float64 // sqrt(2 D Dt)
	tight  []bool
	origin []int8
	joined []float64
	nb     []int8  // bonds held
	adj    []int32 // n*val partner slots; blob i uses adj[i*val : i*val+nb[i]]

	// bondList holds every bond once, lower blob index first. Its order is
	// the order of the rupture draws: new bonds are appended, and a ruptured
	// bond is replaced by the last one.
	bondList []pair

	// Derived constants.
	radL, radT float64
	mobL, mobT float64
	ampL, ampT float64
	rcut2      float64 // square of the largest pair interaction distance
	pOn        float64 // formation probability per eligible pair per step
	k0dt       float64 // rupture rate at zero tension times Dt
	pOff0      float64 // rupture probability per step at zero tension

	// Cell grid, rebuilt every step.
	nx, ny     int
	invCw      float64
	invCh      float64
	cellStart  []int32 // nx*ny+1
	cellCursor []int32 // nx*ny
	cellOf     []int32 // cell of each blob
	scell      []int32 // cell of the blob at each sorted position
	order      []int32 // blob index at each sorted position
	sx, sy, sr []float64
	sfx, sfy   []float64 // repulsion summed per sorted position
	sfree      []bool    // the blob at each sorted position can take another bond

	cand   []pair  // pairs that may bond this step
	breaks []int32 // positions in bondList of the bonds that rupture this step, ascending

	rngNoise *rand.Rand
	srcBonds *rand.PCG

	counters Counters

	// Test hooks. noNoise drops the Brownian term. frozen skips the move.
	noNoise bool
	frozen  bool
}

// New validates the inputs, places the two founder gels and the unbound blobs,
// and returns a world at time zero. The same Params give the same trajectory.
func New(p Params) (*World, error) {
	if err := validate(p); err != nil {
		return nil, err
	}
	w := alloc(p)
	if err := w.place(); err != nil {
		return nil, err
	}
	return w, nil
}

// alloc builds a world whose blobs are all unbound bath blobs at the origin.
func alloc(p Params) *World {
	n := p.Blobs
	w := &World{
		p:    p,
		cond: Conditions{Ions: p.Ions, ShearRate: p.ShearRate, Feedback: p.Feedback},
		n:    n,
		val:  p.Valence,
	}
	w.x = make([]float64, n)
	w.y = make([]float64, n)
	w.fx = make([]float64, n)
	w.fy = make([]float64, n)
	w.rad = make([]float64, n)
	w.mob = make([]float64, n)
	w.amp = make([]float64, n)
	w.tight = make([]bool, n)
	w.origin = make([]int8, n)
	w.joined = make([]float64, n)
	w.nb = make([]int8, n)
	w.adj = make([]int32, n*w.val)

	kT := Boltzmann * p.Temperature
	dragL := drag(p.Viscosity, p.RadiusLoose)
	dragT := drag(p.Viscosity, p.RadiusTight)
	w.radL, w.radT = p.RadiusLoose, p.RadiusTight
	w.mobL, w.mobT = p.Dt/dragL, p.Dt/dragT
	w.ampL, w.ampT = math.Sqrt(2*kT/dragL*p.Dt), math.Sqrt(2*kT/dragT*p.Dt)
	for i := 0; i < n; i++ {
		w.origin[i] = OriginBath
		w.joined[i] = -1
		w.rad[i], w.mob[i], w.amp[i] = w.radL, w.mobL, w.ampL
	}

	rc := reach(p)
	w.rcut2 = rc * rc
	w.nx = int(p.Width / rc)
	w.ny = int(p.Height / rc)
	if w.ny < 1 {
		w.ny = 1
	}
	w.invCw = float64(w.nx) / p.Width
	w.invCh = float64(w.ny) / p.Height
	cells := w.nx * w.ny
	w.cellStart = make([]int32, cells+1)
	w.cellCursor = make([]int32, cells)
	w.cellOf = make([]int32, n)
	w.scell = make([]int32, n)
	w.order = make([]int32, n)
	w.sx = make([]float64, n)
	w.sy = make([]float64, n)
	w.sr = make([]float64, n)
	w.sfx = make([]float64, n)
	w.sfy = make([]float64, n)
	w.sfree = make([]bool, n)
	w.cand = make([]pair, 0, 4*n)
	w.breaks = make([]int32, 0, n)
	w.bondList = make([]pair, 0, n*w.val/2+1)

	w.rngNoise = rand.New(rand.NewPCG(p.Seed, streamNoise))
	w.srcBonds = rand.NewPCG(p.Seed, streamBonds)
	w.applyConditions()
	return w
}

// drag is the Stokes drag of a sphere, 6 pi eta r, in pN·s/µm.
func drag(viscosity, radius float64) float64 { return 6 * math.Pi * viscosity * radius }

// reach is the largest centre distance at which two blobs interact directly:
// two of the larger radius plus the capture gap. It sets the grid cell size.
func reach(p Params) float64 {
	return 2*math.Max(p.RadiusLoose, p.RadiusTight) + p.CaptureGap
}

// applyConditions recomputes the per-step probabilities from w.cond.
func (w *World) applyConditions() {
	c := w.cond
	w.pOn = -math.Expm1(-w.p.OnRate * c.Ions * w.p.Dt)
	dry := 1 - c.Ions
	w.k0dt = (w.p.OffRate + w.p.OffRateNoIons*dry*dry*dry) * w.p.Dt
	w.pOff0 = -math.Expm1(-w.k0dt)
}

// Advance integrates the given number of time steps.
func (w *World) Advance(steps int) {
	for s := 0; s < steps; s++ {
		w.advanceOne()
	}
}

// Step is the number of time steps taken.
func (w *World) Step() int64 { return w.step }

// Time is Step * Dt in seconds.
func (w *World) Time() float64 { return float64(w.step) * w.p.Dt }

// Params returns the inputs the world was created with.
func (w *World) Params() Params { return w.p }

// Conditions returns the conditions in force for the next step.
func (w *World) Conditions() Conditions { return w.cond }

// SetConditions changes ions, shear rate and feedback for all later steps.
// It rejects values outside their ranges and NaN, and then changes nothing.
func (w *World) SetConditions(c Conditions) error {
	if err := validateConditions(c); err != nil {
		return err
	}
	w.cond = c
	w.applyConditions()
	return nil
}

// Snapshot returns a self-contained copy of the current state.
func (w *World) Snapshot() Snapshot {
	var s Snapshot
	w.Fill(&s)
	return s
}

// Fill writes the current state into dst, reusing its slices, so a window can
// read the state every frame without allocating. Bonds are listed by lower
// blob index ascending, then in that blob's slot order.
func (w *World) Fill(dst *Snapshot) {
	dst.Step = w.step
	dst.Time = w.Time()
	dst.Width = w.p.Width
	dst.Height = w.p.Height
	dst.Conditions = w.cond
	dst.Counters = w.counters

	blobs := dst.Blobs[:0]
	for i := 0; i < w.n; i++ {
		blobs = append(blobs, Blob{
			X: w.x[i], Y: w.y[i],
			Tight:  w.tight[i],
			Origin: w.origin[i],
			Joined: w.joined[i],
			Bonds:  w.nb[i],
		})
	}
	dst.Blobs = blobs

	bonds := dst.Bonds[:0]
	kb := w.p.BondStiffness
	for i := 0; i < w.n; i++ {
		base := i * w.val
		for s := 0; s < int(w.nb[i]); s++ {
			j := int(w.adj[base+s])
			if j < i {
				continue
			}
			dx := w.wrapDx(w.x[j] - w.x[i])
			dy := w.y[j] - w.y[i]
			d := math.Sqrt(dx*dx + dy*dy)
			bonds = append(bonds, Bond{A: int32(i), B: int32(j), Tension: kb * (d - w.rad[i] - w.rad[j])})
		}
	}
	dst.Bonds = bonds
}

// wrapDx returns the minimum-image separation along x.
func (w *World) wrapDx(dx float64) float64 {
	half := 0.5 * w.p.Width
	if dx > half {
		return dx - w.p.Width
	}
	if dx < -half {
		return dx + w.p.Width
	}
	return dx
}
