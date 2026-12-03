package ui

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/export"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/internal/fixture"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// Recording is a run read from a file together with the observation that was
// stored beside it.
type Recording struct {
	Name        string
	Params      chamber.Params
	Instrument  observe.Instrument
	Run         chamber.Result
	Observation observe.Observation
	Schedule    []chamber.ScheduleEntry
}

// LoadRecording reads a recorded run. The argument is either a path or the
// name of a reference case under native/testdata/full, such as
// "default-seed7". A file may be a reference case (keys inputs, instrument,
// run, observation) or an exported run from the browser or the native window
// (frames and events at the top level), plain or gzip-compressed.
func LoadRecording(nameOrPath string) (Recording, error) {
	path := nameOrPath
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		if strings.ContainsAny(nameOrPath, `/\`) {
			return Recording{}, fmt.Errorf("recorded run %q: no such file", nameOrPath)
		}
		path = filepath.Join(fixture.Dir(), "full", nameOrPath+".json.gz")
		if _, err := os.Stat(path); err != nil {
			return Recording{}, fmt.Errorf("recorded run %q: neither a file nor a reference case", nameOrPath)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Recording{}, err
	}
	rec, err := DecodeRecording(raw)
	if err != nil {
		return Recording{}, fmt.Errorf("%s: %w", path, err)
	}
	rec.Name = strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".gz"), ".json")
	return rec, nil
}

// DecodeRecording parses the bytes of a recorded run.
func DecodeRecording(raw []byte) (Recording, error) {
	if len(raw) >= 2 && raw[0] == 0x1f && raw[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return Recording{}, err
		}
		if raw, err = io.ReadAll(zr); err != nil {
			return Recording{}, err
		}
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return Recording{}, err
	}
	var rec Recording
	switch {
	case keys["run"] != nil:
		var c fixture.Case
		if err := json.Unmarshal(raw, &c); err != nil {
			return Recording{}, err
		}
		rec = Recording{Params: c.Inputs, Instrument: c.Instrument, Run: c.Run, Observation: c.Observation}
	case keys["frames"] != nil && keys["observation"] != nil && keys["inputs"] != nil:
		var d export.Document
		if err := json.Unmarshal(raw, &d); err != nil {
			return Recording{}, err
		}
		rec = Recording{
			Params: d.Inputs, Instrument: d.Observation.Conditions, Run: d.Result,
			Observation: d.Observation, Schedule: d.Schedule,
		}
	default:
		return Recording{}, errors.New("not a recorded run: expected the keys run, or frames with observation and inputs")
	}
	if len(rec.Run.Frames) == 0 {
		return Recording{}, errors.New("the recording holds no frames")
	}
	if len(rec.Observation.Frames) != len(rec.Run.Frames) {
		return Recording{}, fmt.Errorf("the recording holds %d frames but %d observed frames",
			len(rec.Run.Frames), len(rec.Observation.Frames))
	}
	return rec, nil
}

// CameraExposure is one exposure of the camera export.
type CameraExposure struct {
	Step  int            `json:"step"`
	Spots []observe.Spot `json:"spots"`
}

// CameraExport is the anonymous detection file, with the structure of the
// browser view's "Export camera detections" download.
type CameraExport struct {
	FieldUM         [2]float64       `json:"field_um"`
	Cadence         int              `json:"cadence"`
	DiameterFloorUM float64          `json:"diameter_floor_um"`
	Frames          []CameraExposure `json:"frames"`
}

// CameraDetections lists the exposures of an observation without particle IDs.
func CameraDetections(o observe.Observation) CameraExport {
	out := CameraExport{
		FieldUM: o.FieldUM, Cadence: o.Conditions.Cadence,
		DiameterFloorUM: o.Conditions.DiameterFloor, Frames: []CameraExposure{},
	}
	for step, f := range o.Frames {
		if f.Spots != nil {
			out.Frames = append(out.Frames, CameraExposure{Step: step, Spots: f.Spots})
		}
	}
	return out
}

// RunFileName is the name of an exported run.
func RunFileName(seed int) string { return "microgel-chamber-seed-" + strconv.Itoa(seed) + ".json" }

// CameraFileName is the name of the exported camera detections.
const CameraFileName = "camera-detections.json"

// ErrRecordedExport explains why a recorded run is not exported again.
var ErrRecordedExport = errors.New("a recorded run is not exported again: its file already is the record")

func writeJSON(dir, name string, v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// ExportRun writes the run document as compact JSON into dir and returns the
// path. A live run includes its schedule of changes. A recorded run is refused,
// because the native document would name this program as its origin.
func (s *Session) ExportRun(dir string) (string, error) {
	if !s.Loaded() {
		return "", errors.New("no run to export")
	}
	if s.mode == ModeRecorded {
		return "", ErrRecordedExport
	}
	doc, err := export.FromRun(s.params, s.instrument, s.run, s.schedule)
	if err != nil {
		return "", err
	}
	return writeJSON(dir, RunFileName(s.params.Seed), doc)
}

// ExportCamera writes the anonymous camera detections into dir and returns the path.
func (s *Session) ExportCamera(dir string) (string, error) {
	if !s.Loaded() || s.obs == nil {
		return "", errors.New("no observation to export")
	}
	return writeJSON(dir, CameraFileName, CameraDetections(*s.obs))
}
