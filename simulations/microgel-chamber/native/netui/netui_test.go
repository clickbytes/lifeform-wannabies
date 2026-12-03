package netui

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/analysis"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

func TestSpeedIndex(t *testing.T) {
	for i, v := range Speeds {
		if SpeedIndex(v) != i {
			t.Errorf("SpeedIndex(%g) = %d", v, SpeedIndex(v))
		}
	}
	if SpeedIndex(0.01) != 0 || SpeedIndex(1000) != len(Speeds)-1 || SpeedIndex(3) < 2 {
		t.Error("nearest choice")
	}
	if len(Speeds) != len(SpeedLabels) || Speeds[DefaultSpeed] != 1 || Speeds[0] != 0.25 || Speeds[len(Speeds)-1] != 16 {
		t.Error("speed table")
	}
}

func TestSchedulerFollowsRealTime(t *testing.T) {
	s := Scheduler{Dt: 0.001, Budget: time.Hour}
	s.Record(1, time.Microsecond)
	// With ample budget, 16 ms at speed 1 owes 16 steps of 1 ms.
	total := 0
	for range 100 {
		total += s.Plan(1, 16*time.Millisecond)
	}
	if total < 1590 || total > 1610 {
		t.Errorf("1.6 s at speed 1 should be about 1600 steps, got %d", total)
	}
	s = Scheduler{Dt: 0.001, Budget: time.Hour}
	s.Record(1, time.Microsecond)
	total = 0
	for range 100 {
		total += s.Plan(0.25, 16*time.Millisecond)
	}
	if total < 390 || total > 410 {
		t.Errorf("speed 0.25: %d steps", total)
	}
}

func TestSchedulerRespectsBudget(t *testing.T) {
	s := Scheduler{Dt: 0.001, Budget: 8 * time.Millisecond}
	if got := s.Plan(16, 100*time.Millisecond); got != 1 {
		t.Errorf("before any measurement one step per slice, got %d", got)
	}
	s.Record(1, time.Millisecond) // 1 ms per step: 8 steps fit
	if s.Limit() != 8 {
		t.Errorf("limit %d", s.Limit())
	}
	if got := s.Plan(16, 100*time.Millisecond); got != 8 {
		t.Errorf("a model that cannot keep up should be capped at its budget, got %d", got)
	}
	// What did not fit is given up, not saved for a burst.
	if got := s.Plan(16, 0); got != 0 {
		t.Errorf("no time passed, got %d steps", got)
	}
	if s.Plan(0, time.Second) != 0 {
		t.Error("speed 0 should not step")
	}
	s.Rest()
	if c, ok := s.Cost(); !ok || c <= 0 {
		t.Error("cost")
	}
}

func TestSpeedMeter(t *testing.T) {
	var m SpeedMeter
	t0 := time.Unix(1000, 0)
	if _, ok := m.Speed(); ok {
		t.Error("no speed from no samples")
	}
	m.Add(t0, 0)
	m.Add(t0.Add(50*time.Millisecond), 0.1)
	if _, ok := m.Speed(); ok {
		t.Error("the samples span too little time")
	}
	for k := 1; k <= 30; k++ {
		m.Add(t0.Add(time.Duration(k)*100*time.Millisecond), 0.38*float64(k)*0.1)
	}
	v, ok := m.Speed()
	if !ok || v < 0.37 || v > 0.39 {
		t.Errorf("speed %g %v", v, ok)
	}
	m.Reset()
	if _, ok := m.Speed(); ok {
		t.Error("reset")
	}
}

func TestSpeedText(t *testing.T) {
	cases := []struct {
		st   Status
		want string
	}{
		{Status{}, "Fixed state"},
		{Status{Live: true, Paused: true}, "Paused"},
		{Status{Live: true}, "Measuring speed"},
		{Status{Live: true, HasSpeed: true, Achieved: 3.8}, "3.80 × real time"},
		{Status{Live: true, HasSpeed: true, Achieved: 15.94}, "15.9 × real time"},
	}
	for _, c := range cases {
		if got := SpeedText(c.st); got != c.want {
			t.Errorf("SpeedText(%+v) = %q, want %q", c.st, got, c.want)
		}
	}
	if CostText(Status{}) != Dash || !strings.Contains(CostText(Status{HasCost: true, StepCost: 1500 * time.Microsecond}), "1.50 ms") {
		t.Error("CostText")
	}
}

func TestFormatting(t *testing.T) {
	if Percent(0.1234, true) != "12.3%" || Percent(1, false) != Dash {
		t.Error("Percent")
	}
	if Signed(0.2, true) != "+0.200" || Signed(-0.05, true) != "−0.050" || Signed(0, true) != "0.000" || Signed(1, false) != Dash {
		t.Errorf("Signed: %q %q %q", Signed(0.2, true), Signed(-0.05, true), Signed(0, true))
	}
	if Count(3, true) != "3" || Count(3, false) != Dash {
		t.Error("Count")
	}
}

