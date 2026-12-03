package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

func TestPyReprMatchesPythonStr(t *testing.T) {
	tenth, fifth := 0.1, 0.2 // variables, so the sum is rounded like a Python float
	for x, want := range map[float64]string{
		0.0: "0.0", 0.85: "0.85", 1: "1.0", -2.5: "-2.5", 0.0001: "0.0001", 0.00001: "1e-05",
		1e15: "1000000000000000.0", 1e16: "1e+16", 1.5e-7: "1.5e-07", tenth + fifth: "0.30000000000000004",
	} {
		if got := pyRepr(x); got != want {
			t.Errorf("pyRepr(%v) = %q, want %q", x, got, want)
		}
	}
}

func TestExactMeanRoundsOnce(t *testing.T) {
	// statistics.mean([0.1, 0.2, 0.3]) is 0.2. A float sum divided by three gives 0.20000000000000004.
	if got := exactMean([]float64{0.1, 0.2, 0.3}); got != 0.2 {
		t.Errorf("exactMean = %v, want 0.2", got)
	}
	// statistics.mean([1e16, 1.0, -1e16]) keeps the 1.0 that a float sum loses.
	if got := exactMean([]float64{1e16, 1.0, -1e16}); got != 1.0/3.0 {
		t.Errorf("exactMean = %v, want %v", got, 1.0/3.0)
	}
	if got := strconv.FormatFloat(exactMean([]float64{-1e-9}), 'f', 6, 64); got != "-0.000000" {
		t.Errorf("formatted mean = %q, want the sign Python prints", got)
	}
}

func TestRequestDefaultsAndStrictKeys(t *testing.T) {
	req, err := decodeRequest([]byte(`{}`))
	if err != nil || req.params != chamber.DefaultParams() || req.instrument != observe.DefaultInstrument() || len(req.wrongType) != 0 {
		t.Fatalf("empty request: %+v %v", req, err)
	}
	req, err = decodeRequest([]byte(`{"inputs":{"seed":2,"ions":1},"instrument":{"cadence":1}}`))
	want, optics := chamber.DefaultParams(), observe.DefaultInstrument()
	want.Seed, want.Ions, optics.Cadence = 2, 1, 1
	if err != nil || req.params != want || req.instrument != optics {
		t.Fatalf("partial request: %+v %v", req, err)
	}
	for line, part := range map[string]string{
		`{"inputs":{"sed":2}}`:      unexpectedInput,
		`{"inputs":[1]}`:            "inputs must be a JSON object",
		`{"inputs":null}`:           "inputs must be a JSON object",
		`{"instrument":null}`:       "instrument must be a JSON object",
		`{"input":{}}`:              unexpectedInput,
		`{"inputs":{},"inputs":{}}`: unexpectedInput,
		`{} {}`:                     "request",
		`not json`:                  "request",
		`null`:                      "request must be a JSON object",
		`[]`:                        "request must be a JSON object",
		`7`:                         "request must be a JSON object",
	} {
		if _, err := decodeRequest([]byte(line)); err == nil || !strings.Contains(err.Error(), part) {
			t.Errorf("%s: error %v, want one naming %q", line, err, part)
		}
	}
}

func TestBatchAnswersEveryRequestInOrder(t *testing.T) {
	input := "\xef\xbb\xbf{\"inputs\":{\"sed\":1}}\r\n\nnot json\n{\"instrument\":{\"lens\":2}}"
	var out, errs bytes.Buffer
	if code := dispatch([]string{"batch", "--detail", "compact"}, strings.NewReader(input), &out, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("%d answers for 3 requests: %q", len(lines), out.String())
	}
	for i, part := range []string{"inputs", "request", "instrument"} {
		var got rejection
		if err := json.Unmarshal([]byte(lines[i]), &got); err != nil || !strings.Contains(got.Error, part) {
			t.Errorf("answer %d = %s, want an error naming %q", i, lines[i], part)
		}
	}
}

