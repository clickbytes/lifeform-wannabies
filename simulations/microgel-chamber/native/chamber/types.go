// Package chamber is the native port of model.py: a dimensionless particle and
// tracer balance in a well-mixed bath with a 2D viewing field.
//
// This file is the frozen contract shared by every native package. JSON names
// equal the keys of the Python model's dictionaries, and field order follows
// the Python key order so the two exports can be compared side by side.
// Request changes through the coordinator instead of editing this file.
package chamber

const (
	// Steps is the number of steps in a run. A run records Steps+1 frames (0..Steps).
	Steps = 160
	// Total is the polymer in gels plus the soluble pool, in model units.
	Total = 100.0
	// Target is the illustrative excess a family contrast must reach.
	Target = 0.20
)

// Profiles names the chamber forcing profiles, indexed by Params.Profile.
var Profiles = []string{
	"Constant water",
	"Ion withdrawal",
	"Shear pulse",
	"Fixed solvent patches",
	"Reversed solvent patches",
}

// Params are the model inputs. Ions, Shear, Exchange and Feedback lie in [0, 1].
// Founders is 0 (contrasting 0.80 / 0.20) or 1 (both drawn from the same bath).
// Profile indexes Profiles. Seed lies in [0, 1000000]. Cooperativity is 1, 2, 4 or 8.
type Params struct {
	Ions          float64 `json:"ions"`
	Shear         float64 `json:"shear"`
	Exchange      float64 `json:"exchange"`
	Feedback      float64 `json:"feedback"`
	Founders      int     `json:"founders"`
	Profile       int     `json:"profile"`
	Seed          int     `json:"seed"`
	Cooperativity int     `json:"cooperativity"`
}

// DefaultParams returns model.py's DEFAULTS with the default recruitment exponent.
func DefaultParams() Params {
	return Params{Ions: 0.75, Shear: 0.65, Exchange: 0.65, Feedback: 0.85, Founders: 0, Profile: 0, Seed: 7, Cooperativity: 4}
}

// Particle is one tracked gel. Parent is nil for a nucleus.
type Particle struct {
	ID          int     `json:"id"`
	Family      int     `json:"family"`
	Parent      *int    `json:"parent"`
	Generation  int     `json:"generation"`
	Born        int     `json:"born"`
	Mass        float64 `json:"mass"`
	Tracer      float64 `json:"tracer"`
	Packing     float64 `json:"packing"`
	Passive     float64 `json:"passive"`
	CoreMass    float64 `json:"core_mass"`
	FastFounder float64 `json:"fast_founder"`
	FastPacking float64 `json:"fast_packing"`
	FounderQ    float64 `json:"founder_q"`
	Incoming    float64 `json:"incoming"`
	Water       float64 `json:"water"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	FreshMass   float64 `json:"fresh_mass"`
}

// Frame is the recorded state after one step. Contrast, Passive and Excess are
// nil when the two-family comparison is unavailable (Python None, JSON null).
// Particles is never nil: an empty field marshals as [].
type Frame struct {
	Step      int        `json:"step"`
	Free      float64    `json:"free"`
	Ions      float64    `json:"ions"`
	Shear     float64    `json:"shear"`
	Contrast  *float64   `json:"contrast"`
	Passive   *float64   `json:"passive"`
	Excess    *float64   `json:"excess"`
	EligibleA int        `json:"eligible_a"`
	EligibleB int        `json:"eligible_b"`
	Particles []Particle `json:"particles"`
}

// Event kinds.
const (
	Assembly    = "assembly"
	Dissolution = "dissolution"
	Split       = "split"
)

// Event is an assembly, dissolution or split. Children is set only for a split.
type Event struct {
	Step     int    `json:"step"`
	Kind     string `json:"kind"`
	ID       int    `json:"id"`
	Family   int    `json:"family"`
	Children []int  `json:"children,omitempty"`
}

// Summary holds the model's declared scalar outputs. An unavailable comparison
// reports Eligible 0 and zero placeholders, as in the Python model.
type Summary struct {
	Eligible          int     `json:"eligible"`
	QualifiedExcess   float64 `json:"qualified_excess"`
	QualifiedContrast float64 `json:"qualified_contrast"`
	PassiveReference  float64 `json:"passive_reference"`
	EligibleA         int     `json:"eligible_a"`
	EligibleB         int     `json:"eligible_b"`
	BoundFraction     float64 `json:"bound_fraction"`
	Splits            int     `json:"splits"`
}

// Result is a recorded run. FounderPacking entries are nil until that founder
// assembles. Frames and Events are never nil.
type Result struct {
	Summary        Summary     `json:"summary"`
	FounderPacking [2]*float64 `json:"founder_packing"`
	Frames         []Frame     `json:"frames"`
	Events         []Event     `json:"events"`
}

// Conditions are the four inputs that live mode may change between steps.
type Conditions struct {
	Ions     float64 `json:"ions"`
	Shear    float64 `json:"shear"`
	Exchange float64 `json:"exchange"`
	Feedback float64 `json:"feedback"`
}

// ScheduleEntry records a live change. The new conditions apply to every step
// after Step. A run with a non-empty schedule is exploratory: the Python
// reference takes one set of conditions per run and cannot replay it.
type ScheduleEntry struct {
	Step int `json:"step"`
	Conditions
}