func TestAncestryText(t *testing.T) {
	if AncestryText(nil) != Dash || AncestryText([]int{4}) != "#4" || AncestryText([]int{1, 2, 3}) != "#1 → #2 → #3" {
		t.Error("short chains")
	}
	long := AncestryText([]int{1, 2, 3, 4, 5, 6, 7, 8})
	if long != "#1 → … → #5 → #6 → #7 → #8" {
		t.Errorf("long chain %q", long)
	}
}

func TestFollowSelection(t *testing.T) {
	gels := []lineage.Gel{
		{ID: 5, Parents: []int{2}, Blobs: make([]int32, 10)},
		{ID: 6, Parents: []int{2}, Blobs: make([]int32, 30)},
		{ID: 7, Parents: []int{3}, Blobs: make([]int32, 12)},
	}
	if id, ok := FollowSelection(gels, 7); id != 7 || !ok {
		t.Error("a live gel stays selected")
	}
	if id, ok := FollowSelection(gels, 2); id != 6 || !ok {
		t.Errorf("after a split the larger child is followed, got %d %v", id, ok)
	}
	if _, ok := FollowSelection(gels, 99); ok {
		t.Error("a gel with no descendants is lost")
	}
	if g, ok := FindGel(gels, 6); !ok || g.ID != 6 {
		t.Error("FindGel")
	}
	if _, ok := FindGel(gels, 1); ok {
		t.Error("FindGel of a missing gel")
	}
}

func TestAgeHistogram(t *testing.T) {
	s := &network.Snapshot{Time: 100}
	g := lineage.Gel{}
	for i, joined := range []float64{0, 0, 50, 99, -1} {
		s.Blobs = append(s.Blobs, network.Blob{Joined: joined})
		g.Blobs = append(g.Blobs, int32(i))
	}
	g.Blobs = append(g.Blobs, 77) // out of range: skipped
	bins, counted := AgeHistogram(g, s)
	if counted != 4 {
		t.Fatalf("counted %d", counted)
	}
	if bins[AgeBins-1] != 2 || bins[0] != 1 || bins[AgeBins/2] != 1 {
		t.Errorf("bins %v", bins)
	}
}

func TestReadGel(t *testing.T) {
	g := lineage.Gel{ID: 4, Family: lineage.FamilyA, Generation: 2, Blobs: make([]int32, 40), Tight: 0.5, Founder: [2]int{2, 0}}
	r := ReadGel(g, true, []int{1, 4})
	if r.Title != "Gel #4" || r.Ancestry != "#1 → #4" || r.Blobs != "40" || r.Tight != "50.0%" || r.Founder != "5.0% (A 2, B 0)" {
		t.Errorf("%+v", r)
	}
	if got := !strings.Contains(r.Eligible, "not eligible"); got != analysis.Eligible(g) {
		t.Errorf("eligibility text %q disagrees with analysis.Eligible", r.Eligible)
	}
	empty := ReadGel(lineage.Gel{ID: 9}, false, nil)
	if empty.Founder != Dash || empty.Tight != Dash || empty.Ancestry != Dash || !strings.Contains(empty.Title, "no longer exists") {
		t.Errorf("%+v", empty)
	}
	if NoGel.Blobs != Dash {
		t.Error("NoGel")
	}
	if !strings.Contains(GelOption(g), "#4") {
		t.Error("GelOption")
	}
}

func TestContrastText(t *testing.T) {
	if v, s := ContrastText(Observed{}); v != Dash || !strings.Contains(s, "No observation") {
		t.Error("no history")
	}
	o := Observed{History: []ContrastPoint{{Time: 1, Contrast: analysis.Contrast{OK: true, Value: 0.21, EligibleA: 2, EligibleB: 3}}}}
	if v, s := ContrastText(o); v != "+0.210" || !strings.Contains(s, "A 2, B 3") {
		t.Errorf("%q %q", v, s)
	}
	o.History[0].Contrast.OK = false
	if v, s := ContrastText(o); v != Dash || !strings.Contains(s, "at least one of each") {
		t.Errorf("%q %q", v, s)
	}
}

func TestFounderText(t *testing.T) {
	if !strings.HasSuffix(FounderText(Observed{}), Dash) {
		t.Error("no founders")
	}
	o := Observed{HasFounder: true, Founder: [2]float64{0.8, 0.2}}
	if Orientation(o) != 1 || !strings.Contains(FounderText(o), "A 80.0%, B 20.0%") {
		t.Errorf("%q", FounderText(o))
	}
	o.Founder = [2]float64{0.3, 0.3}
	if Orientation(o) != 0 || !strings.Contains(FounderText(o), "tied") {
		t.Error("tied")
	}
	if Orientation(Observed{Founder: [2]float64{1, 0}}) != 0 {
		t.Error("unmeasured founders have no orientation")
	}
}

