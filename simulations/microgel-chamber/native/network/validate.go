package network

import (
	"fmt"
	"math"
)

// StabilityLimit bounds Dt * S / drag, where S = Valence * BondStiffness +
// 6 * RepulsionStiffness is the largest total stiffness attached to one blob
// (every bond slot filled and six touching neighbours in the plane) and drag
// is the Stokes drag of the smaller blob.
//
// The relaxation rates of the network are the eigenvalues of drag⁻¹·K. By
// Gershgorin's bound the largest is at most 2·S/drag. Explicit Euler diverges
// when Dt times that rate exceeds 2, and with Brownian forcing the stationary
// variance of a mode is inflated by 1/(1 - Dt·rate/2), which is unbounded at
// the same point. Keeping Dt·S/drag at or below 0.5 keeps Dt·rate at or below
// 1 for every mode: no mode overshoots, and the variance of the stiffest
// conceivable mode is at most doubled. Typical modes are far slower.
const StabilityLimit = 0.5

// MaxStableDt is the largest time step validate accepts by the stability
// criterion: StabilityLimit * drag(smaller radius) / (Valence * BondStiffness
// + 6 * RepulsionStiffness).
func MaxStableDt(p Params) float64 {
	rmin := math.Min(p.RadiusLoose, p.RadiusTight)
	stiff := float64(p.Valence)*p.BondStiffness + 6*p.RepulsionStiffness
	return StabilityLimit * drag(p.Viscosity, rmin) / stiff
}

// founderRings is the number of hexagonal rings around the centre blob needed
// to hold n blobs: the smallest k with 1 + 3k(k+1) >= n.
func founderRings(n int) int {
	k := 0
	for 1+3*k*(k+1) < n {
		k++
	}
	return k
}

func finite(name string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("network: %s must be a finite number, got %v", name, v)
	}
	return nil
}

func positive(name string, v float64) error {
	if err := finite(name, v); err != nil {
		return err
	}
	if v <= 0 {
		return fmt.Errorf("network: %s must be positive, got %v", name, v)
	}
	return nil
}

func nonNegative(name string, v float64) error {
	if err := finite(name, v); err != nil {
		return err
	}
	if v < 0 {
		return fmt.Errorf("network: %s must not be negative, got %v", name, v)
	}
	return nil
}

func unitInterval(name string, v float64) error {
	if err := finite(name, v); err != nil {
		return err
	}
	if v < 0 || v > 1 {
		return fmt.Errorf("network: %s must lie in [0, 1], got %v", name, v)
	}
	return nil
}

// validateConditions checks the inputs that may change during a run.
func validateConditions(c Conditions) error {
	if err := unitInterval("Ions", c.Ions); err != nil {
		return err
	}
	if err := nonNegative("ShearRate", c.ShearRate); err != nil {
		return err
	}
	return unitInterval("Feedback", c.Feedback)
}

