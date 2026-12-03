package netui

import (
	"strconv"
	"strings"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/analysis"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// Dash stands for a value that does not exist.
const Dash = "—"

// Fixed formats a number with a set number of decimals.
func Fixed(v float64, digits int) string { return strconv.FormatFloat(v, 'f', digits, 64) }

// Percent formats a fraction as a percentage, or a dash.
func Percent(fraction float64, ok bool) string {
	if !ok {
		return Dash
	}
	return Fixed(100*fraction, 1) + "%"
}

// Signed formats a difference with its sign and a true minus, or a dash.
func Signed(v float64, ok bool) string {
	if !ok {
		return Dash
	}
	s := Fixed(v, 3)
	switch {
	case strings.HasPrefix(s, "-"):
		return "−" + s[1:]
	case v > 0:
		return "+" + s
	}
	return s
}

// Count formats a count, or a dash when it is not known.
func Count(n int, ok bool) string {
	if !ok {
		return Dash
	}
	return strconv.Itoa(n)
}

// SpeedText says how fast the model runs, for the transport bar.
func SpeedText(st Status) string {
	switch {
	case !st.Live:
		return "Fixed state"
	case st.Paused:
		return "Paused"
	case !st.HasSpeed:
		return "Measuring speed"
	}
	return Fixed(st.Achieved, achievedDigits(st.Achieved)) + " × real time"
}

func achievedDigits(v float64) int {
	if v < 10 {
		return 2
	}
	return 1
}

// CostText is the wall-clock time of one time step, or a dash.
func CostText(st Status) string {
	if !st.HasCost {
		return Dash
	}
	return Fixed(float64(st.StepCost.Microseconds())/1000, 2) + " ms per step"
}

// AncestryText writes a chain of gel IDs. A long chain keeps its first ID
// and its last four.
func AncestryText(ids []int) string {
	if len(ids) == 0 {
		return Dash
	}
	const tail = 4
	parts := make([]string, 0, tail+2)
	for i, id := range ids {
		if len(ids) > tail+2 && i >= 1 && i < len(ids)-tail {
			if i == 1 {
				parts = append(parts, "…")
			}
			continue
		}
		parts = append(parts, "#"+strconv.Itoa(id))
	}
	return strings.Join(parts, " → ")
}

// FollowSelection keeps a selection on its lineage across observations. It
// returns id when that gel is among the gels. When the gel is gone it returns
// its largest child, the product of a split or a merger. ok is false when
// neither exists.
func FollowSelection(gels []lineage.Gel, id int) (next int, ok bool) {
	best := -1
	for i := range gels {
		if gels[i].ID == id {
			return id, true
		}
		for _, parent := range gels[i].Parents {
			if parent == id && (best < 0 || len(gels[i].Blobs) > len(gels[best].Blobs)) {
				best = i
			}
		}
	}
	if best < 0 {
		return id, false
	}
	return gels[best].ID, true
}

// FindGel returns the gel with an ID.
func FindGel(gels []lineage.Gel, id int) (lineage.Gel, bool) {
	for i := range gels {
		if gels[i].ID == id {
			return gels[i], true
		}
	}
	return lineage.Gel{}, false
}

// GelOption is the entry of a gel in the selection list.
func GelOption(g lineage.Gel) string {
	return "#" + strconv.Itoa(g.ID) + " · " + scene.FamilyName(g.Family) + " · " + strconv.Itoa(len(g.Blobs)) + " blobs"
}

// FounderShare is the fraction of a gel's blobs that are founder blobs, of
// either origin, and false for a gel without blobs.
func FounderShare(g lineage.Gel) (float64, bool) {
	if len(g.Blobs) == 0 {
		return 0, false
	}
	return float64(g.Founder[0]+g.Founder[1]) / float64(len(g.Blobs)), true
}

// AgeBins is the number of bars in the histogram of blob ages.
const AgeBins = 12

// AgeHistogram counts the blobs of a gel by the share of the run they have
// spent bonded: the first bin holds the blobs that joined last, the final
// bin those that have been in a gel since the start. counted is the number
// of blobs that entered.
func AgeHistogram(g lineage.Gel, s *network.Snapshot) (bins [AgeBins]int, counted int) {
	for _, i := range g.Blobs {
		if i < 0 || int(i) >= len(s.Blobs) {
			continue
		}
		f, ok := scene.AgeFraction(s.Blobs[i].Joined, s.Time)
		if !ok {
			continue
		}
		bins[min(int(f*AgeBins), AgeBins-1)]++
		counted++
	}
	return bins, counted
}

// GelReadout is the text about the selected gel.
type GelReadout struct {
	Title      string
	Ancestry   string
	Family     string
	Generation string
	Blobs      string
	Tight      string
	Founder    string
	Eligible   string
}

// NoGel is the readout without a selection.
var NoGel = GelReadout{Title: "No gel selected. Click a gel body or choose one from the list.",
	Ancestry: Dash, Family: Dash, Generation: Dash, Blobs: Dash, Tight: Dash, Founder: Dash, Eligible: Dash}

// ReadGel describes a gel. live is false for a gel that no longer exists,
// whose record is the last one the tracker holds.
func ReadGel(g lineage.Gel, live bool, ancestry []int) GelReadout {
	r := GelReadout{
		Title:      "Gel #" + strconv.Itoa(g.ID),
		Ancestry:   AncestryText(ancestry),
		Family:     scene.FamilyName(g.Family),
		Generation: strconv.Itoa(g.Generation),
		Blobs:      strconv.Itoa(len(g.Blobs)),
		Tight:      Percent(g.Tight, len(g.Blobs) > 0),
		Eligible:   "not eligible: needs family A or B, two splits and at most 10% founder blobs",
	}
	if !live {
		r.Title += " · no longer exists, last record"
	}
	share, ok := FounderShare(g)
	r.Founder = Percent(share, ok)
	if ok {
		r.Founder += " (A " + strconv.Itoa(g.Founder[0]) + ", B " + strconv.Itoa(g.Founder[1]) + ")"
	}
	if analysis.Eligible(g) {
		r.Eligible = "eligible for the family comparison"
	}
	return r
}

// ContrastText describes the latest family comparison.
func ContrastText(o Observed) (value, sample string) {
	if len(o.History) == 0 {
		return Dash, "No observation yet."
	}
	c := o.History[len(o.History)-1].Contrast
	sample = "Eligible gels: A " + strconv.Itoa(c.EligibleA) + ", B " + strconv.Itoa(c.EligibleB) + "."
	if !c.OK {
		sample += " The comparison needs at least one of each."
	}
	return Signed(c.Value, c.OK), sample
}

// Orientation is the sign of the founders' initial difference, A − B: the
// direction in which the family contrast is expected. It is 0 when the
// founders are tied or were not measured.
func Orientation(o Observed) int {
	switch d := o.Founder[0] - o.Founder[1]; {
	case !o.HasFounder:
		return 0
	case d > 0:
		return 1
	case d < 0:
		return -1
	}
	return 0
}

// FounderText describes the packing of the two founders at the start.
func FounderText(o Observed) string {
	if !o.HasFounder {
		return "Founder packing at the start: " + Dash
	}
	text := "Founder packing at the start: A " + Percent(o.Founder[0], true) + ", B " + Percent(o.Founder[1], true) + " tight"
	if Orientation(o) == 0 {
		text += " (tied)"
	}
	return text
}

// ContrastRuns returns the stretches of consecutive observations at which
// the family comparison exists, as index ranges [from, to). The chart leaves
// a gap between them.
func ContrastRuns(history []ContrastPoint) [][2]int {
	var runs [][2]int
	start := -1
	for i, p := range history {
		switch {
		case p.Contrast.OK && start < 0:
			start = i
		case !p.Contrast.OK && start >= 0:
			runs = append(runs, [2]int{start, i})
			start = -1
		}
	}
	if start >= 0 {
		runs = append(runs, [2]int{start, len(history)})
	}
	return runs
}

// ChartSpan is the length of the chart's time axis in seconds for a run that
// has reached the given time: at least a minute, then the next round value.
func ChartSpan(time float64) float64 {
	span := 60.0
	for _, step := range []float64{120, 300, 600, 1200, 1800, 3600} {
		if time > span {
			span = step
		}
	}
	for time > span {
		span *= 2
	}
	return span
}
