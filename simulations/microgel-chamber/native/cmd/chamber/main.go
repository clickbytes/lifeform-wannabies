// Command chamber opens the native microgel chamber window.
//
// Without flags it computes the default run and shows step 80, like the
// browser view. Every model and instrument input has a flag with the name of
// the browser view's query parameter. For unattended checks, --screenshot
// renders the window once at the requested state, writes a PNG and exits.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/ui"
)

// modelFlags are the inputs that have no effect on a recorded run.
var modelFlags = map[string]bool{
	"ions": true, "shear": true, "exchange": true, "feedback": true, "founders": true,
	"profile": true, "seed": true, "cooperativity": true, "temperature": true, "ph": true,
	"diameter_floor": true, "cadence": true, "core_weight": true, "live": true, "schedule": true,
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	o, err := parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(os.Stderr, "chamber:", err)
		return 2
	}
	if err := ui.Run(o); err != nil {
		fmt.Fprintln(os.Stderr, "chamber:", err)
		return 1
	}
	if o.Screenshot != "" {
		fmt.Println(o.Screenshot)
	}
	return 0
}

func parse(args []string) (ui.Options, error) {
	p, in := chamber.DefaultParams(), observe.DefaultInstrument()
	o := ui.Options{Width: ui.DefaultWidth, Height: ui.DefaultHeight, View: ui.ViewState}
	var schedule string
	step, selected := -1, 0

	fs := flag.NewFlagSet("chamber", flag.ContinueOnError)
	fs.Float64Var(&p.Ions, "ions", p.Ions, "bridging ions, 0 to 1")
	fs.Float64Var(&p.Shear, "shear", p.Shear, "shear, 0 to 1")
	fs.Float64Var(&p.Exchange, "exchange", p.Exchange, "polymer exchange, 0 to 1")
	fs.Float64Var(&p.Feedback, "feedback", p.Feedback, "mesh feedback strength, 0 to 1 (0 is passive replacement)")
	fs.IntVar(&p.Founders, "founders", p.Founders, "founder packing: 0 contrasting, 1 both drawn from the same bath")
	fs.IntVar(&p.Profile, "profile", p.Profile, "water history, 0 to 4: "+strings.Join(chamber.Profiles, ", "))
	fs.IntVar(&p.Seed, "seed", p.Seed, "random seed, 0 to 1000000")
	fs.IntVar(&p.Cooperativity, "cooperativity", p.Cooperativity, "recruitment exponent: 1, 2, 4 or 8")
	fs.Float64Var(&in.Temperature, "temperature", in.Temperature, "reference incubation in °C, 22 to 40")
	fs.Float64Var(&in.PH, "ph", in.PH, "reference pH, 7.3 to 8")
	fs.Float64Var(&in.DiameterFloor, "diameter_floor", in.DiameterFloor, "minimum resolved diameter in µm, 0.1 to 10")
	fs.IntVar(&in.Cadence, "cadence", in.Cadence, "steps per exposure, 1 to 40")
	fs.Float64Var(&in.CoreWeight, "core_weight", in.CoreWeight, "signal per unit of old core, 1 to 100")

	fs.IntVar(&step, "step", step, "step to show, 0 to 160; -1 means step 80, or step 0 with --live")
	fs.StringVar(&o.View, "view", o.View, "2D view: state (particle histories) or camera (resolved detections)")
	fs.IntVar(&selected, "select", selected, "ID of the gel to inspect")
	fs.StringVar(&o.Fixture, "fixture", "", "show a recorded run instead of computing one: a reference case name such as default-seed7, or the path of a case or an exported run")
	fs.BoolVar(&o.Live, "live", false, "start in live mode: the run advances with playback and accepts changes")
	fs.StringVar(&schedule, "schedule", "", "live changes to replay, for example \"40:shear=1;90:ions=0.2,exchange=0.3\" (needs --live)")
	fs.StringVar(&o.ExportDir, "export-dir", "", "directory for exported files (default: the current directory)")
	fs.StringVar(&o.Screenshot, "screenshot", "", "render the window once into this PNG file and exit")
	fs.IntVar(&o.ScreenshotAfter, "screenshot-after", 0, "updates to run before the screenshot, at 60 per second (default: just enough for the widgets to settle)")
	fs.BoolVar(&o.Autoplay, "play", false, "start playback as soon as the window opens")
	fs.BoolVar(&o.ExpandSensitivity, "expand", false, "open the \"Camera & model sensitivity\" group at the start")
	fs.IntVar(&o.Width, "width", o.Width, "window width in pixels")
	fs.IntVar(&o.Height, "height", o.Height, "window height in pixels")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() > 0 {
		return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if o.View != ui.ViewState && o.View != ui.ViewCamera {
		return o, fmt.Errorf("--view must be %s or %s", ui.ViewState, ui.ViewCamera)
	}
	if o.Width < ui.MinWidth || o.Height < ui.MinHeight {
		return o, fmt.Errorf("the window must be at least %d × %d", ui.MinWidth, ui.MinHeight)
	}
	if step != -1 {
		if step < 0 || step > chamber.Steps {
			return o, fmt.Errorf("--step must be from 0 to %d", chamber.Steps)
		}
		o.Step, o.HasStep = step, true
	}
	if selected != 0 {
		o.Select, o.HasSelect = selected, true
	}
	if schedule != "" && !o.Live {
		return o, errors.New("--schedule needs --live")
	}
	if o.Fixture != "" {
		fs.Visit(func(f *flag.Flag) {
			if modelFlags[f.Name] {
				fmt.Fprintf(os.Stderr, "chamber: --%s has no effect on a recorded run\n", f.Name)
			}
		})
	}
	o.Params, o.Instrument = p, in
	var err error
	o.Schedule, err = parseSchedule(schedule, p)
	return o, err
}

// parseSchedule reads "STEP:name=value,...;STEP:..." into schedule entries.
// Each entry starts from the conditions in force before it, so an entry names
// only what it changes.
func parseSchedule(text string, p chamber.Params) ([]chamber.ScheduleEntry, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	current := chamber.Conditions{Ions: p.Ions, Shear: p.Shear, Exchange: p.Exchange, Feedback: p.Feedback}
	var out []chamber.ScheduleEntry
	last := -1
	for _, part := range strings.Split(text, ";") {
		at, changes, ok := strings.Cut(strings.TrimSpace(part), ":")
		if !ok {
			return nil, fmt.Errorf("--schedule: %q lacks STEP:", part)
		}
		step, err := strconv.Atoi(strings.TrimSpace(at))
		if err != nil || step < 0 || step > chamber.Steps {
			return nil, fmt.Errorf("--schedule: step %q must be from 0 to %d", at, chamber.Steps)
		}
		if step <= last {
			return nil, fmt.Errorf("--schedule: step %d must come after step %d", step, last)
		}
		last = step
		for _, change := range strings.Split(changes, ",") {
			name, value, ok := strings.Cut(strings.TrimSpace(change), "=")
			if !ok {
				return nil, fmt.Errorf("--schedule: %q lacks name=value", change)
			}
			v, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err != nil {
				return nil, fmt.Errorf("--schedule: %q is not a number", value)
			}
			switch strings.TrimSpace(name) {
			case "ions":
				current.Ions = v
			case "shear":
				current.Shear = v
			case "exchange":
				current.Exchange = v
			case "feedback":
				current.Feedback = v
			default:
				return nil, fmt.Errorf("--schedule: %q is not ions, shear, exchange or feedback", name)
			}
		}
		out = append(out, chamber.ScheduleEntry{Step: step, Conditions: current})
	}
	return out, nil
}
