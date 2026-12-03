package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/analysis"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// Protocol seeds 1 to 32 are reserved for one comparison. Nothing in these
// tests runs them: the end-to-end checks use seeds 900 to 905.

func TestParseSeeds(t *testing.T) {
	good := map[string][]uint64{
		"900":         {900},
		"900-903":     {900, 901, 902, 903},
		"7, 3,20-22":  {3, 7, 20, 21, 22},
		"5,5,4-6":     {4, 5, 6},
		"902-902,900": {900, 902},
	}
	for text, want := range good {
		got, err := parseSeeds(text)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("parseSeeds(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
	for _, text := range []string{"", "x", "5-", "-5", "9-3", "1,,2", "1-2-3", "0-2000000", "-1"} {
		if got, err := parseSeeds(text); err == nil {
			t.Errorf("parseSeeds(%q) = %v, want an error", text, got)
		}
	}
}

func TestParseLists(t *testing.T) {
	f, err := parseFloats("feedback", "0.85, 0,0.85")
	if err != nil || !reflect.DeepEqual(f, []float64{0.85, 0}) {
		t.Fatalf("parseFloats = %v, %v", f, err)
	}
	for _, bad := range []string{"", "a", "1,,2", "NaN"} {
		if _, err := parseFloats("feedback", bad); err == nil {
			t.Errorf("parseFloats(%q) did not fail", bad)
		}
	}
	n, err := parseInts("founders", "1,0,1")
	if err != nil || !reflect.DeepEqual(n, []int{1, 0}) {
		t.Fatalf("parseInts = %v, %v", n, err)
	}
	if _, err := parseInts("founders", "0.5"); err == nil {
		t.Error("parseInts accepted 0.5")
	}
}

func TestParamFlagsCoverEveryField(t *testing.T) {
	p := network.DefaultParams()
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	paramFlags(fs, &p)
	// Every Params field has a flag. The names are the JSON keys without the
	// unit, with hyphens; "blobs" is "total-blobs" because the run command uses -blobs.
	want := []string{"width", "height", "total-blobs", "founder-blobs", "radius-tight", "radius-loose", "valence",
		"temperature", "viscosity", "ions", "shear-rate", "bond-stiffness", "repulsion-stiffness", "capture-gap",
		"on-rate", "off-rate", "off-rate-no-ions", "rupture-force", "tight-strength", "feedback", "cooperativity",
		"sense-range", "founders", "seed", "dt"}
	for _, name := range want {
		if fs.Lookup(name) == nil {
			t.Errorf("no flag -%s", name)
		}
	}
	n := 0
	fs.VisitAll(func(*flag.Flag) { n++ })
	if fields := reflect.TypeOf(p).NumField(); n != fields || n != len(want) {
		t.Errorf("%d flags for %d Params fields (expected %d)", n, fields, len(want))
	}
	if err := fs.Parse([]string{"-width", "90", "--total-blobs", "500", "-tight-strength", "2", "-seed", "905", "-dt", "0.001"}); err != nil {
		t.Fatal(err)
	}
	if p.Width != 90 || p.Blobs != 500 || p.TightStrength != 2 || p.Seed != 905 || p.Dt != 0.001 {
		t.Errorf("flags not applied: %+v", p)
	}

	skip := flag.NewFlagSet("y", flag.ContinueOnError)
	q := network.DefaultParams()
	paramFlags(skip, &q, "seed", "feedback", "founders")
	for _, name := range []string{"seed", "feedback", "founders"} {
		if skip.Lookup(name) != nil {
			t.Errorf("-%s should be skipped", name)
		}
	}
}

func TestDispatchAndFlagErrors(t *testing.T) {
	cases := []struct {
		args []string
		code int
		in   string // text expected on stderr or stdout
	}{
		{nil, 2, "Usage"},
		{[]string{"help"}, 0, "Usage"},
		{[]string{"nope"}, 2, "unknown command"},
		{[]string{"run", "-bogus"}, 2, "flag provided but not defined"},
		{[]string{"run", "extra"}, 2, "unexpected argument"},
		{[]string{"run", "-h"}, 0, "-seconds"},
		{[]string{"ensemble"}, 2, "-seeds and -out are required"},
		{[]string{"ensemble", "-seeds", "9x", "-out", "unused"}, 1, "not a seed"},
		{[]string{"ensemble", "-seeds", "900", "-out", "unused", "-feedback", "a"}, 1, "not a number"},
		{[]string{"ensemble", "-seeds", "900", "-out", "unused", "-workers", "0"}, 1, "at least 1"},
	}
	for _, c := range cases {
		var out, errOut bytes.Buffer
		if code := dispatch(c.args, &out, &errOut, realWorld); code != c.code {
			t.Errorf("%v: code %d, want %d (%s%s)", c.args, code, c.code, out.String(), errOut.String())
			continue
		}
		if !strings.Contains(out.String()+errOut.String(), c.in) {
			t.Errorf("%v: output lacks %q: %s%s", c.args, c.in, out.String(), errOut.String())
		}
	}
}

// small is a quick chamber: the arguments give a world of a few hundred blobs.
var small = []string{"-total-blobs", "120", "-founder-blobs", "20", "-observe", "0.5", "-seconds", "2"}

func TestRunCommandPrintsOneDocument(t *testing.T) {
	dir := t.TempDir()
	snap := filepath.Join(dir, "final.json")
	traceDir := filepath.Join(dir, "trace")
	args := append([]string{"run", "-seed", "900", "-snapshot", snap, "-trace", traceDir, "-trace-every", "1", "-blobs"}, small...)
	var out, errOut bytes.Buffer
	if code := dispatch(args, &out, &errOut, realWorld); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	var doc runDocument
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("output is not one JSON document: %v", err)
	}
	if doc.Params.Seed != 900 || doc.Params.Blobs != 120 || doc.Seconds != 2 || doc.MinBlobs != MinBlobs {
		t.Errorf("document inputs: %+v", doc.Params)
	}
	if doc.Steps != int64(2/doc.Params.Dt+0.5) || doc.Observations != 5 {
		t.Errorf("steps %d, observations %d (want one at 0, 0.5, 1, 1.5 and 2 s)", doc.Steps, doc.Observations)
	}
	if len(doc.Outcome.Depth) != 2 || doc.Outcome.Family.Founders[0] != 0.8 && doc.Outcome.Family.Founders[0] != 0 {
		t.Errorf("outcome: %+v", doc.Outcome.Family)
	}
	for _, g := range doc.Gels {
		if len(g.Blobs) != g.Size {
			t.Errorf("gel %d lists %d blobs of %d", g.ID, len(g.Blobs), g.Size)
		}
	}
	var final network.Snapshot
	data, err := os.ReadFile(snap)
	if err != nil || json.Unmarshal(data, &final) != nil || len(final.Blobs) != 120 || final.Step != doc.Steps {
		t.Errorf("snapshot file: %v, %d blobs, step %d", err, len(final.Blobs), final.Step)
	}
	if files, _ := filepath.Glob(filepath.Join(traceDir, "snapshot-*.json")); len(files) != 3 {
		t.Errorf("trace wrote %d files, want 3 (0, 1 and 2 s)", len(files))
	}

	// The same seed gives the same document apart from timing.
	var again bytes.Buffer
	if code := dispatch(append([]string{"run", "-seed", "900", "-blobs"}, small...), &again, &errOut, realWorld); code != 0 {
		t.Fatal(errOut.String())
	}
	var other runDocument
	if err := json.Unmarshal(again.Bytes(), &other); err != nil {
		t.Fatal(err)
	}
	doc.Wall, other.Wall, doc.Rate, other.Rate = 0, 0, 0, 0
	if !reflect.DeepEqual(doc, other) {
		t.Error("two runs of one seed differ")
	}
}

func TestRunRejectsBadInputs(t *testing.T) {
	for _, args := range [][]string{
		{"run", "-seconds", "-1"},
		{"run", "-observe", "0"},
		{"run", "-min-blobs", "1"},
		{"run", "-trace", filepath.Join(t.TempDir(), "t"), "-trace-every", "0"},
		{"run", "-dt", "0"},
	} {
		var out, errOut bytes.Buffer
		if code := dispatch(args, &out, &errOut, realWorld); code != 1 || out.Len() != 0 {
			t.Errorf("%v: code %d, stdout %q, stderr %q", args, code, out.String(), errOut.String())
		}
	}
}

func ensembleArgs(dir string, workers string, extra ...string) []string {
	args := append([]string{"ensemble", "-seeds", "900-903", "-feedback", "0,0.85", "-founders", "0",
		"-out", dir, "-workers", workers, "-quiet", "-resamples", "200"}, small...)
	return append(args, extra...)
}

func readFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, name := range ensembleFiles {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		out[name] = string(data)
	}
	return out
}

