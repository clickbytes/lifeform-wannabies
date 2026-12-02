package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/export"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// request is one decoded line of batch input: {"inputs": {...}, "instrument": {...}}.
// A missing object, or a missing key inside one, takes the model's default.
type request struct {
	params     chamber.Params
	instrument observe.Instrument
	// wrongType names the inputs whose JSON value did not have the type of the
	// field. Each now holds a value that the model packages reject.
	wrongType []string
}

type rejection struct {
	Error string `json:"error"`
}

// compactFrame keeps the scalars of a frame and the identity of its particles.
type compactFrame struct {
	Step      int      `json:"step"`
	Free      float64  `json:"free"`
	Ions      float64  `json:"ions"`
	Shear     float64  `json:"shear"`
	Contrast  *float64 `json:"contrast"`
	Passive   *float64 `json:"passive"`
	Excess    *float64 `json:"excess"`
	EligibleA int      `json:"eligible_a"`
	EligibleB int      `json:"eligible_b"`
	Count     int      `json:"count"`
	IDs       []int    `json:"ids"`
}

// compactObservation keeps the camera totals, the number of spots in each
// exposure and the readout of the last frame.
type compactObservation struct {
	ReferenceUM float64            `json:"reference_um"`
	Possible    int                `json:"possible"`
	Resolved    int                `json:"resolved"`
	Exposures   int                `json:"exposures"`
	Splits      int                `json:"splits"`
	Bracketed   int                `json:"bracketed"`
	SpotCounts  []int              `json:"spot_counts"`
	Readout     observe.Readout    `json:"readout"`
	Conditions  observe.Instrument `json:"conditions"`
}

// compactRecord is a run without per-particle state, for comparing many runs
// cheaply. parity.py derives the same record from the Python document.
type compactRecord struct {
	Summary        chamber.Summary    `json:"summary"`
	FounderPacking [2]*float64        `json:"founder_packing"`
	Events         []chamber.Event    `json:"events"`
	Frames         []compactFrame     `json:"frames"`
	Observation    compactObservation `json:"observation"`
	Inputs         chamber.Params     `json:"inputs"`
}

func compact(doc export.Document) compactRecord {
	frames := make([]compactFrame, 0, len(doc.Frames))
	for _, f := range doc.Frames {
		ids := make([]int, 0, len(f.Particles))
		for _, p := range f.Particles {
			ids = append(ids, p.ID)
		}
		frames = append(frames, compactFrame{
			Step: f.Step, Free: f.Free, Ions: f.Ions, Shear: f.Shear,
			Contrast: f.Contrast, Passive: f.Passive, Excess: f.Excess,
			EligibleA: f.EligibleA, EligibleB: f.EligibleB,
			Count: len(f.Particles), IDs: ids,
		})
	}
	obs := doc.Observation
	counts := []int{}
	for _, f := range obs.Frames {
		if f.Spots != nil {
			counts = append(counts, len(f.Spots))
		}
	}
	var last observe.Readout
	if n := len(obs.Frames); n > 0 {
		last = obs.Frames[n-1].Readout
	}
	return compactRecord{
		Summary:        doc.Summary,
		FounderPacking: doc.FounderPacking,
		Events:         doc.Events,
		Frames:         frames,
		Observation: compactObservation{
			ReferenceUM: obs.ReferenceUM,
			Possible:    obs.Possible,
			Resolved:    obs.Resolved,
			Exposures:   obs.Exposures,
			Splits:      obs.Splits,
			Bracketed:   obs.Bracketed,
			SpotCounts:  counts,
			Readout:     last,
			Conditions:  obs.Conditions,
		},
		Inputs: doc.Inputs,
	}
}

// decodeRequest reads a line with exact, case-sensitive key names. Like the
// web query of app.py, it rejects a key it does not know and a repeated key
// before any value is looked at.
func decodeRequest(line []byte) (request, error) {
	req := request{params: chamber.DefaultParams(), instrument: observe.DefaultInstrument()}
	if err := checkJSON(line); err != nil {
		return req, fmt.Errorf("a request must be one JSON object: %w", err)
	}
	groups, err := members(line, "a request")
	if err != nil {
		return req, err
	}
	for _, group := range groups {
		var wrong []string
		switch group.key {
		case "inputs":
			wrong, err = overlay("inputs", group.value, &req.params)
		case "instrument":
			wrong, err = overlay("instrument", group.value, &req.instrument)
		default:
			err = fmt.Errorf("%s: a request has no key %q", unexpectedInput, group.key)
		}
		if err != nil {
			return req, err
		}
		req.wrongType = append(req.wrongType, wrong...)
	}
	return req, nil
}

func answer(line []byte, compactDetail bool) (any, error) {
	req, err := decodeRequest(line)
	if err != nil {
		return nil, err
	}
	// The model inputs are validated before the instrument settings, as in app.py.
	doc, err := export.Build(req.params, req.instrument)
	if err != nil {
		return nil, err
	}
	if len(req.wrongType) > 0 {
		// Reached only if a model package stops checking a field.
		return nil, fmt.Errorf("%s has a value of the wrong type", req.wrongType[0])
	}
	if compactDetail {
		return compact(doc), nil
	}
	return doc, nil
}

func batchCommand(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("batch", flag.ContinueOnError)
	fs.SetOutput(stderr)
	detail := fs.String("detail", "full", "answer with the `full` export document or a compact record")
	if code, ok := parseFlags(fs, args); !ok {
		return code
	}
	if *detail != "full" && *detail != "compact" {
		fmt.Fprintf(stderr, "chamber-run batch: --detail must be full or compact, not %q\n", *detail)
		return 2
	}
	in := bufio.NewReader(stdin)
	out := bufio.NewWriterSize(stdout, 1<<20)
	first := true
	for {
		line, readErr := in.ReadBytes('\n')
		if first {
			line = bytes.TrimPrefix(line, []byte("\xef\xbb\xbf"))
			first = false
		}
		// A blank line is not a request and gets no answer.
		if line = bytes.TrimSpace(line); len(line) > 0 {
			result, err := answer(line, *detail == "compact")
			if err != nil {
				result = rejection{Error: err.Error()}
			}
			if err := writeJSON(out, result); err != nil {
				return fail(stderr, err)
			}
			if err := out.Flush(); err != nil {
				return fail(stderr, err)
			}
		}
		if readErr == io.EOF {
			return 0
		}
		if readErr != nil {
			return fail(stderr, readErr)
		}
	}
}