func TestContrastRunsLeaveGaps(t *testing.T) {
	pt := func(ok bool) ContrastPoint { return ContrastPoint{Contrast: analysis.Contrast{OK: ok}} }
	got := ContrastRuns([]ContrastPoint{pt(false), pt(true), pt(true), pt(false), pt(true)})
	if len(got) != 2 || got[0] != [2]int{1, 3} || got[1] != [2]int{4, 5} {
		t.Errorf("%v", got)
	}
	if len(ContrastRuns(nil)) != 0 {
		t.Error("empty")
	}
}

func TestChartSpan(t *testing.T) {
	for _, c := range []struct{ in, want float64 }{{0, 60}, {60, 60}, {61, 120}, {250, 300}, {301, 600}, {3601, 7200}} {
		if got := ChartSpan(c.in); got != c.want {
			t.Errorf("ChartSpan(%g) = %g, want %g", c.in, got, c.want)
		}
	}
}

func TestLayout(t *testing.T) {
	for _, size := range []image.Point{{1360, 860}, {1100, 700}, {1920, 1080}, {800, 500}} {
		l := ComputeLayout(size.X, size.Y, FieldAspect)
		parts := l.Parts()
		bounds := image.Rectangle{Max: l.Size}
		for name, r := range parts {
			if r.Empty() || !r.In(bounds) {
				t.Errorf("%v: %s %v outside %v", size, name, r, bounds)
			}
		}
		for a, ra := range parts {
			for b, rb := range parts {
				if a < b && ra.Overlaps(rb) {
					t.Errorf("%v: %s %v overlaps %s %v", size, a, ra, b, rb)
				}
			}
		}
		if got := float64(l.Field.Dx()) / float64(l.Field.Dy()); got < FieldAspect-0.02 || got > FieldAspect+0.02 {
			t.Errorf("%v: field aspect %.3f", size, got)
		}
	}
	// The minimum window still gives the field a usable size.
	if l := ComputeLayout(MinWidth, MinHeight, FieldAspect); l.Field.Dx() < 600 {
		t.Errorf("field %v at the minimum", l.Field)
	}
}

// At the smallest window the essential rows of the right column must fit
// without a scroll bar. The rows measured in the 1100 by 700 screenshot: the
// controls end 292 px below the top of their panel with the notes closed, and
// the readouts end 205 px below the top of theirs with the selected gel closed.
func TestRightColumnFitsAtTheMinimumSize(t *testing.T) {
	const controlsNeed, readoutsNeed = 300, 215
	for _, size := range []image.Point{{MinWidth, MinHeight}, {1360, 860}} {
		l := ComputeLayout(size.X, size.Y, FieldAspect)
		if l.Controls.Dy() < controlsNeed || l.Readouts.Dy() < readoutsNeed {
			t.Errorf("%v: controls %d px (need %d), readouts %d px (need %d)",
				size, l.Controls.Dy(), controlsNeed, l.Readouts.Dy(), readoutsNeed)
		}
	}
	// The long groups start closed in a short window and open in a tall one.
	if !compact(MinHeight) || compact(DefaultHeight) {
		t.Errorf("compact(%d) = %v, compact(%d) = %v", MinHeight, compact(MinHeight), DefaultHeight, compact(DefaultHeight))
	}
}

func TestChoice(t *testing.T) {
	labels, i := Feedback.Options(0.65)
	if i != 2 || len(labels) != 4 {
		t.Errorf("preset: %d %v", i, labels)
	}
	labels, i = Feedback.Options(0.5)
	if i != 4 || len(labels) != 5 || !strings.Contains(labels[4], "0.50") {
		t.Errorf("custom: %d %v", i, labels)
	}
	if Feedback.Pick(3, 0.1) != 0.85 || Feedback.Pick(4, 0.5) != 0.5 {
		t.Error("Pick")
	}
	if len(Exponent.Values) != 4 || Exponent.Values[3] != 8 {
		t.Error("exponents")
	}
}

func TestRestartNeedsAreDetected(t *testing.T) {
	p := network.DefaultParams()
	q := WithConditions(p, network.Conditions{Ions: 0.1, ShearRate: 9, Feedback: 0.35})
	if NeedsRestart(p, q) {
		t.Error("live controls must not ask for a restart")
	}
	if Conditions(q).ShearRate != 9 {
		t.Error("Conditions")
	}
	q.Seed++
	if !NeedsRestart(p, q) {
		t.Error("a new seed needs a restart")
	}
	q = p
	q.Cooperativity = 8
	if !NeedsRestart(p, q) {
		t.Error("a new exponent needs a restart")
	}
	if !strings.Contains(MeasuredNote(p), "298.15") {
		t.Error("measured note")
	}
}