// validate checks every input of a run.
func validate(p Params) error {
	for _, c := range []struct {
		name string
		v    float64
	}{
		{"Width", p.Width}, {"Height", p.Height},
		{"RadiusTight", p.RadiusTight}, {"RadiusLoose", p.RadiusLoose},
		{"Temperature", p.Temperature}, {"Viscosity", p.Viscosity},
		{"BondStiffness", p.BondStiffness}, {"RepulsionStiffness", p.RepulsionStiffness},
		{"RuptureForce", p.RuptureForce}, {"SenseRange", p.SenseRange}, {"Dt", p.Dt},
	} {
		if err := positive(c.name, c.v); err != nil {
			return err
		}
	}
	for _, c := range []struct {
		name string
		v    float64
	}{
		{"CaptureGap", p.CaptureGap}, {"OnRate", p.OnRate},
		{"OffRate", p.OffRate}, {"OffRateNoIons", p.OffRateNoIons},
	} {
		if err := nonNegative(c.name, c.v); err != nil {
			return err
		}
	}
	if err := validateConditions(Conditions{Ions: p.Ions, ShearRate: p.ShearRate, Feedback: p.Feedback}); err != nil {
		return err
	}
	if err := finite("TightStrength", p.TightStrength); err != nil {
		return err
	}
	if p.TightStrength < 1 {
		return fmt.Errorf("network: TightStrength must be at least 1, got %v", p.TightStrength)
	}
	switch p.Cooperativity {
	case 1, 2, 4, 8:
	default:
		return fmt.Errorf("network: Cooperativity must be 1, 2, 4 or 8, got %d", p.Cooperativity)
	}
	if p.Founders != 0 && p.Founders != 1 {
		return fmt.Errorf("network: Founders must be 0 (contrasting) or 1 (from the bath), got %d", p.Founders)
	}
	if p.Valence < 1 || p.Valence > 8 {
		return fmt.Errorf("network: Valence must lie in 1 to 8, got %d", p.Valence)
	}
	if p.FounderBlobs < 2 {
		return fmt.Errorf("network: FounderBlobs must be at least 2 so that a founder holds a bond, got %d", p.FounderBlobs)
	}
	if p.FounderBlobs > 2 && p.Valence < 2 {
		return fmt.Errorf("network: Valence 1 cannot connect a founder of %d blobs", p.FounderBlobs)
	}
	if p.Blobs < 2*p.FounderBlobs {
		return fmt.Errorf("network: Blobs (%d) must be at least 2 * FounderBlobs (%d)", p.Blobs, 2*p.FounderBlobs)
	}
	if p.Blobs > math.MaxInt32/8 {
		return fmt.Errorf("network: Blobs must not exceed %d, got %d", math.MaxInt32/8, p.Blobs)
	}

	rmax := math.Max(p.RadiusLoose, p.RadiusTight)
	rmin := math.Min(p.RadiusLoose, p.RadiusTight)
	rc := reach(p)
	if p.Width < 3*rc {
		return fmt.Errorf("network: Width (%v) must be at least three interaction distances (3 * %v) for the periodic images to stay apart", p.Width, rc)
	}
	if p.Height < 2*rmax {
		return fmt.Errorf("network: Height (%v) must be at least one blob diameter (%v)", p.Height, 2*rmax)
	}
	if p.SenseRange < rc {
		return fmt.Errorf("network: SenseRange (%v) must cover the capture distance 2 * radius + CaptureGap (%v), or a recruit could not sense the blob it bonds to", p.SenseRange, rc)
	}
	if p.SenseRange > p.Width/2 {
		return fmt.Errorf("network: SenseRange (%v) must not exceed half the Width (%v)", p.SenseRange, p.Width/2)
	}

	// Founders are laid out on hexagonal rings of spacing 2 * rmax around
	// (Width/4, Height/4) and (3 Width/4, 3 Height/4).
	extent := float64(founderRings(p.FounderBlobs))*2*rmax + rmax
	if extent > p.Height/4 || 2*extent+rc > p.Width/2 {
		return fmt.Errorf("network: two founder gels of %d blobs (radius about %.3g µm each) do not fit in a %v x %v field", p.FounderBlobs, extent, p.Width, p.Height)
	}

	// Time step: stiffness against drag, and the Brownian step against size.
	dragMin := drag(p.Viscosity, rmin)
	if limit := MaxStableDt(p); !(p.Dt <= limit) {
		return fmt.Errorf("network: time step unstable: Dt * (Valence*BondStiffness + 6*RepulsionStiffness) / drag = %.3g exceeds %.2g; use Dt <= %.3g s or softer springs", p.Dt*StabilityLimit/limit, StabilityLimit, limit)
	}
	kT := Boltzmann * p.Temperature
	if jump := math.Sqrt(2 * kT / dragMin * p.Dt); !(jump <= rmin) {
		return fmt.Errorf("network: time step too coarse: the rms Brownian step %.3g µm exceeds the smaller blob radius %v µm; use Dt <= %.3g s", jump, rmin, rmin*rmin*dragMin/(2*kT))
	}
	return nil
}
