package scene

import (
	"fmt"
	"math"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// Mode is what the colour of a bonded blob stands for.
type Mode int

// Colour modes.
const (
	ModeOrigin Mode = iota // founder A, founder B or bath polymer
	ModeState              // tight or loose packing
	ModeAge                // time since the blob joined a gel
	ModeFamily             // family of the gel that holds the blob
)

// ModeNames are the command-line names of the modes, in order.
var ModeNames = []string{"origin", "state", "age", "family"}

// ModeLabels are the names on the control.
var ModeLabels = []string{"Origin of polymer", "Packing state", "Age since joining", "Gel family"}

// ParseMode returns the mode with a command-line name.
func ParseMode(name string) (Mode, error) {
	for i, n := range ModeNames {
		if n == name {
			return Mode(i), nil
		}
	}
	return ModeOrigin, fmt.Errorf("colour mode %q is not origin, state, age or family", name)
}

// FamilyUntracked marks a body the lineage tracker has not observed yet.
const FamilyUntracked = -1

// Colours of the field, the same as the chamber window's.
var (
	FieldCentre = Hex(0x204750)
	FieldEdge   = Hex(0x091d24)

	// Family A, family B and later nuclei keep the chamber's colours. A mixed
	// gel is left out of the family comparison, so it is a grey, and a body
	// the tracker has not seen yet is a second, darker grey.
	colFamilyA   = Hex(0x78e2ca)
	colFamilyB   = Hex(0xffba81)
	colFamilyNew = Hex(0xcbcaf6)
	colMixed     = Hex(0x9fb0b2)
	colUntracked = Hex(0x7f979b)

	colBath  = Hex(0x7f979b) // bath polymer inside a gel: recessive beside founder material
	colSpeck = Hex(0xa6e2d6) // an unbound blob
	colTight = Hex(0xf2d76b)
	colLoose = Hex(0x5fa8e6)

	colBond    = Hex(0xeafff7)
	colBondHot = Hex(0xff7d5c)
	colFlow    = Hex(0x86b9ae)
	colWall    = Hex(0x9ccfc3)
	colSelect  = Hex(0xf8fff8)
	colPlate   = Hex(0x092229)
	colInk     = Hex(0xdef5ec)
)

// FamilyColour returns the colour of a gel family. Any value that is not one
// of the lineage families is drawn as untracked.
func FamilyColour(family int) RGB {
	switch family {
	case lineage.FamilyA:
		return colFamilyA
	case lineage.FamilyB:
		return colFamilyB
	case lineage.FamilyNew:
		return colFamilyNew
	case lineage.FamilyMixed:
		return colMixed
	}
	return colUntracked
}

// FamilyName is the name of a gel family in readouts and keys.
func FamilyName(family int) string {
	switch family {
	case lineage.FamilyA:
		return "Family A"
	case lineage.FamilyB:
		return "Family B"
	case lineage.FamilyNew:
		return "New nucleus"
	case lineage.FamilyMixed:
		return "Mixed"
	}
	return "Not yet observed"
}

// OriginColour returns the colour of a blob by where its polymer came from.
func OriginColour(origin int8) RGB {
	switch origin {
	case network.OriginA:
		return colFamilyA
	case network.OriginB:
		return colFamilyB
	}
	return colBath
}

// StateColour returns the colour of a tight or a loose blob.
func StateColour(tight bool) RGB {
	if tight {
		return colTight
	}
	return colLoose
}

// Mix blends two colours in sRGB: a at t = 0, b at t = 1.
func Mix(a, b RGB, t float64) RGB {
	t = clamp01(t)
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return RGB{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B)}
}

// ageStops is a single-hue ramp (OKLCH hue 92°) from a dim amber that still
// clears the field at 2:1 to a pale yellow. Lightness rises in equal steps,
// so the oldest material is the brightest thing in the gel.
var ageStops = [...]RGB{Hex(0x73622d), Hex(0x9c8437), Hex(0xc7a841), Hex(0xeccb61), Hex(0xffeeb5)}

// AgeColour returns the colour for an age fraction: 0 joined just now, 1 has
// been in a gel since the start of the run.
func AgeColour(fraction float64) RGB {
	f := clamp01(fraction) * float64(len(ageStops)-1)
	i := min(int(f), len(ageStops)-2)
	return Mix(ageStops[i], ageStops[i+1], f-float64(i))
}

// AgeFraction is the share of the run a blob has spent in its gel: 1 for a
// blob that joined at time zero, 0 for one that joined now. ok is false for a
// blob that holds no bond.
func AgeFraction(joined, now float64) (fraction float64, ok bool) {
	if joined < 0 {
		return 0, false
	}
	if now <= 0 || joined <= 0 {
		return 1, true
	}
	return clamp01((now - joined) / now), true
}

// AgeBuckets is the number of colour steps the age ramp is drawn with.
const AgeBuckets = 24

// TensionLevels is the number of steps the tension display is drawn with.
const TensionLevels = 5

// TensionLevel sorts a bond tension into a step: 0 for a slack or compressed
// bond, TensionLevels-1 at or above the scale.
func TensionLevel(tension, scale float64) int {
	if scale <= 0 || !(tension > 0) {
		return 0
	}
	return min(int(tension/scale*float64(TensionLevels-1)+0.5), TensionLevels-1)
}

// TensionPaint returns the stroke and the width, in hairlines, of a bond at a
// tension step: pale and thin when slack, warm and thicker near the scale.
func TensionPaint(level int) (Paint, float64) {
	t := float64(min(max(level, 0), TensionLevels-1)) / float64(TensionLevels-1)
	return Paint{Mix(colBond, colBondHot, t), 0.62 + 0.38*t}, 1 + 1.4*t
}

// Luminance is the relative luminance of a colour (WCAG 2).
func Luminance(c RGB) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

func clamp01(v float64) float64 {
	if !(v > 0) {
		return 0
	}
	return math.Min(v, 1)
}