func TestEnsembleIsIndependentOfWorkers(t *testing.T) {
	one, four := filepath.Join(t.TempDir(), "one"), filepath.Join(t.TempDir(), "four")
	var out, errOut bytes.Buffer
	if code := dispatch(ensembleArgs(one, "1"), &out, &errOut, realWorld); code != 0 {
		t.Fatalf("one worker: %d %s", code, errOut.String())
	}
	if code := dispatch(ensembleArgs(four, "4"), &out, &errOut, realWorld); code != 0 {
		t.Fatalf("four workers: %d %s", code, errOut.String())
	}
	a, b := readFiles(t, one), readFiles(t, four)
	for _, name := range ensembleFiles {
		if a[name] != b[name] {
			t.Errorf("%s differs between 1 and 4 workers", name)
		}
	}
	// The grid has 1 founder preparation x 2 feedback values x 4 seeds = 8 runs.
	if rows := strings.Count(a["runs.tsv"], "\n"); rows != 9 {
		t.Errorf("runs.tsv has %d lines, want a header and 8 runs", rows)
	}
	var s summary
	if err := json.Unmarshal([]byte(a["summary.json"]), &s); err != nil {
		t.Fatal(err)
	}
	if s.Runs != 8 || len(s.Conditions) != 2 || len(s.Comparisons) != 1 || s.Go == "" || s.Params.Blobs != 120 {
		t.Errorf("summary: runs %d, conditions %d, comparisons %d, go %q", s.Runs, len(s.Conditions), len(s.Comparisons), s.Go)
	}
	if len(s.Grid.Seeds) != 4 || s.Grid.Seeds[0] != 900 {
		t.Errorf("grid seeds %v", s.Grid.Seeds)
	}
}

