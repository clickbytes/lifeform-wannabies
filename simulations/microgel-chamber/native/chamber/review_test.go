package chamber_test

// Tests added by the independent review (worker A5).
//
// TestReviewNoFusedArithmeticOnARM64 demonstrates a defect and FAILS until the
// fused expressions are wrapped. The other tests pass: each closes a gap that a
// mutation of chamber.go showed the existing tests do not notice.

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

// The header of chamber.go promises that no product is fused into a following
// sum, so the results do not depend on the CPU. The Go specification allows a
// compiler to fuse x*y with a later addition or subtraction across statements
// (t := x*y; r := t + z); only an explicit float64(...) conversion forbids it.
// On arm64 (and with GOAMD64=v3) the compiler does so in Step and in powInt.
//
// In powInt the fusion breaks the error-free product: `hi = p + e` and
// `lo = e - (hi - p)` both recompute hi*x exactly, so the rounding error of p
// is counted twice. With the same operations emulated in Python, 38% (n=3),
// 44% (n=4) and 56% (n=8) of the powers are no longer correctly rounded, by up
// to 4 ulp. `GOAMD64=v3 go test ./native/chamber` fails
// TestPowIntIsCorrectlyRounded on an amd64 machine with FMA, and a v3 build of
// chamber-run differs from Python by up to 6e-2 in `incoming` where the mesh
// feedback amplifies the difference (feedback 1, exponent 8).
//
// This test compiles the package for arm64 and lists every fused instruction
// that does not come from an explicit math.FMA call. Lines 125 of chamber.go
// and 55 of pymath.go are exact either way; the others change results.
func TestReviewNoFusedArithmeticOnARM64(t *testing.T) {
	if testing.Short() {
		t.Skip("cross-compiles the package")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("the go tool is not on PATH")
	}
	cmd := exec.Command(goTool, "build", "-gcflags=-S", ".")
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		text := string(out)
		if len(text) > 2000 {
			text = text[len(text)-2000:]
		}
		t.Fatalf("compiling the package for arm64: %v\n%s", err, text)
	}
	fused := regexp.MustCompile(`\([^()]*?([^/\\()]+\.go):(\d+)\)\s+(FN?M(?:ADD|SUB)D)\s`)
	type place struct {
		file string
		line int
	}
	count := map[place]int{}
	for _, m := range fused.FindAllStringSubmatch(string(out), -1) {
		line, _ := strconv.Atoi(m[2])
		count[place{m[1], line}]++
	}
	if len(count) == 0 {
		t.Fatal("the compiler listing shows no fused instruction at all, not even math.FMA: the listing was not read")
	}
	sources := map[string][]string{}
	var problems []string
	for at, n := range count {
		lines, ok := sources[at.file]
		if !ok {
			raw, err := os.ReadFile(at.file)
			if err != nil {
				t.Fatalf("reading %s: %v", at.file, err)
			}
			lines = strings.Split(string(raw), "\n")
			sources[at.file] = lines
		}
		source := ""
		if at.line >= 1 && at.line <= len(lines) {
			source = strings.TrimSpace(lines[at.line-1])
		}
		if n > strings.Count(source, "math.FMA(") {
			problems = append(problems, fmt.Sprintf("%s:%03d  %s", at.file, at.line, source))
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		t.Errorf("on arm64 the compiler fuses a product into a sum or difference in %d lines, so results depend on the CPU:\n  %s",
			len(problems), strings.Join(problems, "\n  "))
	}
}

func conditionsOf(p chamber.Params) chamber.Conditions {
	return chamber.Conditions{Ions: p.Ions, Shear: p.Shear, Exchange: p.Exchange, Feedback: p.Feedback}
}

