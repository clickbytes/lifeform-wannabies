package network

import (
	"math"
	"testing"
)

// The physics tests fix every value they depend on, so that tuning the
// defaults does not move them. Seeds here are 1001 and above: seeds 1-32 are
// reserved for the comparison and 101-108 for tuning.

// physicsParams is a world of non-interacting blobs: no bond kinetics, no
// shear and a repulsion too weak to move anything (1e-12 pN/µm).
func physicsParams() Params {
	return Params{
		Width: 80, Height: 50,
		Blobs: 4, FounderBlobs: 2, RadiusTight: 0.20, RadiusLoose: 0.30, Valence: 1,
		Temperature: 298.15, Viscosity: 0.00089, Ions: 0.75, ShearRate: 0,
		BondStiffness: 0.5, RepulsionStiffness: 1e-12, CaptureGap: 0.10,
		OnRate: 0, OffRate: 0, OffRateNoIons: 0, RuptureForce: 0.5, TightStrength: 1,
		Feedback: 0, Cooperativity: 4, SenseRange: 1.2,
		Founders: 0, Seed: 1001, Dt: 0.001,
	}
}

// bareWorld validates p and returns a world of unbound bath blobs at the
// origin, without founders. The test then places and bonds blobs itself.
func bareWorld(t testing.TB, p Params) *World {
	t.Helper()
	if err := validate(p); err != nil {
		t.Fatal(err)
	}
	return alloc(p)
}

// testBond bonds i and j as if both had been recruited at time zero.
func (w *World) testBond(i, j int, tightI, tightJ bool) {
	w.setTight(int32(i), tightI)
	w.setTight(int32(j), tightJ)
	w.joined[i], w.joined[j] = 0, 0
	w.link(int32(i), int32(j))
}

func kT(p Params) float64 { return Boltzmann * p.Temperature }

func diffusion(p Params, radius float64) float64 {
	return kT(p) / (6 * math.Pi * p.Viscosity * radius)
}

// freeMSD runs n free blobs for the given time and returns the mean squared
// displacement along x and along y. The blobs start on a lattice in the
// middle of a tall field, at least 50 µm from either wall, so none reflects.
func freeMSD(t *testing.T, dt, duration float64, seed uint64) (msdX, msdY float64, n int) {
	p := physicsParams()
	p.Width, p.Height = 200, 200
	p.Blobs = 40000
	p.Dt = dt
	p.Seed = seed
	w := bareWorld(t, p)
	x0 := make([]float64, p.Blobs)
	y0 := make([]float64, p.Blobs)
	for i := 0; i < p.Blobs; i++ {
		w.x[i] = 0.5 + float64(i%200)
		w.y[i] = 50.25 + 0.5*float64(i/200)
		x0[i], y0[i] = w.x[i], w.y[i]
	}
	w.Advance(int(math.Round(duration / dt)))
	for i := 0; i < p.Blobs; i++ {
		dx := w.wrapDx(w.x[i] - x0[i])
		dy := w.y[i] - y0[i]
		msdX += dx * dx
		msdY += dy * dy
	}
	return msdX / float64(p.Blobs), msdY / float64(p.Blobs), p.Blobs
}

// slowTests: the seven statistical tests of this file that take more than two
// seconds each call t.Parallel. Each builds its own worlds, a world owns its two
// generators, and nothing here is package-level state, so running them side by
// side cannot change what any of them measures. Sequentially they took 28 of
// the 32 seconds of a -short run.