func TestEnsembleRefusesToOverwrite(t *testing.T) {
	dir := t.TempDir()
	keep := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(keep, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := dispatch(ensembleArgs(dir, "2"), &out, &errOut, realWorld); code != 1 || !strings.Contains(errOut.String(), "not empty") {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	if data, _ := os.ReadFile(keep); string(data) != "mine" {
		t.Error("the refused run changed the directory")
	}
	if _, err := os.Stat(filepath.Join(dir, "runs.tsv")); err == nil {
		t.Error("the refused run wrote a table")
	}
	errOut.Reset()
	if code := dispatch(ensembleArgs(dir, "2", "-force"), &out, &errOut, realWorld); code != 0 {
		t.Fatalf("with -force: %d %s", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "summary.json")); err != nil {
		t.Error(err)
	}
	// A path that is a file is an error, not a directory to make.
	if code := dispatch(ensembleArgs(keep, "1"), &out, &errOut, realWorld); code != 1 {
		t.Errorf("a file as output: code %d", code)
	}
}

// --- tables, from hand-built runs ---

func handRun(seed uint64, feedback float64, family analysis.FamilyResult) run {
	p := network.DefaultParams()
	p.Seed, p.Feedback, p.Founders, p.TightStrength = seed, feedback, 0, 1
	r := run{
		Params: p, Steps: 3000000, Observations: 601,
		Events:   eventCounts{Assembly: 5, Split: 2, Merge: 1, Dissolution: 0},
		Gels:     gelSummary{Gels: 3, ByFamily: [4]int{1, 1, 0, 1}, MedianBlobs: 40, LargestBlobs: 90, InGels: 0.5, MaxGeneration: 2, DilutedDescendants: 2},
		Counters: network.Counters{BondsFormed: 10, BondsRuptured: 8, Recruited: 6, RecruitedTight: 3, Released: 1},
	}
	r.Outcome.Family = family
	return r
}

func okFamily(a, b, oriented float64) analysis.FamilyResult {
	return analysis.FamilyResult{
		Founders: [2]float64{0.8, 0.2}, Orientation: 1,
		Contrast: analysis.Contrast{EligibleA: 2, EligibleB: 1, Value: oriented, OK: true},
		Oriented: oriented, OK: true,
	}
}

func TestRunsTableGolden(t *testing.T) {
	missing := analysis.FamilyResult{Founders: [2]float64{0.8, 0.2}, Orientation: 1, Reason: analysis.ReasonMixed,
		ReasonA: analysis.ReasonMixed, ReasonB: analysis.ReasonNotEligible}
	a := handRun(900, 0.85, okFamily(0, 0, 0.25))
	a.Outcome.Partitions = []analysis.Partition{{Qualifies: true, Used: true}, {Qualifies: true, Further: [2]int{1, 0}}, {Further: [2]int{4, 4}}}
	a.Outcome.Mergers = analysis.MergerKinds{FounderWithBath: 1}
	a.Outcome.EligibleGenerations = []int{2, 5, 9, 10}
	a.Outcome.Foreign = analysis.Foreign{Gels: 2, Blobs: 7}
	a.Outcome.Depth = []analysis.DepthRecord{{Measured: true}, {}}
	a.Outcome.Sisters = make([]analysis.SisterRecord, 1)
	b := handRun(901, 0.85, missing)
	b.Gels = gelSummary{}
	got := string(runsTable([]run{a, b}, plan{Seconds: 600}))
	want := "tight_strength\tfounders\tfeedback\tseed\tseconds\tsteps\tobservations\t" +
		"founder_packing_a\tfounder_packing_b\ttied\torientation\teligible_a\teligible_b\tcontrast\toriented_contrast\tcomparison\treason\treason_a\treason_b\t" +
		"gels\tgels_a\tgels_b\tgels_new\tgels_mixed\tmedian_blobs\tlargest_blobs\tshare_in_gels\tmax_generation\tdiluted_founder_descendants\t" +
		"assemblies\tsplits\tmerges\tdissolutions\tqualifying_splits\tused_splits\tsister_pairs\tdepth_measured\t" +
		"bonds_formed\tbonds_ruptured\trecruited\trecruited_tight\treleased"
	// The columns written before the counts were added keep their place: the
	// old header is a prefix of the new one, and so is each old row.
	oldRow1 := "1\t0\t0.85\t900\t600\t3000000\t601\t0.800000\t0.200000\t0\t1\t2\t1\t0.250000\t0.250000\tok\tNA\tNA\tNA\t" +
		"3\t1\t1\t0\t1\t40.000000\t90\t0.500000\t2\t2\t5\t2\t1\t0\t2\t1\t1\t1\t10\t8\t6\t3\t1"
	oldRow2 := "1\t0\t0.85\t901\t600\t3000000\t601\t0.800000\t0.200000\t0\t1\t0\t0\tNA\tNA\tmissing\tmixed ancestry\tmixed ancestry\tno eligible descendants\t" +
		"0\t0\t0\t0\t0\tNA\t0\t0.000000\t0\t0\t5\t2\t1\t0\t0\t0\t0\t0\t10\t8\t6\t3\t1"
	newHeader := "\tmerges_founder_bath\tmerges_a_b\tmerges_mixed\tmerges_bath_only\tmerges_other" +
		"\teligible_generation_min\teligible_generation_median\teligible_generation_max" +
		"\tthird_sister_splits\tforeign_founder_gels\tforeign_founder_blobs"
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], want+"\t") || !strings.HasPrefix(lines[1], oldRow1+"\t") || !strings.HasPrefix(lines[2], oldRow2+"\t") {
		t.Fatalf("the old runs.tsv columns are not a prefix of the new ones:\n%q", got)
	}
	// third_sister_splits counts qualifying splits only: the second of a's.
	want += newHeader + "\n" + oldRow1 + "\t1\t0\t0\t0\t0\t2\t7.000000\t10\t1\t2\t7\n" +
		oldRow2 + "\t0\t0\t0\t0\t0\tNA\tNA\tNA\t0\t0\t0\n"
	if got != want {
		t.Errorf("runs.tsv\n got: %q\nwant: %q", got, want)
	}
}

