// Package network is a two-dimensional Brownian-dynamics model of microgels as
// bonded networks of polymer blobs. Protocol: iterations/plan-gel-network.md.
//
// Units: micrometres, seconds, piconewtons. Energy is pN·µm, so kT at 298.15 K
// is about 0.004116 pN·µm and the viscosity of water is about 0.00089 pN·s/µm².
//
// This file is the frozen contract shared by the engine, the lineage and
// analysis code, the headless command and the window. Request changes through
// the coordinator instead of editing it.
package network

// Boltzmann is the Boltzmann constant in pN·µm/K.
const Boltzmann = 1.380649e-5

// Origin labels where a blob's polymer came from.
const (
	OriginBath int8 = -1
	OriginA    int8 = 0
	OriginB    int8 = 1
)

// Params are the inputs of a run. Every field marked "assumed" has no
// measurement for a natural microgel and is reported as an assumption.
type Params struct {
	// Field. Periodic along x (the flow direction), reflecting walls at y = 0 and y = Height.
	Width  float64 `json:"width_um"`
	Height float64 `json:"height_um"`

	// Matter.
	Blobs        int     `json:"blobs"`           // total polymer blobs, founders included (assumed)
	FounderBlobs int     `json:"founder_blobs"`   // blobs in each of the two founder gels (assumed)
	RadiusTight  float64 `json:"radius_tight_um"` // radius of a tight blob (assumed)
	RadiusLoose  float64 `json:"radius_loose_um"` // radius of a loose or unbound blob (assumed)
	Valence      int     `json:"valence"`         // most bonds one blob can hold (assumed)

	// Water. Temperature and viscosity are physical values.
	Temperature float64 `json:"temperature_k"`
	Viscosity   float64 `json:"viscosity_pn_s_um2"`
	Ions        float64 `json:"ions"`         // relative bridging-ion availability, 0 to 1
	ShearRate   float64 `json:"shear_rate_s"` // du_x/dy in 1/s; u_x = ShearRate * (y - Height/2)

	// Bonds (all assumed).
	BondStiffness      float64 `json:"bond_stiffness_pn_um"`      // harmonic bond, rest length = sum of the two radii
	RepulsionStiffness float64 `json:"repulsion_stiffness_pn_um"` // harmonic repulsion on overlap
	CaptureGap         float64 `json:"capture_gap_um"`            // surface gap within which a bond can form
	OnRate             float64 `json:"on_rate_s"`                 // bond formation rate per eligible pair at Ions = 1
	OffRate            float64 `json:"off_rate_s"`                // rupture rate at zero tension and Ions = 1
	OffRateNoIons      float64 `json:"off_rate_no_ions_s"`        // extra rupture rate at Ions = 0, scaled by (1 - Ions)^3
	RuptureForce       float64 `json:"rupture_force_pn"`          // Bell force scale: rate multiplies by exp(tension / RuptureForce)
	TightStrength      float64 `json:"tight_strength"`            // multiplier on RuptureForce for a bond between two tight blobs; 1 = none

	// Recruitment rule (hypothesis under test).
	Feedback      float64 `json:"feedback"`       // 0 = passive recruitment
	Cooperativity int     `json:"cooperativity"`  // exponent n of the response, 1, 2, 4 or 8
	SenseRange    float64 `json:"sense_range_um"` // centre distance within which bonded blobs are sensed

	// Preparation.
	Founders int    `json:"founders"` // 0: founder A 80% tight, B 20% tight. 1: both drawn from the bath preference
	Seed     uint64 `json:"seed"`

	// Integration.
	Dt float64 `json:"dt_s"`
}

// Conditions are the inputs that may change during a run.
type Conditions struct {
	Ions      float64 `json:"ions"`
	ShearRate float64 `json:"shear_rate_s"`
	Feedback  float64 `json:"feedback"`
}

// Blob is the recorded state of one polymer blob.
type Blob struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Tight  bool    `json:"tight"`
	Origin int8    `json:"origin"`
	// Joined is the time in seconds at which the blob formed its first bond
	// after last being unbound, or -1 while it holds no bond.
	Joined float64 `json:"joined"`
	Bonds  int8    `json:"bonds"` // number of bonds held now
}

// Bond joins blobs A and B (indices into Snapshot.Blobs, A < B).
// Tension is positive when the bond is stretched, in pN.
type Bond struct {
	A       int32   `json:"a"`
	B       int32   `json:"b"`
	Tension float64 `json:"tension_pn"`
}

// Counters accumulate over a run.
type Counters struct {
	BondsFormed    int64 `json:"bonds_formed"`
	BondsRuptured  int64 `json:"bonds_ruptured"`
	Recruited      int64 `json:"recruited"` // unbound blobs that formed a first bond
	RecruitedTight int64 `json:"recruited_tight"`
	Released       int64 `json:"released"` // blobs that lost their last bond
}

// Snapshot is a self-contained copy of the state at one time. Blob indices are
// stable for the whole run: blob i is the same parcel of polymer in every snapshot.
type Snapshot struct {
	Step       int64      `json:"step"`
	Time       float64    `json:"time_s"`
	Width      float64    `json:"width_um"`
	Height     float64    `json:"height_um"`
	Conditions Conditions `json:"conditions"`
	Blobs      []Blob     `json:"blobs"`
	Bonds      []Bond     `json:"bonds"`
	Counters   Counters   `json:"counters"`
}

// BathPreference is the probability that passively recruited polymer is tight,
// the same expression as the chamber model: 0.30 + 0.30 * ions.
func BathPreference(ions float64) float64 { return 0.30 + 0.30*ions }

// Response is the cooperative response H(q) = q^n / (q^n + (1-q)^n).
func Response(q float64, n int) float64 {
	a, b := 1.0, 1.0
	for i := 0; i < n; i++ {
		a *= q
		b *= 1 - q
	}
	if a+b == 0 {
		return 0.5
	}
	return a / (a + b)
}

// TightProbability is the probability that a blob recruited beside bonded
// blobs of tight fraction q becomes tight. With no bonded blob in range (hasNeighbours
// false) the bath preference applies alone.
func TightProbability(feedback float64, n int, ions, q float64, hasNeighbours bool) float64 {
	b := BathPreference(ions)
	if !hasNeighbours {
		return b
	}
	return (1-feedback)*b + feedback*Response(q, n)
}