// A free blob diffuses with <dx² + dy²> = 4 D t, D = kT / (6 pi eta r) for
// the unbound (loose) radius.
//
// Sampling error: the sum of the two squared components over N independent
// blobs is 2 D t times a chi-square variable with 2N degrees of freedom, so
// the relative standard error of the mean is 1/sqrt(N) = 0.5% for N = 40000.
// The Euler step is exact for free diffusion, so there is no step-size bias.
// Tolerance: 4 standard errors = 2%, and 2.8% (4 sqrt(2/N)) for one component.
func TestFreeDiffusionMatchesStokesEinstein(t *testing.T) {
	t.Parallel() // its own worlds and generators; see the note on slowTests
	const duration = 1.0
	p := physicsParams()
	want := 4 * diffusion(p, p.RadiusLoose) * duration
	msdX, msdY, n := freeMSD(t, 0.001, duration, 1001)
	got := msdX + msdY
	tol := 4 / math.Sqrt(float64(n))
	t.Logf("MSD at %.1f s: measured %.5f µm², expected 4Dt = %.5f µm², ratio %.4f, tolerance ±%.3f", duration, got, want, got/want, tol)
	if math.Abs(got/want-1) > tol {
		t.Errorf("MSD = %.5f µm², want %.5f within %.1f%%", got, want, 100*tol)
	}
	tol1 := 4 * math.Sqrt(2/float64(n))
	for name, v := range map[string]float64{"x": msdX, "y": msdY} {
		t.Logf("  component %s: %.5f µm², expected 2Dt = %.5f, ratio %.4f, tolerance ±%.3f", name, v, want/2, 2*v/want, tol1)
		if math.Abs(2*v/want-1) > tol1 {
			t.Errorf("MSD along %s = %.5f µm², want %.5f within %.1f%%", name, v, want/2, 100*tol1)
		}
	}
}

// Halving the time step leaves free diffusion unchanged: both runs match
// 4 D t and each other. The two runs are independent (different seeds), so
// their ratio has relative standard error sqrt(2)/sqrt(N) = 0.71%.
// Tolerance: 4 standard errors = 2.8%.
func TestHalvingStepLeavesDiffusion(t *testing.T) {
	t.Parallel() // its own worlds and generators; see the note on slowTests
	const duration = 1.0
	p := physicsParams()
	want := 4 * diffusion(p, p.RadiusLoose) * duration
	ax, ay, n := freeMSD(t, 0.002, duration, 1002)
	bx, by, _ := freeMSD(t, 0.001, duration, 1003)
	a, b := ax+ay, bx+by
	tol := 4 * math.Sqrt(2/float64(n))
	t.Logf("MSD/4Dt: Dt=0.002 gives %.4f, Dt=0.001 gives %.4f, ratio %.4f, tolerance ±%.3f", a/want, b/want, a/b, tol)
	if math.Abs(a/b-1) > tol {
		t.Errorf("MSD changed with the time step: %.5f against %.5f µm²", a, b)
	}
}

// A bonded pair fluctuates about its rest length with the equipartition
// spread. Reduced coordinate: rho = r_B - r_A with energy k (|rho| - r0)² / 2.
// In the plane the length |rho| has weight |rho| exp(-k (|rho| - r0)² / 2kT),
// which gives exactly <(|rho| - r0)²> = kT/k and <|rho| - r0> = kT/(k r0)
// when r0 is many spreads long (here 5.5), independent of both drags.
//
// 4000 pairs of one tight and one loose blob are sampled 12 times, 0.05 s
// apart, after 0.1 s. The relaxation time of the length is
// 1 / (k (1/drag_T + 1/drag_L)) = 4 ms, so the samples are independent.
// Sampling error of the variance: sqrt(2/48000) = 0.65%. Step-size bias of
// the Euler scheme: 1/(1 - a/2) with a = Dt k (1/drag_T + 1/drag_L) = 0.0124,
// that is +0.6%. Tolerance: 4 standard errors + bias = 3.2%.
func TestBondedPairEquipartition(t *testing.T) {
	t.Parallel() // its own worlds and generators; see the note on slowTests
	p := physicsParams()
	p.Width, p.Height = 400, 200
	const pairs = 4000
	p.Blobs = 2 * pairs
	p.Dt = 5e-5
	p.Seed = 1004
	w := bareWorld(t, p)
	rest := p.RadiusTight + p.RadiusLoose
	for k := 0; k < pairs; k++ {
		a, b := 2*k, 2*k+1
		w.x[a] = 2 + 4*float64(k%100)
		w.y[a] = 20 + 4*float64(k/100)
		w.x[b] = w.x[a] + rest
		w.y[b] = w.y[a]
		w.testBond(a, b, true, false)
	}
	stepsPer := int(math.Round(0.05 / p.Dt))
	w.Advance(2 * stepsPer)
	var sum, sumSq float64
	samples := 0
	for s := 0; s < 12; s++ {
		w.Advance(stepsPer)
		for k := 0; k < pairs; k++ {
			a, b := 2*k, 2*k+1
			d := math.Hypot(w.wrapDx(w.x[b]-w.x[a]), w.y[b]-w.y[a]) - rest
			sum += d
			sumSq += d * d
			samples++
		}
	}
	if len(w.bondList) != pairs {
		t.Fatalf("bonds = %d, want %d: a bond ruptured with all rates zero", len(w.bondList), pairs)
	}
	got := sumSq / float64(samples)
	want := kT(p) / p.BondStiffness
	a := p.Dt * p.BondStiffness * (1/drag(p.Viscosity, p.RadiusTight) + 1/drag(p.Viscosity, p.RadiusLoose))
	tol := 4*math.Sqrt(2/float64(samples)) + (1/(1-a/2) - 1)
	t.Logf("<(r - r0)²> = %.6f µm², expected kT/k = %.6f µm², ratio %.4f, tolerance ±%.3f (a = %.4f)", got, want, got/want, tol, a)
	if math.Abs(got/want-1) > tol {
		t.Errorf("bond-length variance %.6f µm², want %.6f within %.1f%%", got, want, 100*tol)
	}
	// Mean extension: standard error sqrt(kT/k / samples) = 2.5% of kT/(k r0).
	gotMean := sum / float64(samples)
	wantMean := want / rest
	tolMean := 4 * math.Sqrt(want/float64(samples)) / wantMean
	t.Logf("<r - r0> = %.6f µm, expected kT/(k r0) = %.6f µm, ratio %.4f, tolerance ±%.3f", gotMean, wantMean, gotMean/wantMean, tolMean)
	if math.Abs(gotMean/wantMean-1) > tolMean {
		t.Errorf("mean extension %.6f µm, want %.6f within %.1f%%", gotMean, wantMean, 100*tolMean)
	}
}