func TestSplitsDepthAndSistersTablesGolden(t *testing.T) {
	r := handRun(900, 0.85, okFamily(0, 0, 0.1))
	parent := lineage.Part{ID: 4, Blobs: 100, Founder: [2]int{30, 1}}
	large := lineage.Part{ID: 7, Blobs: 60, Founder: [2]int{28, 0}}
	small := lineage.Part{ID: 8, Blobs: 40, Founder: [2]int{2, 1}}
	r.Outcome.Partitions = []analysis.Partition{
		{Time: 12, Family: lineage.FamilyA, Parent: parent, Sisters: 2, Large: large, Small: small, Clean: true, Qualifies: true, Used: true,
			Share: 28.0 / 31, Expected: 0.6, NullVariance: 0.0125},
		{Time: 20, Family: lineage.FamilyMixed, Parent: lineage.Part{ID: 9, Blobs: 20}, Sisters: 3,
			Large: lineage.Part{ID: 10, Blobs: 12}, Small: lineage.Part{ID: 11, Blobs: 8},
			Further: [2]int{0, 2}, Lost: [2]int{3, 0}},
	}
	got := string(splitsTable([]run{r}))
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("splits.tsv has %d lines", len(lines))
	}
	wantHead := "tight_strength\tfounders\tfeedback\tseed\ttime_s\tfamily\tparent_id\tparent_blobs\tparent_founder_a\tparent_founder_b\t" +
		"sisters\tclean\tqualifies\tused\tlarge_id\tlarge_blobs\tlarge_founder_a\tlarge_founder_b\tsmall_id\tsmall_blobs\tsmall_founder_a\tsmall_founder_b\t" +
		"share\texpected\tnull_variance"
	if !strings.HasPrefix(lines[0], wantHead+"\t") {
		t.Errorf("the old splits header is not a prefix of the new one: %q", lines[0])
	}
	if want := wantHead + "\tthird_sisters_founder_a\tthird_sisters_founder_b\tlost_founder_a\tlost_founder_b\tfounder_accounting"; lines[0] != want {
		t.Errorf("splits header: %q", lines[0])
	}
	if want := "1\t0\t0.85\t900\t12.000000\tA\t4\t100\t30\t1\t2\t1\t1\t1\t7\t60\t28\t0\t8\t40\t2\t1\t0.903226\t0.600000\t0.012500\t0\t0\t0\t0\ttwo_largest"; lines[1] != want {
		t.Errorf("splits row: %q", lines[1])
	}
	if want := "1\t0\t0.85\t900\t20.000000\tmixed\t9\t20\t0\t0\t3\t0\t0\t0\t10\t12\t0\t0\t11\t8\t0\t0\tNA\tNA\tNA\t0\t2\t3\t0\tfurther_and_lost"; lines[2] != want {
		t.Errorf("splits row without founders: %q", lines[2])
	}

	r.Outcome.Depth = []analysis.DepthRecord{
		{Family: 0, Measured: true, Time: 15, Gel: 22, Splits: 1, Mergers: 2,
			Depth: analysis.Depth{Blobs: 80, Founder: [2]int{6, 0}, All: 0.9, FounderMean: 0.75, OK: true, FounderDeeper: true}},
		{Family: 1, Reason: analysis.DepthEnded, Time: 3, Gel: 5},
	}
	lines = strings.Split(strings.TrimRight(string(depthTable([]run{r})), "\n"), "\n")
	if want := "tight_strength\tfounders\tfeedback\tseed\tfamily\tmeasured\treason\ttime_s\tgel_id\tsplits\tmergers\tblobs\tfounder_a\tfounder_b\tdepth_founder\tdepth_all\tfounder_deeper"; lines[0] != want {
		t.Errorf("depth header: %q", lines[0])
	}
	if want := "1\t0\t0.85\t900\tA\t1\tNA\t15.000000\t22\t1\t2\t80\t6\t0\t0.750000\t0.900000\t1"; lines[1] != want {
		t.Errorf("depth row: %q", lines[1])
	}
	if want := "1\t0\t0.85\t900\tB\t0\tline ended\t3.000000\t5\t0\t0\t0\t0\t0\tNA\tNA\tNA"; lines[2] != want {
		t.Errorf("depth row, not measured: %q", lines[2])
	}

	r.Outcome.Sisters = []analysis.SisterRecord{{
		Time: 12, Family: lineage.FamilyB, Parent: parent, ParentReadout: [3]float64{0.5, 0.6, 0.7},
		Rich: analysis.Followed{ID: 7, AtSplit: large, End: analysis.EndOfRun, Time: 600, Blobs: 70, Founder: [2]int{27, 0}, Readout: [3]float64{0.1, 0.2, 0.3}},
		Poor: analysis.Followed{ID: 8, AtSplit: small, End: analysis.EndSplit, Time: 300, Blobs: 30, Founder: [2]int{1, 1}, Readout: [3]float64{0.4, 0.5, 0.6}},
	}}
	lines = strings.Split(strings.TrimRight(string(sistersTable([]run{r})), "\n"), "\n")
	head := strings.Split(lines[0], "\t")
	if len(head) != 4+2+4+3+12+12 || head[4] != "time_s" || head[10] != "parent_w1" || head[13] != "rich_id" || head[len(head)-1] != "poor_w100" {
		t.Errorf("sisters header: %q", lines[0])
	}
	want := "1\t0\t0.85\t900\t12.000000\tB\t4\t100\t30\t1\t0.500000\t0.600000\t0.700000\t" +
		"7\t60\t28\t0\tend_of_run\t600.000000\t70\t27\t0\t0.100000\t0.200000\t0.300000\t" +
		"8\t40\t2\t1\tsplit\t300.000000\t30\t1\t1\t0.400000\t0.500000\t0.600000"
	if lines[1] != want {
		t.Errorf("sisters row\n got: %q\nwant: %q", lines[1], want)
	}
	if len(strings.Split(lines[1], "\t")) != len(head) {
		t.Error("sisters row and header have different widths")
	}
}

