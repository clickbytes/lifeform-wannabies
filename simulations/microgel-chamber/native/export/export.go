// Package export builds the native run document. Its JSON matches the /run
// response of app.py key for key, so one comparison script and one set of
// readers serve both implementations. Native-only keys are implementation and,
// for a live run, schedule.
package export

import (
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/debug"

	microgel "github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// Implementation identifies the program that produced a document.
type Implementation struct {
	Language string `json:"language"`
	Go       string `json:"go"`
	Revision string `json:"vcs_revision,omitempty"`
	Modified bool   `json:"vcs_modified,omitempty"`
}

// Document is a recorded run with its observation and provenance.
type Document struct {
	chamber.Result
	Observation    observe.Observation     `json:"observation"`
	Inputs         chamber.Params          `json:"inputs"`
	Profiles       []string                `json:"profiles"`
	Steps          int                     `json:"steps"`
	Target         float64                 `json:"target"`
	ModelSHA256    string                  `json:"model_sha256"`
	SourceSHA256   map[string]string       `json:"source_sha256"`
	Implementation Implementation          `json:"implementation"`
	Schedule       []chamber.ScheduleEntry `json:"schedule,omitempty"`
}

// SizeCheck reads the held-out size error from the embedded accuracy.json.
func SizeCheck() (*observe.SizeCheck, error) {
	var report struct {
		Size observe.SizeCheck `json:"size"`
	}
	if err := json.Unmarshal(microgel.AccuracyJSON, &report); err != nil {
		return nil, fmt.Errorf("accuracy.json: %w", err)
	}
	return &report.Size, nil
}

func implementation() Implementation {
	out := Implementation{Language: "go", Go: runtime.Version()}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				out.Revision = s.Value
			case "vcs.modified":
				out.Modified = s.Value == "true"
			}
		}
	}
	return out
}

// FromRun assembles a document from a recorded run. The schedule is empty for
// a reference run and holds the live changes otherwise.
func FromRun(p chamber.Params, in observe.Instrument, run chamber.Result, schedule []chamber.ScheduleEntry) (Document, error) {
	obs, err := observe.Observe(run, in)
	if err != nil {
		return Document{}, err
	}
	if obs.SizeCheck, err = SizeCheck(); err != nil {
		return Document{}, err
	}
	hashes := microgel.SourceSHA256()
	return Document{
		Result:         run,
		Observation:    obs,
		Inputs:         p,
		Profiles:       chamber.Profiles,
		Steps:          chamber.Steps,
		Target:         chamber.Target,
		ModelSHA256:    hashes["model.py"],
		SourceSHA256:   hashes,
		Implementation: implementation(),
		Schedule:       schedule,
	}, nil
}

// Build runs the reference model for the inputs and returns its document.
func Build(p chamber.Params, in observe.Instrument) (Document, error) {
	run, err := chamber.Run(p)
	if err != nil {
		return Document{}, err
	}
	return FromRun(p, in, run, nil)
}