// Without noise a blob in shear moves at exactly u_x = ShearRate (y - H/2),
// keeps its y, and x wraps into [0, Width).
func TestShearAdvectionExact(t *testing.T) {
	p := physicsParams()
	p.ShearRate = 5
	p.Blobs = 5
	w := bareWorld(t, p)
	w.noNoise = true
	ys := []float64{2, 15, 25, 33.5, 49}
	for i, y := range ys {
		w.x[i], w.y[i] = 40, y
	}
	const steps = 20000 // 20 s; the outer blobs cross the field about 29 times
	w.Advance(steps)
	for i, y := range ys {
		travelled := p.ShearRate * (y - p.Height/2) * float64(steps) * p.Dt
		want := math.Mod(40+travelled, p.Width)
		if want < 0 {
			want += p.Width
		}
		diff := math.Abs(w.wrapDx(w.x[i] - want))
		t.Logf("y = %4.1f µm: x = %.9f, expected %.9f (travelled %.1f µm), |difference| = %.1e", y, w.x[i], want, travelled, diff)
		if diff > 1e-9 {
			t.Errorf("blob at y = %v: x = %v, want %v", y, w.x[i], want)
		}
		if w.y[i] != y {
			t.Errorf("blob at y = %v drifted across the flow to %v", y, w.y[i])
		}
		if w.x[i] < 0 || w.x[i] >= p.Width {
			t.Errorf("x = %v outside [0, %v)", w.x[i], p.Width)
		}
	}
}