func TestUsageErrorsExitWithTwo(t *testing.T) {
	for _, args := range [][]string{{}, {"fly"}, {"batch", "--detail", "tiny"}, {"run", "--seed", "x"}, {"run", "extra"}, {"sweep", "--chek"}} {
		var out, errs bytes.Buffer
		if code := dispatch(args, strings.NewReader(""), &out, &errs); code != 2 || errs.Len() == 0 || out.Len() != 0 {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out.String(), errs.String())
		}
	}
}

func TestScheduleFileMustStateEveryCondition(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) string {
		path := filepath.Join(dir, "schedule.json")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	entries, err := readSchedule(write("\xef\xbb\xbf" + `[{"step":40,"ions":0.2,"shear":0.65,"exchange":0.65,"feedback":0.85}]`))
	want := chamber.ScheduleEntry{Step: 40, Conditions: chamber.Conditions{Ions: 0.2, Shear: 0.65, Exchange: 0.65, Feedback: 0.85}}
	if err != nil || len(entries) != 1 || entries[0] != want {
		t.Fatalf("schedule: %+v %v", entries, err)
	}
	if entries, err := readSchedule(write(`[]`)); err != nil || len(entries) != 0 {
		t.Fatalf("empty schedule: %+v %v", entries, err)
	}
	for _, body := range []string{
		`[{"step":40,"ions":0.2}]`,
		`[{"step":40,"ions":null,"shear":0.65,"exchange":0.65,"feedback":0.85}]`,
		`[{"step":40,"ions":0.2,"shear":0.65,"exchange":0.65,"feedback":0.85,"seed":1}]`,
		`{"step":40}`,
	} {
		if _, err := readSchedule(write(body)); err == nil {
			t.Errorf("%s: accepted", body)
		}
	}
}

func TestSweepFileIsFoundFromTheCommandFolder(t *testing.T) {
	path, err := findSweepFile()
	if err != nil {
		t.Fatal(err)
	}
	if !isFile(filepath.Join(filepath.Dir(path), "observation.py")) {
		t.Errorf("found %s, which is not beside the chamber model", path)
	}
}

