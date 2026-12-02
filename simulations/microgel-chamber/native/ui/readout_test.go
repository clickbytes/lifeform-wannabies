package ui

import (
	"errors"
	"image"
	"image/color"
	"reflect"
	"testing"

	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

func TestToFixed(t *testing.T) {
	for _, c := range []struct {
		x      float64
		digits int
		want   string
	}{
		{0.8499235232263814, 3, "0.850"},
		{1.026038608853419e-06, 3, "0.000"},
		{0, 3, "0.000"},
		{96.27280587651674, 1, "96.3"},
		{123.456, 0, "123"},
		{0.5, 0, "1"},
		// Exact ties go away from zero in JavaScript and to the even digit in Go's %f.
		{0.125, 2, "0.13"},
		{0.625, 2, "0.63"},
		{0.375, 2, "0.38"},
		{12.25, 1, "12.3"},
		// 1.005 is stored slightly below 1.005, so it is no tie.
		{1.005, 2, "1.00"},
		{-0.0001, 3, "-0.000"},
		{-0.125, 2, "-0.13"},
		{-1.5, 0, "-2"},
		{0.2, 2, "0.20"},
		{9.999, 2, "10.00"},
	} {
		if got := ToFixed(c.x, c.digits); got != c.want {
			t.Errorf("ToFixed(%v, %d) = %q, want %q", c.x, c.digits, got, c.want)
		}
	}
}

func TestNumberAndFormat(t *testing.T) {
	for x, want := range map[float64]string{30: "30", 7.3: "7.3", 100: "100", 0.1: "0.1", 30.5: "30.5", 8: "8"} {
		if got := Number(x); got != want {
			t.Errorf("Number(%v) = %q, want %q", x, got, want)
		}
	}
	if got := Format(nil); got != "—" {
		t.Errorf("Format(nil) = %q, want a dash", got)
	}
	v := 0.2087865066400198
	if got := Format(&v); got != "0.209" {
		t.Errorf("Format = %q, want 0.209", got)
	}
}

func TestFamilyNames(t *testing.T) {
	for family, want := range map[int]string{0: "A", 1: "B", 2: "F3", 5: "F6"} {
		if got := FamilyName(family); got != want {
			t.Errorf("FamilyName(%d) = %q, want %q", family, got, want)
		}
	}
	if got := ParticleOption(chamber.Particle{ID: 12, Family: 1}); got != "B · #12" {
		t.Errorf("ParticleOption = %q", got)
	}
	if FamilyColour(0) != FamilyColours[0] || FamilyColour(1) != FamilyColours[1] ||
		FamilyColour(2) != FamilyColours[2] || FamilyColour(9) != FamilyColours[2] {
		t.Error("family colours: A, B, then one colour for every later nucleus")
	}
	if FamilyColours != [3]color.NRGBA{hex(0x78e2ca), hex(0xffba81), hex(0xcbcaf6)} {
		t.Errorf("family colours changed: %v", FamilyColours)
	}
}

func TestAncestry(t *testing.T) {
	events := []chamber.Event{
		{Step: 1, Kind: chamber.Assembly, ID: 1, Family: 1},
		{Step: 15, Kind: chamber.Split, ID: 1, Family: 1, Children: []int{3, 4}},
		{Step: 30, Kind: chamber.Split, ID: 3, Family: 1, Children: []int{7, 8}},
		{Step: 40, Kind: chamber.Dissolution, ID: 4, Family: 1},
		{Step: 50, Kind: chamber.Split, ID: 7, Family: 1, Children: []int{11, 12}},
	}
	parents := Parents(events)
	if want := map[int]int{3: 1, 4: 1, 7: 3, 8: 3, 11: 7, 12: 7}; !reflect.DeepEqual(parents, want) {
		t.Fatalf("Parents = %v, want %v", parents, want)
	}
	if got, want := AncestryPath(12, parents), []int{1, 3, 7, 12}; !reflect.DeepEqual(got, want) {
		t.Errorf("AncestryPath(12) = %v, want %v", got, want)
	}
	if got, want := AncestryPath(1, parents), []int{1}; !reflect.DeepEqual(got, want) {
		t.Errorf("AncestryPath(1) = %v, want %v", got, want)
	}
	// A malformed record with a cycle must not hang the window.
	if got := AncestryPath(1, map[int]int{1: 2, 2: 1}); len(got) > 3 {
		t.Errorf("a cyclic ancestry ran on: %v", got)
	}
	p := chamber.Particle{ID: 12, Mass: 4, Tracer: 0.492, Packing: 0.47}
	if got, want := Detail(p, parents), "#1 → #3 → #7 → #12 · founder material 12.3% · packing 0.47"; got != want {
		t.Errorf("Detail = %q, want %q", got, want)
	}
}

func TestStamps(t *testing.T) {
	f := chamber.Frame{Free: 3.727194123483263, Ions: 0.75, Shear: 0.65, Particles: make([]chamber.Particle, 22)}
	if got, want := Stamp(f), "22 gels · 96.3% bound · ions 0.75 · shear 0.65"; got != want {
		t.Errorf("Stamp = %q, want %q", got, want)
	}
	if got := CameraStamp(observe.Frame{}); got != "Between exposures" {
		t.Errorf("CameraStamp between exposures = %q", got)
	}
	if got := CameraStamp(observe.Frame{Spots: []observe.Spot{}}); got != "0 resolved detections" {
		t.Errorf("CameraStamp of an empty exposure = %q", got)
	}
	if got := CameraStamp(observe.Frame{Spots: make([]observe.Spot, 2)}); got != "2 resolved detections" {
		t.Errorf("CameraStamp = %q", got)
	}
	if got := Clock(80); got != "80 / 160" {
		t.Errorf("Clock = %q", got)
	}
	if got := StatusShowing(chamber.DefaultParams()); got != "Showing seed 7 · Constant water" {
		t.Errorf("StatusShowing = %q", got)
	}
	if got := StatusFailed(errors.New("ions must be a number from 0 to 1")); got != "Run failed. ions must be a number from 0 to 1" {
		t.Errorf("StatusFailed = %q", got)
	}
}

func TestVerdict(t *testing.T) {
	a, b, same := 0.8, 0.2, 0.375
	for _, c := range []struct {
		name     string
		s        chamber.Summary
		founders [2]*float64
		want     string
	}{
		{"over the target", chamber.Summary{Eligible: 1, QualifiedExcess: 0.85}, [2]*float64{&a, &b},
			"The family difference exceeds the passive control in its original direction."},
		{"exactly on the target", chamber.Summary{Eligible: 1, QualifiedExcess: chamber.Target}, [2]*float64{&a, &b},
			"The family difference exceeds the passive control in its original direction."},
		{"short of the target", chamber.Summary{Eligible: 1, QualifiedExcess: 0.1}, [2]*float64{&a, &b},
			"The family difference falls short of the 0.20 excess target."},
		{"tied founders", chamber.Summary{}, [2]*float64{&same, &same},
			"Both founders had the same initial packing. No difference to follow."},
		{"no eligible pair", chamber.Summary{}, [2]*float64{&a, &b},
			"Insufficient history for a two-family comparison."},
		{"a founder never assembled", chamber.Summary{}, [2]*float64{&a, nil},
			"Insufficient history for a two-family comparison."},
		{"no founder assembled", chamber.Summary{}, [2]*float64{},
			"Insufficient history for a two-family comparison."},
	} {
		if got := Verdict(c.s, c.founders); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestBuildReadoutsOnReferenceRun(t *testing.T) {
	rec, err := LoadRecording("default-seed7")
	if err != nil {
		t.Fatal(err)
	}
	size := &observe.SizeCheck{MAEUM: 0.8125, Worst: observe.SizeRow{Error: 2.851}}
	got := BuildReadouts(rec.Run.Summary, rec.Run.FounderPacking, 160, &rec.Observation, size)
	want := Readouts{
		Verdict:       "The family difference exceeds the passive control in its original direction.",
		Observed:      "0.850",
		Control:       "0.000",
		Excess:        "0.850",
		Sample:        "Founder packing: A 0.800, B 0.200 · At step 160: eligible A 8, B 15 · 21 splits",
		AuditBulk:     "0.850",
		AuditCore:     "0.209",
		AuditFresh:    "0.850",
		AuditCount:    "Eligible in both worlds: A 8, B 15. Signal weight of protected material: 100×.",
		CameraResult:  "0 of 21 simulated breakups bracketed. 49 of 657 particle appearances resolved across 41 exposures.",
		SizeReference: "Equilibrium reference diameter 6.5 µm at 30 °C, pH 8. Within-study held-out error: mean 0.81 µm, largest 2.85 µm.",
	}
	if got != want {
		t.Errorf("readouts differ:\n got %+v\nwant %+v", got, want)
	}
}

func TestBuildReadoutsWithoutComparison(t *testing.T) {
	rec, err := LoadRecording("ion-withdrawal-seed7")
	if err != nil {
		t.Fatal(err)
	}
	got := BuildReadouts(rec.Run.Summary, rec.Run.FounderPacking, 160, &rec.Observation, nil)
	if got.Verdict != "Insufficient history for a two-family comparison." {
		t.Errorf("Verdict = %q", got.Verdict)
	}
	for name, v := range map[string]string{
		"Family A − B": got.Observed, "Passive control": got.Control, "Excess packing": got.Excess,
		"Selected bulk": got.AuditBulk, "Old-core control": got.AuditCore, "New material − local water": got.AuditFresh,
	} {
		if v != Dash {
			t.Errorf("%s = %q, want a dash", name, v)
		}
	}
	if want := "Equilibrium reference diameter 6.5 µm at 30 °C, pH 8."; got.SizeReference != want {
		t.Errorf("SizeReference without a size check = %q, want %q", got.SizeReference, want)
	}

	// Without an observation only the model's own numbers are shown.
	bare := BuildReadouts(rec.Run.Summary, rec.Run.FounderPacking, 160, nil, nil)
	if bare.AuditCount != "" || bare.CameraResult != "" || bare.AuditBulk != Dash {
		t.Errorf("readouts without an observation: %+v", bare)
	}
	if w := Waiting(); w.Verdict != "Waiting for results." || w.Observed != Dash {
		t.Errorf("Waiting = %+v", w)
	}
}

// The labels use signs outside ASCII. Every one of them must exist in the
// embedded fonts, or the window would show an empty box.
func TestFontsCoverTheLabels(t *testing.T) {
	signs := []rune("µ−→·×—°")
	for name, ttf := range map[string][]byte{"regular": goregular.TTF, "medium": gomedium.TTF, "mono": gomono.TTF} {
		f, err := sfnt.Parse(ttf)
		if err != nil {
			t.Fatal(err)
		}
		var buf sfnt.Buffer
		for _, r := range signs {
			if i, err := f.GlyphIndex(&buf, r); err != nil || i == 0 {
				t.Errorf("Go %s has no glyph for %q", name, r)
			}
		}
	}
}

func TestChartColoursReadOnTheDarkPanel(t *testing.T) {
	for name, c := range map[string]color.NRGBA{
		"contrast line": ColChartContrast, "passive line": ColChartPassive,
		"text": colText, "soft text": colTextSoft, "cursor": colChartCursor,
	} {
		if ratio := Contrast(c, ColPanel); ratio < 4.5 {
			t.Errorf("%s has contrast %.2f on the panel, want at least 4.5", name, ratio)
		}
	}
	if got := Contrast(hex(0xffffff), hex(0x000000)); got < 20.9 || got > 21.1 {
		t.Errorf("white on black has contrast %v, want 21", got)
	}
	// The browser's own line colours would not read on the dark panel.
	if ratio := Contrast(hex(0x007564), ColPanel); ratio >= 3 {
		t.Errorf("#007564 unexpectedly reads on the dark panel (%.2f)", ratio)
	}
}

func TestLayout(t *testing.T) {
	for _, size := range []image.Point{{1360, 860}, {1100, 700}, {MinWidth, MinHeight}, {1920, 1080}, {2560, 1400}} {
		l := ComputeLayout(size.X, size.Y)
		window := image.Rectangle{Max: size}
		parts := l.Parts()
		for name, r := range parts {
			if r.Empty() {
				t.Errorf("%v: %s is empty", size, name)
			}
			if !r.In(window) {
				t.Errorf("%v: %s %v leaves the window", size, name, r)
			}
			for other, o := range parts {
				if name < other && r.Overlaps(o) {
					t.Errorf("%v: %s %v overlaps %s %v", size, name, r, other, o)
				}
			}
		}
		if l.Field.Dx() < 500 || l.Field.Dy() < 280 {
			t.Errorf("%v: the field is only %v", size, l.Field.Size())
		}
		if l.Chart.Dy() < 96 {
			t.Errorf("%v: the chart is only %d high", size, l.Chart.Dy())
		}
		if l.Conditions.Dx() < 404 || l.Results.Dy() < 200 {
			t.Errorf("%v: right column %v and %v", size, l.Conditions, l.Results)
		}
		// Field on top, then playback, then the chart, all in the left column.
		if !(l.Field.Max.Y <= l.Playback.Min.Y && l.Playback.Max.Y <= l.Chart.Min.Y && l.Field.Max.X <= l.Conditions.Min.X) {
			t.Errorf("%v: parts are out of order", size)
		}
	}
	// A window below the minimum is laid out as the minimum.
	if got, want := ComputeLayout(300, 200), ComputeLayout(MinWidth, MinHeight); got != want {
		t.Errorf("a tiny window is laid out as %+v", got)
	}
}