// Without noise a stretched bond relaxes by the factor (1 - a) per step,
// a = Dt k (1/drag_A + 1/drag_B), which checks the force and the Stokes drag
// of both sizes. An overlapping unbonded pair separates the same way with the
// repulsion stiffness.
func TestDeterministicRelaxation(t *testing.T) {
	p := physicsParams()
	p.RepulsionStiffness = 0.3
	p.Dt = 0.0002 // Dt * (BondStiffness + 6 * 0.3) / drag = 0.14
	w := bareWorld(t, p)
	w.noNoise = true
	restBond := p.RadiusTight + p.RadiusLoose
	w.x[0], w.y[0] = 10, 25
	w.x[1], w.y[1] = 10+restBond+0.2, 25
	w.testBond(0, 1, true, false)
	restFree := 2 * p.RadiusLoose
	w.x[2], w.y[2] = 40, 25
	w.x[3], w.y[3] = 40, 25+restFree-0.2
	const steps = 50
	w.Advance(steps)
	inv := 1/drag(p.Viscosity, p.RadiusTight) + 1/drag(p.Viscosity, p.RadiusLoose)
	wantBond := 0.2 * math.Pow(1-p.Dt*p.BondStiffness*inv, steps)
	gotBond := w.x[1] - w.x[0] - restBond
	wantFree := -0.2 * math.Pow(1-p.Dt*p.RepulsionStiffness*2/drag(p.Viscosity, p.RadiusLoose), steps)
	gotFree := w.y[3] - w.y[2] - restFree
	t.Logf("bond extension after %d steps: %.12f µm, expected %.12f", steps, gotBond, wantBond)
	t.Logf("overlap after %d steps: %.12f µm, expected %.12f", steps, gotFree, wantFree)
	if math.Abs(gotBond-wantBond) > 1e-12 {
		t.Errorf("bond extension %v, want %v", gotBond, wantBond)
	}
	if math.Abs(gotFree-wantFree) > 1e-12 {
		t.Errorf("overlap %v, want %v", gotFree, wantFree)
	}
	// The centre of drag does not move: drag_A dx_A + drag_B dx_B = 0.
	shift := drag(p.Viscosity, p.RadiusTight)*(w.x[0]-10) + drag(p.Viscosity, p.RadiusLoose)*(w.x[1]-10-restBond-0.2)
	if math.Abs(shift) > 1e-14 {
		t.Errorf("internal force moved the pair: drag-weighted shift %v", shift)
	}
}

func TestReflectFoldsIntoField(t *testing.T) {
	for _, c := range []struct{ y, h, want float64 }{
		{-0.25, 50, 0.25}, {50.5, 50, 49.5}, {0, 50, 0}, {50, 50, 50},
		{-120, 50, 20}, {130, 50, 30},
	} {
		if got := reflect(c.y, c.h); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("reflect(%v, %v) = %v, want %v", c.y, c.h, got, c.want)
		}
	}
}

// Reflecting walls keep every blob inside and leave a uniform density
// uniform. 20000 free blobs start uniform over a 2000 x 4 µm field and diffuse
// for 2 s (rms displacement 1.8 µm, so most blobs meet a wall). A wall that
// clamped or held blobs would pile them up in the outer tenths.
// Tolerance on each outer tenth: 4 sqrt(0.1 * 0.9 / N) = 0.0085.
func TestWallsReflectAndKeepDensityUniform(t *testing.T) {
	t.Parallel() // its own worlds and generators; see the note on slowTests
	p := physicsParams()
	p.Width, p.Height = 2000, 4
	p.Blobs = 20000
	p.Seed = 1005
	w := bareWorld(t, p)
	for i := 0; i < p.Blobs; i++ {
		w.x[i] = p.Width * (float64(i) + 0.5) / float64(p.Blobs)
		w.y[i] = p.Height * float64((i*7919)%p.Blobs+1) / float64(p.Blobs+1)
	}
	low, high := 0, 0
	const chunks = 20
	for c := 0; c < chunks; c++ {
		w.Advance(100)
		for i := 0; i < p.Blobs; i++ {
			if w.y[i] < 0 || w.y[i] > p.Height {
				t.Fatalf("blob %d left the field: y = %v", i, w.y[i])
			}
			if w.x[i] < 0 || w.x[i] >= p.Width {
				t.Fatalf("blob %d not wrapped: x = %v", i, w.x[i])
			}
		}
	}
	for i := 0; i < p.Blobs; i++ {
		if w.y[i] < 0.1*p.Height {
			low++
		}
		if w.y[i] > 0.9*p.Height {
			high++
		}
	}
	tol := 4 * math.Sqrt(0.1*0.9/float64(p.Blobs))
	fl, fh := float64(low)/float64(p.Blobs), float64(high)/float64(p.Blobs)
	t.Logf("fraction in the lowest tenth %.4f, in the highest tenth %.4f, expected 0.1000 ± %.4f", fl, fh, tol)
	if math.Abs(fl-0.1) > tol || math.Abs(fh-0.1) > tol {
		t.Errorf("density at the walls not uniform: %.4f and %.4f", fl, fh)
	}
}