// Gap: the live tests change all four conditions at once and then read only
// ions and shear from the frames. A chamber whose Step kept using the creation
// exchange or feedback passed every existing test.
func TestReviewLiveExchangeAndFeedbackTakeEffect(t *testing.T) {
	base := chamber.DefaultParams()
	for _, change := range []struct {
		name               string
		exchange, feedback float64
	}{
		{"exchange only", 0.20, base.Feedback},
		{"feedback only", base.Exchange, 0.30},
		{"both", 1, 0},
	} {
		changed := base
		changed.Exchange, changed.Feedback = change.exchange, change.feedback
		want, err := chamber.Run(changed)
		if err != nil {
			t.Fatal(err)
		}
		// Ions and shear stay equal, so even frame 0 is the same. A change at
		// step 0 applies from step 1: the run must equal one created with the
		// new values.
		c, err := chamber.New(base)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.SetConditions(conditionsOf(changed)); err != nil {
			t.Fatal(err)
		}
		for c.Step() {
		}
		if !reflect.DeepEqual(c.Result(), want) {
			t.Errorf("%s: a change at step 0 differs from a run created with those values", change.name)
		}
		if unchanged, _ := chamber.Run(base); reflect.DeepEqual(unchanged, want) {
			t.Errorf("%s: the changed run equals the unchanged one, so the case shows nothing", change.name)
		}
	}

	// Mid-run: with feedback 0 every particle takes in the local water packing,
	// and with exchange 0 every existing particle takes in the same fresh mass
	// (the common gain) whatever its size.
	const at = 60
	reference, err := chamber.Run(base)
	if err != nil {
		t.Fatal(err)
	}
	c, err := chamber.New(base)
	if err != nil {
		t.Fatal(err)
	}
	stepTo(t, c, at)
	next := conditionsOf(base)
	next.Exchange, next.Feedback = 0, 0
	if err := c.SetConditions(next); err != nil {
		t.Fatal(err)
	}
	c.Step()
	frame := c.Frames()[at+1]
	spread := func(f chamber.Frame) (existing int, distinct map[float64]bool) {
		distinct = map[float64]bool{}
		for _, p := range f.Particles {
			if p.Born <= at {
				existing++
				distinct[p.FreshMass] = true
			}
		}
		return
	}
	if n, values := spread(frame); n < 2 || len(values) != 1 {
		t.Errorf("exchange 0 from step %d: %d existing particles took in %d different fresh masses, want one", at, n, len(values))
	}
	if n, values := spread(reference.Frames[at+1]); n < 2 || len(values) < 2 {
		t.Errorf("the reference frame %d does not distinguish the case (%d particles, %d fresh masses)", at+1, n, len(values))
	}
	for _, p := range frame.Particles {
		if p.Incoming != p.Water {
			t.Errorf("feedback 0 from step %d: particle %d takes in %v, local water is %v", at, p.ID, p.Incoming, p.Water)
		}
	}
}

// Gap: no test places a schedule entry at the last step. Replay could reject
// it, skip it, or SetConditions could fail to record it, unnoticed.
func TestReviewScheduleEntryAtTheLastStep(t *testing.T) {
	p := chamber.DefaultParams()
	reference, err := chamber.Run(p)
	if err != nil {
		t.Fatal(err)
	}
	c, err := chamber.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for c.Step() {
	}
	next := chamber.Conditions{Ions: 0.1, Shear: 0.2, Exchange: 0.3, Feedback: 0.4}
	if err := c.SetConditions(next); err != nil {
		t.Fatalf("SetConditions at the last step: %v", err)
	}
	want := []chamber.ScheduleEntry{{Step: chamber.Steps, Conditions: next}}
	if !reflect.DeepEqual(c.Schedule(), want) || c.Conditions() != next {
		t.Fatalf("schedule %+v and conditions %+v after a change at the last step", c.Schedule(), c.Conditions())
	}
	if !reflect.DeepEqual(c.Result(), reference) {
		t.Error("a change at the last step altered the recorded run")
	}
	replayed, err := chamber.Replay(p, want, chamber.Steps)
	if err != nil {
		t.Fatalf("Replay with an entry at the last step: %v", err)
	}
	if !reflect.DeepEqual(replayed.Schedule(), want) || replayed.Conditions() != next {
		t.Errorf("replayed schedule %+v and conditions %+v, want the entry applied", replayed.Schedule(), replayed.Conditions())
	}
	if !reflect.DeepEqual(replayed.Result(), reference) {
		t.Error("Replay with an entry at the last step differs from the run")
	}
	earlier, err := chamber.Replay(p, want, chamber.Steps-1)
	if err != nil {
		t.Fatal(err)
	}
	if len(earlier.Schedule()) != 0 || earlier.Conditions() != conditionsOf(p) {
		t.Errorf("Replay to step %d applied an entry of step %d", chamber.Steps-1, chamber.Steps)
	}
	if _, err := chamber.Replay(p, []chamber.ScheduleEntry{{Step: chamber.Steps + 1, Conditions: next}}, chamber.Steps); err == nil {
		t.Error("Replay accepted an entry beyond the last step")
	}
}

