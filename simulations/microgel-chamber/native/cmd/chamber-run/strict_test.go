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

// answerError runs one batch line and returns the error it is answered with, or "" for a run.
func answerError(t *testing.T, line string) string {
	t.Helper()
	var out, errs bytes.Buffer
	if code := dispatch([]string{"batch", "--detail", "compact"}, strings.NewReader(line+"\n"), &out, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	var got rejection
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	return got.Error
}

func TestKeysAreCaseSensitiveAndNotRepeated(t *testing.T) {
	for _, line := range []string{
		`{"inputs":{"SEED":5}}`,
		`{"inputs":{"Seed":5}}`,
		`{"inputs":{"seed":3,"Seed":9}}`,
		`{"inputs":{"seed":3,"seed":9}}`,
		`{"INPUTS":{}}`,
		`{"instrument":{"CADENCE":4}}`,
		`{"instrument":{"Core_Weight":3.0}}`,
	} {
		if msg := answerError(t, line); !strings.Contains(msg, unexpectedInput) {
			t.Errorf("%s: answered %q, want %q", line, msg, unexpectedInput)
		}
	}
}

func TestNullIsNotARequestOrASchedule(t *testing.T) {
	if msg := answerError(t, `null`); !strings.Contains(msg, "must be a JSON object") {
		t.Errorf("null request: %q", msg)
	}
	path := filepath.Join(t.TempDir(), "schedule.json")
	if err := os.WriteFile(path, []byte("null\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if code := dispatch([]string{"run", "--schedule", path}, nil, &out, &errs); code != 1 || out.Len() != 0 ||
		!strings.Contains(errs.String(), "expected a JSON array of schedule entries") {
		t.Errorf("null schedule: exit %d, stdout %d bytes, stderr %q", code, out.Len(), errs.String())
	}
	if err := os.WriteFile(path, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errs.Reset()
	if code := dispatch([]string{"run", "--summary", "--schedule", path}, nil, &out, &errs); code != 0 {
		t.Errorf("empty schedule: exit %d, stderr %q", code, errs.String())
	}
}

func TestScheduleEntryKeysAreExactAndSingle(t *testing.T) {
	for _, body := range []string{
		`[{"step":40,"ions":0.2,"IONS":0.9,"shear":0.65,"exchange":0.65,"feedback":0.85}]`,
		`[{"step":40,"IONS":0.2,"shear":0.65,"exchange":0.65,"feedback":0.85}]`,
		`[{"step":40,"ions":0.2,"ions":0.3,"shear":0.65,"exchange":0.65,"feedback":0.85}]`,
		`[{"Step":40,"ions":0.2,"shear":0.65,"exchange":0.65,"feedback":0.85}]`,
	} {
		if _, err := parseSchedule([]byte(body)); err == nil {
			t.Errorf("%s: accepted", body)
		}
	}
}

func TestIntegerAndNumberFlagsAreDecimalOnly(t *testing.T) {
	for _, args := range [][]string{
		{"run", "--seed", "0x10"}, {"run", "--seed", "1_0"}, {"run", "--seed", "0b11"}, {"run", "--seed", "0o7"},
		{"run", "--founders", "0x1"}, {"run", "--profile", "1_0"}, {"run", "--cooperativity", "0x2"},
		{"run", "--cadence", "0x4"}, {"run", "--ions", "0x1p-1"}, {"run", "--shear", "1_0"},
	} {
		var out, errs bytes.Buffer
		if code := dispatch(args, nil, &out, &errs); code != 2 || out.Len() != 0 {
			t.Errorf("%v: exit %d, stdout %d bytes, stderr %q", args, code, out.Len(), errs.String())
		}
	}
	// 010 is ten, as in the web query: the exported inputs state it.
	var out, errs bytes.Buffer
	if code := dispatch([]string{"run", "--seed", "010", "--cadence", "010"}, nil, &out, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	var doc struct {
		Inputs      chamber.Params `json:"inputs"`
		Observation struct {
			Conditions observe.Instrument `json:"conditions"`
		} `json:"observation"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil || doc.Inputs.Seed != 10 || doc.Observation.Conditions.Cadence != 10 {
		t.Errorf("seed %d, cadence %d, %v", doc.Inputs.Seed, doc.Observation.Conditions.Cadence, err)
	}
}

func TestReplayExportsTheScheduleInAppliedOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schedule.json")
	body := `[{"step":80,"ions":0.5,"shear":0.5,"exchange":0.5,"feedback":0.5},` +
		`{"step":20,"ions":0.9,"shear":0.9,"exchange":0.9,"feedback":0.9},` +
		`{"step":20,"ions":0.1,"shear":0.1,"exchange":0.1,"feedback":0.1}]`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := replay(chamber.DefaultParams(), observe.DefaultInstrument(), path)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range doc.Schedule {
		got = append(got, strconv.Itoa(e.Step)+":"+strconv.FormatFloat(e.Ions, 'g', -1, 64))
	}
	if want := "20:0.9 20:0.1 80:0.5"; strings.Join(got, " ") != want {
		t.Errorf("schedule %v, want %s", got, want)
	}
}

func TestWrongTypesGetThePythonMessages(t *testing.T) {
	for line, want := range map[string]string{
		`{"inputs":{"seed":7.0}}`:                                         "seed must be an integer from 0 to 1000000",
		`{"inputs":{"seed":"7"}}`:                                         "seed must be an integer from 0 to 1000000",
		`{"inputs":{"seed":true}}`:                                        "seed must be an integer from 0 to 1000000",
		`{"inputs":{"seed":null}}`:                                        "seed must be an integer from 0 to 1000000",
		`{"inputs":{"seed":1e3}}`:                                         "seed must be an integer from 0 to 1000000",
		`{"inputs":{"ions":"0.5"}}`:                                       "ions must be a number from 0 to 1",
		`{"inputs":{"shear":null}}`:                                       "shear must be a number from 0 to 1",
		`{"inputs":{"exchange":[1]}}`:                                     "exchange must be a number from 0 to 1",
		`{"inputs":{"feedback":true}}`:                                    "feedback must be a number from 0 to 1",
		`{"inputs":{"founders":1.0}}`:                                     "founders must be 0 or 1",
		`{"inputs":{"profile":"1"}}`:                                      "unknown chamber forcing profile",
		`{"inputs":{"cooperativity":2.0}}`:                                "recruitment exponent must be 1, 2, 4 or 8",
		`{"instrument":{"cadence":4.0}}`:                                  "camera cadence must be an integer from 1 to 40",
		`{"instrument":{"cadence":"4"}}`:                                  "camera cadence must be an integer from 1 to 40",
		`{"instrument":{"cadence":true}}`:                                 "camera cadence must be an integer from 1 to 40",
		`{"inputs":{"ions":1.5},"instrument":{"cadence":4.0}}`:            "ions must be a number from 0 to 1",
		`{"inputs":{"seed":7.0,"ions":"x"},"instrument":{"cadence":4.0}}`: "ions must be a number from 0 to 1",
	} {
		if msg := answerError(t, line); !strings.Contains(msg, want) {
			t.Errorf("%s: answered %q, want it to contain %q", line, msg, want)
		}
	}
	// Python has no message for these (a TypeError, or True counted as 1). They are still rejected.
	for _, line := range []string{
		`{"instrument":{"diameter_floor":true}}`, `{"instrument":{"core_weight":true}}`,
		`{"instrument":{"temperature":"22"}}`, `{"instrument":{"ph":null}}`,
	} {
		if msg := answerError(t, line); msg == "" {
			t.Errorf("%s: accepted", line)
		}
	}
}