func TestSweepEqualsTheSavedTable(t *testing.T) {
	var out, errs bytes.Buffer
	if code := dispatch([]string{"sweep", "--check"}, strings.NewReader(""), &out, &errs); code != 0 || out.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errs.String())
	}
	if code := dispatch([]string{"sweep"}, strings.NewReader(""), &out, &errs); code != 0 || strings.Count(out.String(), "\n") != 13 {
		t.Fatalf("exit %d, table %q, stderr %q", code, out.String(), errs.String())
	}
	stale := filepath.Join(t.TempDir(), "sweep.tsv")
	if err := os.WriteFile(stale, []byte(strings.Replace(out.String(), "0.849924", "0.849925", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := dispatch([]string{"sweep", "--check", "--file", stale}, strings.NewReader(""), &out, &errs); code != 1 || !strings.Contains(errs.String(), "line 3") {
		t.Fatalf("stale table: exit %d, stderr %q", code, errs.String())
	}
}

func TestRunPrintsTheDocumentOrOnlyItsSummary(t *testing.T) {
	var whole, summary, errs bytes.Buffer
	flags := []string{"run", "--founders", "1", "--seed", "2", "--ph", "7.7"}
	if code := dispatch(flags, nil, &whole, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	if code := dispatch(append(flags, "--summary"), nil, &summary, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	var doc struct {
		Summary     chamber.Summary `json:"summary"`
		Frames      []chamber.Frame `json:"frames"`
		Observation struct {
			Splits     int                `json:"splits"`
			Conditions observe.Instrument `json:"conditions"`
		} `json:"observation"`
	}
	var only chamber.Summary
	if err := json.Unmarshal(whole.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(summary.Bytes(), &only); err != nil {
		t.Fatal(err)
	}
	// 22 splits is the count tests/test_chamber_observation.py expects from Python for this run.
	if len(doc.Frames) != chamber.Steps+1 || doc.Observation.Splits != 22 || doc.Observation.Conditions.PH != 7.7 || only != doc.Summary {
		t.Errorf("%d frames, %d splits, pH %v, summary %+v against %+v",
			len(doc.Frames), doc.Observation.Splits, doc.Observation.Conditions.PH, only, doc.Summary)
	}
	var out bytes.Buffer
	errs.Reset()
	if code := dispatch([]string{"run", "--ions", "1.5"}, nil, &out, &errs); code != 1 || out.Len() != 0 ||
		errs.String() != "chamber-run: ions must be a number from 0 to 1\n" {
		t.Errorf("invalid input: exit %d, stdout %q, stderr %q", code, out.String(), errs.String())
	}
}

func TestCompactRecordSummarisesTheFullDocument(t *testing.T) {
	line := `{"inputs":{"founders":1,"seed":2},"instrument":{"cadence":10}}` + "\n" + `{"instrument":{"cadence":0}}` + "\n"
	var full, reduced, errs bytes.Buffer
	if code := dispatch([]string{"batch"}, strings.NewReader(line), &full, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	if code := dispatch([]string{"batch", "--detail", "compact"}, strings.NewReader(line), &reduced, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	fullLines, reducedLines := strings.Split(full.String(), "\n"), strings.Split(reduced.String(), "\n")
	if len(fullLines) != 3 || len(reducedLines) != 3 || fullLines[1] != reducedLines[1] ||
		fullLines[1] != `{"error":"camera cadence must be an integer from 1 to 40"}` {
		t.Fatalf("answers: %d and %d lines, second %q and %q", len(fullLines), len(reducedLines), fullLines[1], reducedLines[1])
	}
	var doc struct {
		Summary     chamber.Summary     `json:"summary"`
		Frames      []chamber.Frame     `json:"frames"`
		Observation observe.Observation `json:"observation"`
	}
	var rec compactRecord
	if err := json.Unmarshal([]byte(fullLines[0]), &doc); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(reducedLines[0]), &rec); err != nil {
		t.Fatal(err)
	}
	last := doc.Frames[len(doc.Frames)-1]
	short := rec.Frames[len(rec.Frames)-1]
	if rec.Summary != doc.Summary || len(rec.Frames) != len(doc.Frames) || short.Count != len(last.Particles) ||
		len(short.IDs) != short.Count || short.IDs[0] != last.Particles[0].ID || short.Free != last.Free {
		t.Errorf("compact frames do not follow the document: %+v", short)
	}
	// Steps 0, 10, ..., 160 are exposed at a cadence of 10.
	if len(rec.Observation.SpotCounts) != 17 || rec.Observation.Exposures != 17 || rec.Observation.Conditions.Cadence != 10 ||
		rec.Observation.Readout.Counts != doc.Observation.Frames[len(doc.Observation.Frames)-1].Readout.Counts {
		t.Errorf("compact observation does not follow the document: %+v", rec.Observation)
	}
}

func TestReplayThatRestatesTheConditionsEqualsTheReferenceRun(t *testing.T) {
	p, in := chamber.DefaultParams(), observe.DefaultInstrument()
	p.Founders, p.Seed = 1, 2
	path := filepath.Join(t.TempDir(), "schedule.json")
	if err := os.WriteFile(path, []byte(`[{"step":40,"ions":0.75,"shear":0.65,"exchange":0.65,"feedback":0.85}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	replayed, err := replay(p, in, path)
	if err != nil {
		t.Fatal(err)
	}
	reference, err := chamber.Run(p)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(replayed.Result)
	b, _ := json.Marshal(reference)
	if !bytes.Equal(a, b) || len(replayed.Schedule) != 1 || replayed.Schedule[0].Step != 40 {
		t.Errorf("replayed run differs from the reference run, schedule %+v", replayed.Schedule)
	}
}