// heldPairs builds a frozen world of isolated bonded pairs, every bond
// stretched by the same extension, and returns the mean lifetime in seconds.
// A lifetime is the time at the end of the step in which the bond ruptured.
func heldPairs(t *testing.T, p Params, pairs int, extension float64, tight bool) (mean float64, broken int) {
	p.Width, p.Height = 800, 200
	p.Blobs = 2 * pairs
	w := bareWorld(t, p)
	w.frozen = true
	radius := p.RadiusLoose
	if tight {
		radius = p.RadiusTight
	}
	for k := 0; k < pairs; k++ {
		a, b := 2*k, 2*k+1
		w.x[a] = 1 + 4*float64(k%200)
		w.y[a] = 1 + 1.9*float64(k/200)
		w.x[b] = w.x[a] + 2*radius + extension
		w.y[b] = w.y[a]
		w.testBond(a, b, tight, tight)
	}
	alive := make([]bool, pairs)
	for k := range alive {
		alive[k] = true
	}
	total := 0.0
	for len(w.bondList) > 0 && w.step < 10_000_000 {
		w.Advance(1)
		if int(w.counters.BondsRuptured) == broken {
			continue
		}
		for k := 0; k < pairs; k++ {
			if alive[k] && w.nb[2*k] == 0 {
				alive[k] = false
				total += w.Time()
				broken++
			}
		}
	}
	return total / float64(broken), broken
}

// The mean lifetime of an isolated bond matches 1/k, k = (OffRate +
// OffRateNoIons (1 - Ions)³) exp(max(tension, 0) / F). Drawing rupture once
// per step lengthens the mean to Dt / (1 - exp(-k Dt)), about 1/k + Dt/2,
// which is the value compared. With 20000 bonds the standard error of the
// mean of an exponential lifetime is 1/sqrt(20000) = 0.71%.
// Tolerance: 4 standard errors = 2.8%.
func TestBondLifetime(t *testing.T) {
	t.Parallel() // its own worlds and generators; see the note on slowTests
	const pairs = 20000
	tol := 4 / math.Sqrt(pairs)
	cases := []struct {
		name          string
		ions          float64
		extension     float64 // µm
		tight         bool
		tightStrength float64
	}{
		{"zero tension, ions 1", 1, 0, false, 1},
		{"zero tension, ions 0.75", 0.75, 0, false, 1},
		{"zero tension, ions 0", 0, 0, false, 1},
		{"compressed, ions 1", 1, -0.1, false, 1},
		{"tension 0.25 pN, ions 1", 1, 0.5, false, 1},
		{"tension 1.0 pN, ions 1", 1, 2.0, false, 1},
		{"tension 1.0 pN, tight bonds twice as strong", 1, 2.0, true, 2},
		{"tension 1.0 pN, loose bonds with the switch on", 1, 2.0, false, 2},
	}
	for i, c := range cases {
		p := physicsParams()
		p.OffRate, p.OffRateNoIons = 10, 30
		p.Ions = c.ions
		p.TightStrength = c.tightStrength
		p.Seed = 1010 + uint64(i)
		tension := math.Max(p.BondStiffness*c.extension, 0)
		force := p.RuptureForce
		if c.tight {
			force *= p.TightStrength
		}
		k := (p.OffRate + p.OffRateNoIons*math.Pow(1-p.Ions, 3)) * math.Exp(tension/force)
		want := p.Dt / (1 - math.Exp(-k*p.Dt))
		got, broken := heldPairs(t, p, pairs, c.extension, c.tight)
		t.Logf("%s: mean lifetime %.5f s, expected %.5f s (1/k = %.5f), ratio %.4f, tolerance ±%.3f", c.name, got, want, 1/k, got/want, tol)
		if broken != pairs {
			t.Errorf("%s: %d of %d bonds ruptured", c.name, broken, pairs)
		}
		if math.Abs(got/want-1) > tol {
			t.Errorf("%s: mean lifetime %.5f s, want %.5f within %.1f%%", c.name, got, want, 100*tol)
		}
	}
}