func TestNumberFormats(t *testing.T) {
	if input(0.85) != "0.85" || input(1) != "1" || input(1e-5) != "1e-05" {
		t.Errorf("input format: %s %s %s", input(0.85), input(1), input(1e-5))
	}
	if number(1.0/3) != "0.333333" || number(-0.0000001) != "-0.000000" && number(-0.0000001) != "0.000000" {
		t.Errorf("number format: %s", number(1.0/3))
	}
	if familyName(lineage.FamilyNew) != "new" || familyName(9) != "NA" || text("") != "NA" {
		t.Error("names")
	}
}

// --- summary, from hand-built runs ---

func TestSummaryOnHandBuiltRuns(t *testing.T) {
	g := grid{Base: network.DefaultParams(), Seeds: []uint64{900, 901, 902, 903}, Feedback: []float64{0, 0.85}, Founders: []int{0}}
	g.Base.TightStrength = 1
	var runs []run
	// Passive runs: oriented contrast 0.05 in three seeds, and a seed with a lost lineage.
	for i, seed := range g.Seeds {
		fam := okFamily(0, 0, 0.05)
		if i == 3 {
			fam = analysis.FamilyResult{Founders: [2]float64{0.8, 0.2}, Orientation: 1, Reason: analysis.ReasonLost, ReasonA: analysis.ReasonLost}
		}
		runs = append(runs, handRun(seed, 0, fam))
	}
	// Feedback runs: 0.30, 0.20, 0.10 and a seed with tied founders.
	for i, seed := range g.Seeds {
		fam := okFamily(0, 0, []float64{0.30, 0.20, 0.10, 0}[i])
		if i == 3 {
			fam = analysis.FamilyResult{Founders: [2]float64{0.5, 0.5}, Tied: true,
				Contrast: analysis.Contrast{EligibleA: 1, EligibleB: 1, OK: true}, Reason: analysis.ReasonTied}
		}
		runs = append(runs, handRun(seed, 0.85, fam))
	}
	// Founders deeper in 3 of the 4 measured lines of the feedback runs: exactly three quarters is not more than three quarters.
	deep := func(deeper bool) analysis.DepthRecord {
		d := analysis.Depth{OK: true, All: 0.9, FounderMean: 0.7, FounderDeeper: true}
		if !deeper {
			d.FounderMean, d.FounderDeeper = 1.1, false
		}
		return analysis.DepthRecord{Measured: true, Depth: d}
	}
	runs[4].Outcome.Depth = []analysis.DepthRecord{deep(true), deep(true)}
	runs[5].Outcome.Depth = []analysis.DepthRecord{deep(true), deep(false)}
	runs[6].Outcome.Depth = []analysis.DepthRecord{{Reason: analysis.DepthNotDiluted}, {Reason: analysis.DepthEnded}}

	data, err := summaryJSON(g, plan{Seconds: 600, Observe: 1, MinBlobs: 8}, runs, 7, 100)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := summaryJSON(g, plan{Seconds: 600, Observe: 1, MinBlobs: 8}, runs, 7, 100)
	if !bytes.Equal(data, again) {
		t.Error("the summary of the same runs differs between calls")
	}
	var s summary
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	if s.Runs != 8 || len(s.Conditions) != 2 || len(s.Comparisons) != 1 {
		t.Fatalf("shape: %d runs, %d conditions, %d comparisons", s.Runs, len(s.Conditions), len(s.Comparisons))
	}
	passive, feedback := s.Conditions[0], s.Conditions[1]
	if passive.Feedback != 0 || feedback.Feedback != 0.85 || passive.Runs != 4 {
		t.Errorf("conditions: %+v %+v", passive.Feedback, feedback.Feedback)
	}
	if passive.Family.Eligible != 3 || passive.Family.Missing[analysis.ReasonLost] != 1 || passive.Family.Hits != 0 {
		t.Errorf("passive family summary: %+v", passive.Family)
	}
	if feedback.Family.Eligible != 3 || feedback.Family.Tied != 1 || feedback.Family.Missing[analysis.ReasonTied] != 1 ||
		feedback.Family.Hits != 2 || feedback.Family.MeanOriented < 0.1999 || feedback.Family.MeanOriented > 0.2001 {
		t.Errorf("feedback family summary: %+v", feedback.Family)
	}
	// Excess over the passive run of the same seed: 0.25, 0.15, 0.05; one reaches 0.20.
	e := s.Comparisons[0].Excess
	if e.Seeds != 4 || e.Paired != 3 || e.PairedHits != 1 || e.PairedMean < 0.1499 || e.PairedMean > 0.1501 {
		t.Errorf("excess: %+v", e)
	}
	if feedback.Retention.Lines != 6 || feedback.Retention.Gels != 4 || feedback.Retention.Deeper != 3 ||
		feedback.Retention.Missing[analysis.DepthEnded] != 1 || feedback.Retention.Supported {
		t.Errorf("retention: %+v", feedback.Retention)
	}
	if s.Target != 0.20 || s.Bath != network.BathPreference(g.Base.Ions) || s.Seconds != 600 || s.Resamples != 100 || s.BootstrapSeed != 7 {
		t.Errorf("settings: %+v", s)
	}
	// The sister comparison is made for each weight, undecided without pairs.
	if c := s.Comparisons[0]; len(c.Sisters) != 3 || len(c.UndecidedWeights) != 3 || len(c.OverlapWeights) != 0 {
		t.Errorf("sister comparison without pairs: %+v", c)
	}
	// The keys the coordinator reads.
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"protocol", "go_version", "platform", "params", "grid", "seconds", "observe_s", "min_blobs",
		"bath_tight_fraction", "target", "readout_weights", "bootstrap_seed", "bootstrap_resamples", "runs", "conditions", "comparisons"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("summary.json has no key %q", k)
		}
	}
}