func TestAssumedInputsAreAddressable(t *testing.T) {
	p := network.DefaultParams()
	seen := map[string]bool{}
	for _, in := range AssumedFloats {
		if seen[in.Flag] {
			t.Errorf("duplicate flag %s", in.Flag)
		}
		seen[in.Flag] = true
		*in.Field(&p) = 7.5
		if *in.Field(&p) != 7.5 {
			t.Errorf("%s", in.Flag)
		}
	}
	for _, in := range AssumedInts {
		*in.Field(&p) = 7
	}
	if p.Dt != 7.5 || p.Valence != 7 {
		t.Error("fields do not map to Params")
	}
}

func TestWrapText(t *testing.T) {
	measure := func(s string) float64 { return float64(len(s)) }
	got := WrapText("aaa bbb ccc dddd", 7, measure)
	if len(got) != 3 || got[0] != "aaa bbb" || got[2] != "dddd" {
		t.Errorf("%q", got)
	}
	if got := WrapText("longerthanline x", 4, measure); got[0] != "longerthanline" {
		t.Errorf("%q", got)
	}
}

func TestSceneOptionsUsesRunParameters(t *testing.T) {
	p := network.DefaultParams()
	o := SceneOptions(p, scene.ModeAge, true, 80, 1000, "n")
	if o.RadiusTight != p.RadiusTight || o.RadiusLoose != p.RadiusLoose || !o.ShowTension || o.Mode != scene.ModeAge {
		t.Errorf("%+v", o)
	}
	if !(o.Hairline > 0) || o.Hairline > 0.2 {
		t.Errorf("a hairline should be about one pixel: %g µm", o.Hairline)
	}
}

func TestStaticSimServesItsState(t *testing.T) {
	st := scene.Synthetic(3000, 900)
	sim := NewStatic(st.Snapshot, st.Gels, st.Ancestry)
	var front network.Snapshot
	if !sim.Sync(&front) || len(front.Blobs) != len(st.Snapshot.Blobs) {
		t.Fatal("the first sync should deliver the state")
	}
	if sim.Sync(&front) {
		t.Error("nothing changed since")
	}
	if s := sim.Status(); s.Live {
		t.Error("a fixed state is not live")
	}
	if got := sim.Ancestry(st.Gels[2].ID); len(got) == 0 {
		t.Error("ancestry of a synthetic gel")
	}
	if g, ok := sim.Gel(st.Gels[0].ID); !ok || g.ID != st.Gels[0].ID {
		t.Error("Gel")
	}
	if len(sim.Observed().Gels) != len(st.Gels) {
		t.Error("observed gels")
	}
}

func TestSimAdvancesAndStops(t *testing.T) {
	p := network.DefaultParams()
	p.Seed = 901
	p.Blobs = 300
	sim, err := NewSim(p, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer sim.Stop()
	sim.AdvanceTo(0.02)
	var front network.Snapshot
	if !sim.Sync(&front) || front.Time < 0.02 {
		t.Fatalf("time %g after AdvanceTo(0.02)", front.Time)
	}
	if err := sim.SetConditions(network.Conditions{Ions: 0.4, ShearRate: 2, Feedback: 0.35}); err != nil {
		t.Fatal(err)
	}
	if c := sim.Conditions(); c.Ions != 0.4 || c.Feedback != 0.35 {
		t.Errorf("conditions %+v", c)
	}
}

func TestBathGelsAreNeutralUnlessLiteral(t *testing.T) {
	p := network.DefaultParams()
	p.Seed, p.Blobs = 901, 300
	for _, literal := range []bool{false, true} {
		sim, err := NewSimRule(p, 1, literal)
		if err != nil {
			t.Fatal(err)
		}
		if got := sim.tracker.BathNeutral(); got == literal {
			t.Errorf("literal %v: tracker bath-neutral %v", literal, got)
		}
		if rule := sim.FamilyRule(); !strings.HasPrefix(rule, "Families: ") || strings.Contains(rule, "literal") != literal {
			t.Errorf("literal %v: rule line %q", literal, rule)
		}
	}
	sim, err := NewSim(p, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !sim.tracker.BathNeutral() {
		t.Error("NewSim must treat bath gels as neutral")
	}
	if NewStatic(network.Snapshot{}, nil, nil).FamilyRule() != "" {
		t.Error("a fixed state has no family rule line")
	}
}