// Halving the time step leaves the mean lifetime of a bond held at fixed
// tension (0.4 pN, k = 4 e^0.8 = 8.9 /s) within sampling error. The two
// runs are independent, so the ratio has standard error sqrt(2/20000) = 1%.
// The expected shift from the step size itself is Dt k / 4 = 0.45%.
// Tolerance: 4 standard errors = 4%.
func TestHalvingStepLeavesBondLifetime(t *testing.T) {
	t.Parallel() // its own worlds and generators; see the note on slowTests
	const pairs = 20000
	p := physicsParams()
	p.OffRate, p.Ions = 4, 1
	p.Dt = 0.002
	p.Seed = 1020
	a, _ := heldPairs(t, p, pairs, 0.8, false)
	p.Dt = 0.001
	p.Seed = 1021
	b, _ := heldPairs(t, p, pairs, 0.8, false)
	want := 1 / (4 * math.Exp(0.8))
	tol := 4 * math.Sqrt(2.0/pairs)
	t.Logf("mean lifetime: Dt=0.002 gives %.5f s, Dt=0.001 gives %.5f s, 1/k = %.5f s, ratio %.4f, tolerance ±%.3f", a, b, want, a/b, tol)
	if math.Abs(a/b-1) > tol {
		t.Errorf("lifetime changed with the time step: %.5f against %.5f s", a, b)
	}
}

// The Bell exponent is capped, so an absurd tension gives a finite rate and
// a bond that ruptures in the first step.
func TestBellExponentCapped(t *testing.T) {
	p := physicsParams()
	p.OffRate, p.Ions = 2, 1
	p.RuptureForce = 1e-6
	got, broken := heldPairs(t, p, 10, 20, false)
	if broken != 10 || math.Abs(got-p.Dt) > 1e-12 {
		t.Errorf("bonds under extreme tension: %d ruptured, mean lifetime %v, want all 10 in one step", broken, got)
	}
}

// Two unbound blobs held inside the capture gap bond after a mean time
// 1/(OnRate Ions), drawn once per step: Dt / (1 - exp(-OnRate Ions Dt)).
// Pairs held just outside the gap never bond.
// Tolerance: 4 standard errors of an exponential mean = 2.8% for 20000 pairs.
func TestBondFormationRate(t *testing.T) {
	t.Parallel() // its own worlds and generators; see the note on slowTests
	const pairs = 20000
	p := physicsParams()
	p.Width, p.Height = 400, 200
	p.Blobs = 4 * pairs
	p.OnRate, p.Ions = 8, 0.75
	p.Seed = 1030
	w := bareWorld(t, p)
	w.frozen = true
	for k := 0; k < pairs; k++ {
		a := 2 * k
		w.x[a] = 1 + 2*float64(k%200)
		w.y[a] = 5 + 0.9*float64(k/200)
		w.x[a+1] = w.x[a] + 2*p.RadiusLoose + 0.9*p.CaptureGap
		w.y[a+1] = w.y[a]
		// Pairs just outside the gap, further up the field.
		c := 2*pairs + 2*k
		w.x[c] = w.x[a]
		w.y[c] = w.y[a] + 100
		w.x[c+1] = w.x[c] + 2*p.RadiusLoose + 1.01*p.CaptureGap
		w.y[c+1] = w.y[c]
	}
	done := make([]bool, pairs)
	total, formed := 0.0, 0
	for formed < pairs && w.step < 1_000_000 {
		w.Advance(1)
		if int(w.counters.BondsFormed) == formed {
			continue
		}
		for k := 0; k < pairs; k++ {
			if !done[k] && w.nb[2*k] == 1 {
				done[k] = true
				total += w.Time()
				formed++
			}
		}
	}
	rate := p.OnRate * p.Ions
	want := p.Dt / (1 - math.Exp(-rate*p.Dt))
	got := total / float64(formed)
	tol := 4 / math.Sqrt(pairs)
	t.Logf("mean time to bond %.5f s, expected %.5f s (1/(OnRate Ions) = %.5f), ratio %.4f, tolerance ±%.3f", got, want, 1/rate, got/want, tol)
	if formed != pairs || math.Abs(got/want-1) > tol {
		t.Errorf("formation: %d of %d pairs bonded, mean time %.5f s, want %.5f", formed, pairs, got, want)
	}
	for k := 0; k < pairs; k++ {
		if c := 2*pairs + 2*k; w.nb[c] != 0 || w.nb[c+1] != 0 {
			t.Fatalf("pair %d bonded outside the capture gap", k)
		}
	}
	if w.counters.Recruited != 2*pairs {
		t.Errorf("Recruited = %d, want %d", w.counters.Recruited, 2*pairs)
	}
}
