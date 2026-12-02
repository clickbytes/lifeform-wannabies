// Command chamber-run runs the native microgel chamber without a window.
//
// It has three modes: one run, a batch of runs read as JSON Lines, and the
// table that sweep.py writes. parity.py drives the batch mode to compare the
// native model with the Python reference.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/export"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

const usage = `chamber-run runs the native microgel chamber without a window.

Usage:
  chamber-run run [flags]                    one run, printed as the export document
  chamber-run batch [--detail full|compact]  JSON Lines requests on stdin, one answer per line
  chamber-run sweep [--check] [--file PATH]  print or check the table written by sweep.py

Run "chamber-run <command> -h" for the flags of a command.
`

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func dispatch(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run":
		return runCommand(args[1:], stdout, stderr)
	case "batch":
		return batchCommand(args[1:], stdin, stdout, stderr)
	case "sweep":
		return sweepCommand(args[1:], stdout, stderr)
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "chamber-run: unknown command %q\n\n%s", args[0], usage)
	return 2
}

// parseFlags reports whether the command should go on, and the exit code when it should not.
func parseFlags(fs *flag.FlagSet, args []string) (code int, ok bool) {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, false
		}
		return 2, false
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(fs.Output(), "chamber-run %s: unexpected argument %q\n", fs.Name(), fs.Arg(0))
		return 2, false
	}
	return 0, true
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "chamber-run: %v\n", err)
	return 1
}

// writeJSON writes one compact JSON value and a newline.
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func runCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	p, in := chamber.DefaultParams(), observe.DefaultInstrument()
	// Numbers are decimal only, like the web query of app.py: --seed 010 is seed 10.
	fs.Var(decimalFloat{&p.Ions}, "ions", "relative bridging-ion availability, 0 to 1")
	fs.Var(decimalFloat{&p.Shear}, "shear", "relative shear, 0 to 1")
	fs.Var(decimalFloat{&p.Exchange}, "exchange", "relative polymer exchange, 0 to 1")
	fs.Var(decimalFloat{&p.Feedback}, "feedback", "mesh feedback strength, 0 to 1")
	fs.Var(decimalInt{&p.Founders}, "founders", "founder preparation: 0 contrasting, 1 sampled from the common bath")
	fs.Var(decimalInt{&p.Profile}, "profile", fmt.Sprintf("forcing profile index, 0 to %d", len(chamber.Profiles)-1))
	fs.Var(decimalInt{&p.Seed}, "seed", "random seed, 0 to 1000000")
	fs.Var(decimalInt{&p.Cooperativity}, "cooperativity", "recruitment exponent: 1, 2, 4 or 8")
	fs.Var(decimalFloat{&in.Temperature}, "temperature", "incubation temperature of the size reference, °C")
	fs.Var(decimalFloat{&in.PH}, "ph", "pH of the size reference")
	fs.Var(decimalFloat{&in.DiameterFloor}, "diameter-floor", "smallest resolved diameter, 0.1 to 10 µm")
	fs.Var(decimalInt{&in.Cadence}, "cadence", "steps per camera exposure, 1 to 40")
	fs.Var(decimalFloat{&in.CoreWeight}, "core-weight", "readout weight of the old core, 1 to 100")
	schedule := fs.String("schedule", "", "replay the live changes in this JSON `file` (an array of schedule entries)")
	summary := fs.Bool("summary", false, "print only the summary object")
	if code, ok := parseFlags(fs, args); !ok {
		return code
	}
	var doc export.Document
	var err error
	if *schedule == "" {
		doc, err = export.Build(p, in)
	} else {
		doc, err = replay(p, in, *schedule)
	}
	if err != nil {
		return fail(stderr, err)
	}
	var out any = doc
	if *summary {
		out = doc.Summary
	}
	if err := writeJSON(stdout, out); err != nil {
		return fail(stderr, err)
	}
	return 0
}

// replay runs the schedule in a file to the last step. The chamber records each
// change as it applies it, so the exported schedule is in applied order: by
// step, and in file order within a step.
func replay(p chamber.Params, in observe.Instrument, path string) (export.Document, error) {
	entries, err := readSchedule(path)
	if err != nil {
		return export.Document{}, err
	}
	c, err := chamber.Replay(p, entries, chamber.Steps)
	if err != nil {
		return export.Document{}, err
	}
	return export.FromRun(p, in, c.Result(), c.Schedule())
}

func readSchedule(path string) ([]chamber.ScheduleEntry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	entries, err := parseSchedule(bytes.TrimSpace(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return entries, nil
}

var scheduleKeys = []string{"step", "ions", "shear", "exchange", "feedback"}

// parseSchedule reads an array of schedule entries. Every entry states its step
// and all four conditions once, under exactly those names: a condition left
// out, or read from a second spelling, would silently run something else.
// An empty array is a reference run. Ranges are checked by chamber.Replay.
func parseSchedule(raw []byte) ([]chamber.ScheduleEntry, error) {
	const expected = "expected a JSON array of schedule entries"
	if err := checkJSON(raw); err != nil {
		return nil, fmt.Errorf("%s: %w", expected, err)
	}
	if raw[0] != '[' {
		return nil, errors.New(expected)
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("%s: %w", expected, err)
	}
	entries := make([]chamber.ScheduleEntry, 0, len(items))
	for i, item := range items {
		what := fmt.Sprintf("entry %d", i)
		fields, err := members(item, what)
		if err != nil {
			return nil, err
		}
		var entry chamber.ScheduleEntry
		floats := map[string]*float64{
			"ions": &entry.Ions, "shear": &entry.Shear, "exchange": &entry.Exchange, "feedback": &entry.Feedback,
		}
		given := map[string]bool{}
		for _, field := range fields {
			ok := false
			if field.key == "step" {
				if entry.Step, ok = jsonInt(field.value); !ok {
					return nil, fmt.Errorf("%s: step must be an integer, not %s", what, field.value)
				}
			} else if into, known := floats[field.key]; !known {
				return nil, fmt.Errorf("%s: %s has no key %q", unexpectedInput, what, field.key)
			} else if *into, ok = jsonFloat(field.value); !ok {
				return nil, fmt.Errorf("%s: %s must be a number, not %s", what, field.key, field.value)
			}
			given[field.key] = true
		}
		for _, key := range scheduleKeys {
			if !given[key] {
				return nil, fmt.Errorf("%s lacks %q", what, key)
			}
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
