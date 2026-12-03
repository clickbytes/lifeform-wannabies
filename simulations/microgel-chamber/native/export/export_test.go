package export

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	microgel "github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

// topLevelKeys lists the keys of a marshalled document in the order written.
func topLevelKeys(t *testing.T, doc Document) []string {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key.(string))
	}
	return keys
}

func TestDocumentKeysFollowThePythonRunResponse(t *testing.T) {
	// The order in which app.py builds the /run response, then the native-only keys.
	python := []string{
		"summary", "founder_packing", "frames", "events", "observation", "inputs",
		"profiles", "steps", "target", "model_sha256", "source_sha256",
	}
	if got, want := topLevelKeys(t, Document{}), append(python[:len(python):len(python)], "implementation"); !reflect.DeepEqual(got, want) {
		t.Errorf("reference run keys\n got %v\nwant %v", got, want)
	}
	live := Document{Schedule: []chamber.ScheduleEntry{{Step: 40}}}
	if got, want := topLevelKeys(t, live), append(python[:len(python):len(python)], "implementation", "schedule"); !reflect.DeepEqual(got, want) {
		t.Errorf("live run keys\n got %v\nwant %v", got, want)
	}
}

func TestSizeCheckCopiesTheSavedAccuracyReport(t *testing.T) {
	var saved struct {
		Size struct {
			MAEUM float64            `json:"mae_um"`
			Worst map[string]float64 `json:"worst"`
		} `json:"size"`
	}
	if err := json.Unmarshal(microgel.AccuracyJSON, &saved); err != nil {
		t.Fatal(err)
	}
	check, err := SizeCheck()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(check)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		MAEUM float64            `json:"mae_um"`
		Worst map[string]float64 `json:"worst"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	// app.py copies mae_um and the whole worst row, so no key of that row may be dropped.
	if got.MAEUM != saved.Size.MAEUM || !reflect.DeepEqual(got.Worst, saved.Size.Worst) || len(got.Worst) == 0 {
		t.Errorf("size check %+v, saved %+v", got, saved.Size)
	}
}