// Gap: the fixtures hold profiles 0, 1 and 4. Reversing the patches in
// profile 3 as well passed every Go test.
func TestReviewFixedPatchesNeverReverse(t *testing.T) {
	const bath = 0.5
	for _, c := range []struct {
		step, profile int
		x, want       float64
	}{
		{79, 3, 0.25, 0.75}, {80, 3, 0.25, 0.75}, {160, 3, 0.25, 0.75}, {120, 3, 0.75, 0.25},
		{79, 4, 0.25, 0.75}, {80, 4, 0.25, 0.25}, {160, 4, 0.25, 0.25}, {120, 4, 0.75, 0.75},
		{120, 0, 0.25, bath}, {120, 1, 0.25, bath}, {120, 2, 0.25, bath},
	} {
		if got := chamber.WaterPacking(c.step, c.x, bath, c.profile); got != c.want {
			t.Errorf("WaterPacking(step %d, x %v, profile %d): got %v, want %v", c.step, c.x, c.profile, got, c.want)
		}
	}
	fixed := run(t, func(p *chamber.Params) { p.Profile = 3 })
	reversed := run(t, func(p *chamber.Params) { p.Profile = 4 })
	if !reflect.DeepEqual(fixed.Frames[:80], reversed.Frames[:80]) {
		t.Error("profiles 3 and 4 differ before the reversal at step 80")
	}
	if len(fixed.Frames[80].Particles) == 0 || reflect.DeepEqual(fixed.Frames[80], reversed.Frames[80]) {
		t.Error("profiles 3 and 4 are equal at step 80")
	}
}

// Gap: replacement nuclei appear only under ion withdrawal in the fixtures and
// in the parity matrix, where the local water equals the bath. Giving a
// replacement nucleus the bath packing in a patch profile passed every check.
func TestReviewReplacementNucleusTakesTheLocalWater(t *testing.T) {
	p := chamber.DefaultParams()
	p.Profile = 3
	c, err := chamber.New(p)
	if err != nil {
		t.Fatal(err)
	}
	stepTo(t, c, 30)
	without := conditionsOf(p)
	without.Ions = 0
	if err := c.SetConditions(without); err != nil {
		t.Fatal(err)
	}
	stepTo(t, c, 80)
	if n := len(c.Frames()[80].Particles); n != 0 {
		t.Fatalf("%d particles survive 50 steps without ions", n)
	}
	if err := c.SetConditions(conditionsOf(p)); err != nil {
		t.Fatal(err)
	}
	stepTo(t, c, chamber.Steps)
	// The conversion keeps the product rounded, as in the model, on builds that fuse.
	bath := 0.30 + float64(0.30*p.Ions)
	seen := 0
	for _, e := range c.Events() {
		if e.Kind != chamber.Assembly || e.Family < 2 {
			continue
		}
		seen++
		for _, particle := range c.Frames()[e.Step].Particles {
			if particle.ID != e.ID {
				continue
			}
			left := chamber.WaterPacking(e.Step, 0.25, bath, p.Profile)
			right := chamber.WaterPacking(e.Step, 0.75, bath, p.Profile)
			if particle.FounderQ != left && particle.FounderQ != right {
				t.Errorf("replacement nucleus %d at step %d starts at packing %v, want the local water %v or %v",
					e.ID, e.Step, particle.FounderQ, left, right)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no replacement nucleus assembled, so the case shows nothing")
	}
}

// Gap: the fixtures use exponents 4 and 2. Treating 1 as 2, or 8 as 4, passed
// every Go test. The fresh material of a particle that existed in the previous
// frame must follow incoming = (1-f)*water + f*q^n/(q^n + (1-q)^n).
func TestReviewIncomingFollowsEachRecruitmentExponent(t *testing.T) {
	for _, n := range []int{1, 2, 4, 8} {
		result := run(t, func(p *chamber.Params) { p.Cooperativity = n })
		feedback := chamber.DefaultParams().Feedback
		checked := 0
		for i := 1; i < len(result.Frames); i++ {
			previous := map[int]float64{}
			for _, p := range result.Frames[i-1].Particles {
				previous[p.ID] = p.Packing
			}
			for _, p := range result.Frames[i].Particles {
				q, existed := previous[p.ID]
				if !existed {
					continue
				}
				a, b := math.Pow(q, float64(n)), math.Pow(1-q, float64(n))
				want := (1-feedback)*p.Water + feedback*a/(a+b)
				if math.Abs(p.Incoming-want) > 1e-12 {
					t.Fatalf("exponent %d, frame %d, particle %d: incoming %v, want %v", n, i, p.ID, p.Incoming, want)
				}
				checked++
			}
		}
		if checked < 100 {
			t.Errorf("exponent %d: only %d particles checked", n, checked)
		}
	}
}