func TestSimulateObservesAtTheEnd(t *testing.T) {
	// An interval that does not divide the duration still ends with an observation.
	p := network.DefaultParams()
	p.Blobs, p.FounderBlobs = 120, 20
	r, err := simulate(p, plan{Seconds: 1, Observe: 0.4, MinBlobs: MinBlobs}, realWorld)
	if err != nil {
		t.Fatal(err)
	}
	if r.Observations != 4 { // 0, 0.4, 0.8, 1.0
		t.Errorf("%d observations, want 4", r.Observations)
	}
	if got := r.Final.Time; got < 0.999 || got > 1.001 {
		t.Errorf("final time %v", got)
	}
}

func TestBathNeutralFlagReachesTheDocumentAndSummary(t *testing.T) {
	var out, errOut bytes.Buffer
	args := append([]string{"run", "-seed", "900", "-bath-neutral"}, small...)
	if code := dispatch(args, &out, &errOut, realWorld); code != 0 {
		t.Fatal(errOut.String())
	}
	var doc runDocument
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil || !doc.BathNeutral {
		t.Fatalf("bath_neutral not in the document: %v", err)
	}
	dir := filepath.Join(t.TempDir(), "e")
	if code := dispatch(ensembleArgs(dir, "2", "-bath-neutral", "-seeds", "900"), &out, &errOut, realWorld); code != 0 {
		t.Fatal(errOut.String())
	}
	var s summary
	data, _ := os.ReadFile(filepath.Join(dir, "summary.json"))
	if err := json.Unmarshal(data, &s); err != nil || !s.BathNeutral {
		t.Fatalf("bath_neutral not in the summary: %v", err)
	}
}

// The counts the protocol's clarifications ask for are in summary.json, per
// condition, beside the keys that were there before.
func TestSummaryCarriesTheClarifiedCounts(t *testing.T) {
	g := grid{Base: network.DefaultParams(), Seeds: []uint64{900, 901}, Feedback: []float64{0}, Founders: []int{0}}
	g.Base.TightStrength = 1
	a := handRun(900, 0, okFamily(0, 0, 0.1))
	b := handRun(901, 0, okFamily(0, 0, 0.1))
	a.Outcome.Mergers = analysis.MergerKinds{FounderWithBath: 3, AWithB: 1, MixedGel: 2, BathOnly: 4, Other: 1}
	b.Outcome.Mergers = analysis.MergerKinds{FounderWithBath: 1, BathOnly: 1}
	a.Outcome.EligibleGenerations = []int{2, 4}
	b.Outcome.EligibleGenerations = []int{6}
	a.Outcome.Foreign = analysis.Foreign{Gels: 1, Blobs: 3}
	b.Outcome.Foreign = analysis.Foreign{Gels: 2, Blobs: 5}
	a.Outcome.Partitions = []analysis.Partition{
		{Qualifies: true, Used: true},
		{Qualifies: true, Used: true, Further: [2]int{2, 1}},
		{Qualifies: true, Lost: [2]int{0, 4}},
		{Qualifies: true, Further: [2]int{1, 0}, Lost: [2]int{1, 0}},
		{Further: [2]int{9, 9}}, // not qualifying: left out of the counts of qualifying splits
	}
	a.Outcome.Depth = []analysis.DepthRecord{
		{Measured: true, Time: 10, Mergers: 0, Depth: analysis.Depth{OK: true}},
		{Measured: true, Time: 40, Mergers: 3, Depth: analysis.Depth{OK: true}},
	}
	b.Outcome.Depth = []analysis.DepthRecord{{Measured: true, Time: 25, Mergers: 1, Depth: analysis.Depth{OK: true}}, {Reason: analysis.DepthEnded}}
	a.Outcome.Sisters = []analysis.SisterRecord{
		{Time: 10, Poor: analysis.Followed{End: analysis.EndMerge, Time: 10}},
		{Time: 20, Poor: analysis.Followed{End: analysis.EndSplit, Time: 50}},
	}
	b.Outcome.Sisters = []analysis.SisterRecord{{Time: 5, Poor: analysis.Followed{End: analysis.EndOfRun, Time: 600}}}

	data, err := summaryJSON(g, plan{Seconds: 600, Observe: 1, MinBlobs: 8}, []run{a, b}, 7, 50)
	if err != nil {
		t.Fatal(err)
	}
	var s summary
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	c := s.Conditions[0]
	if want := (analysis.MergerKinds{FounderWithBath: 4, AWithB: 1, MixedGel: 2, BathOnly: 5, Other: 1}); c.Mergers != want || c.Mergers.Total() != 13 {
		t.Errorf("mergers: %+v", c.Mergers)
	}
	if want := (analysis.Range{N: 3, Min: 2, Median: 4, Max: 6}); c.EligibleSplits != want {
		t.Errorf("eligible splits: %+v", c.EligibleSplits)
	}
	if c.Foreign != (analysis.Foreign{Gels: 3, Blobs: 8}) {
		t.Errorf("foreign: %+v", c.Foreign)
	}
	if want := (analysis.PartitionAccounting{Splits: 5, Qualifying: 4, TwoLargest: 1, Further: 1, Lost: 1, FurtherAndLost: 1,
		WithFurther: 2, UsedWithFurther: 1, FurtherBlobs: 4}); c.Accounting != want {
		t.Errorf("accounting: %+v", c.Accounting)
	}
	if want := (analysis.Range{N: 3, Min: 10, Median: 25, Max: 40}); c.Retention.MeasurementTime != want {
		t.Errorf("measurement time: %+v", c.Retention.MeasurementTime)
	}
	if want := (analysis.Range{N: 3, Min: 0, Median: 1, Max: 3}); c.Retention.MergersBefore != want {
		t.Errorf("mergers before: %+v", c.Retention.MergersBefore)
	}
	want := analysis.PoorSummary{Pairs: 3, Ends: analysis.PoorEnds{Split: 1, Merge: 1, EndOfRun: 1}, ReadAtSplit: 1,
		FollowTime: analysis.Range{N: 3, Min: 0, Median: 30, Max: 595}}
	if c.CorePoor != want {
		t.Errorf("core-poor records: %+v", c.CorePoor)
	}
	// The new keys sit beside the old ones in the condition.
	var doc struct {
		Conditions []map[string]json.RawMessage `json:"conditions"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"founders", "feedback", "tight_strength", "runs", "events", "median_of_median_gel_blobs", "retention_by_position",
		"partition_at_splits", "family_contrast", "core_poor_sisters",
		"mergers_by_kind", "eligible_gel_splits", "partition_accounting", "core_poor_sister_records", "foreign_founder_material"} {
		if _, ok := doc.Conditions[0][k]; !ok {
			t.Errorf("condition has no key %q", k)
		}
	}
}
