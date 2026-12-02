// Command network opens the window of the gel network model: each gel is a
// bonded network of polymer blobs that moves by Brownian motion in a shear
// flow. Protocol: iterations/plan-gel-network.md.
//
// Without flags it starts the model with its default inputs and runs it in
// real time. Every control of the window has a flag. For unattended checks,
// --screenshot renders the window once and exits, --svg writes the field as a
// standalone vector file without opening a window, and --bench-frames
// measures the cost of a frame.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/pprof"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// config is what the command line asks for.
type config struct {
	options netui.Options
	svg     string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	c, err := parse(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(stderr, "network:", err)
		return 2
	}
	if c.svg != "" {
		if err := netui.WriteSVG(c.options, c.svg, c.options.Width); err != nil {
			fmt.Fprintln(stderr, "network:", err)
			return 1
		}
		fmt.Fprintln(stdout, c.svg)
		return 0
	}
	if path := os.Getenv("NETWORK_CPUPROFILE"); path != "" {
		if f, err := os.Create(path); err == nil {
			if pprof.StartCPUProfile(f) == nil {
				defer pprof.StopCPUProfile()
			}
		}
	}
	bench, err := netui.Run(c.options)
	if err != nil {
		fmt.Fprintln(stderr, "network:", err)
		return 1
	}
	if bench != nil {
		fmt.Fprintln(stdout, bench)
	}
	if c.options.Screenshot != "" {
		fmt.Fprintln(stdout, c.options.Screenshot)
	}
	return 0
}

// modelFlags are the inputs that have no effect on a fixed state.
func modelFlags() map[string]bool {
	names := map[string]bool{"ions": true, "shear": true, "feedback": true, "founders": true,
		"cooperativity": true, "seconds": true, "interval": true, "literal-families": true, "speed": true, "paused": true}
	for _, in := range netui.AssumedFloats {
		names[in.Flag] = true
	}
	for _, in := range netui.AssumedInts {
		names[in.Flag] = true
	}
	return names
}

func parse(args []string, stderr io.Writer) (config, error) {
	p := network.DefaultParams()
	// Seeds 1 to 32 belong to the planned comparison, so the window starts
	// from another one.
	p.Seed = netui.DefaultSeed
	o := netui.Options{Width: netui.DefaultWidth, Height: netui.DefaultHeight, Speed: 1, Interval: netui.DefaultInterval}
	var c config
	var colour, snapshot string
	selected := 0

	fs := flag.NewFlagSet("network", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Float64Var(&p.Ions, "ions", p.Ions, "bridging ions, 0 to 1 (changes live)")
	fs.Float64Var(&p.ShearRate, "shear", p.ShearRate, "shear rate in 1/s (changes live)")
	fs.Float64Var(&p.Feedback, "feedback", p.Feedback, "recruitment feedback, 0 to 1; 0 is passive recruitment (model assumption, changes live)")
	fs.IntVar(&p.Founders, "founders", p.Founders, "founder packing: 0 contrasting (A 80%, B 20% tight), 1 both drawn from the bath")
	fs.IntVar(&p.Cooperativity, "cooperativity", p.Cooperativity, "exponent of the recruitment response: 1, 2, 4 or 8")
	fs.Uint64Var(&p.Seed, "seed", p.Seed, "random seed")
	fs.IntVar(&p.Blobs, "blobs", p.Blobs, "number of polymer blobs (assumed)")
	for _, in := range netui.AssumedFloats {
		fs.Float64Var(in.Field(&p), in.Flag, *in.Field(&p), in.Label+" (assumed)")
	}
	for _, in := range netui.AssumedInts {
		fs.IntVar(in.Field(&p), in.Flag, *in.Field(&p), in.Label+" (assumed)")
	}

	fs.Float64Var(&o.Seconds, "seconds", 0, "simulated time in seconds to compute before the window opens")
	fs.Float64Var(&o.Interval, "interval", o.Interval, "simulated time between lineage observations in seconds")
	fs.Float64Var(&o.Speed, "speed", o.Speed, "speed as a multiple of real time, 0.25 to 16")
	fs.BoolVar(&o.Paused, "paused", false, "open the window with the model at rest")
	fs.StringVar(&colour, "color", scene.ModeNames[scene.ModeOrigin], "what the colour of a blob shows: origin, state, age or family")
	fs.BoolVar(&o.ShowTension, "tension", false, "draw bonds under tension warmer and thicker")
	fs.IntVar(&selected, "select", 0, "ID of the gel to inspect")
	fs.BoolVar(&o.Synthetic, "synthetic", false, "show the built-in synthetic scene instead of the model (uses --blobs and --seed)")
	fs.StringVar(&snapshot, "snapshot", "", "show a network.Snapshot JSON file written by the headless command as a fixed state")
	fs.StringVar(&o.Screenshot, "screenshot", "", "render the window once into this PNG file and exit")
	fs.IntVar(&o.ScreenshotAfter, "screenshot-after", 0, "updates to run before the screenshot (default: just enough for the widgets to settle)")
	fs.StringVar(&c.svg, "svg", "", "write the field as a standalone SVG file, --width pixels wide, and exit without opening a window")
	fs.IntVar(&o.BenchFrames, "bench-frames", 0, "measure this many frames, print the mean cost of a frame and exit")
	fs.BoolVar(&o.LiteralFamilies, "literal-families", false, "read a gel that nucleated from the bath as a family of its own, so that a merger with it is mixed (default: bath gels are neutral, as in the protocol's comparison)")
	fs.BoolVar(&o.ExpandAssumed, "expand", false, "open the \"Assumed rates and sizes\" group at the start")
	fs.IntVar(&o.Width, "width", o.Width, "window width in pixels")
	fs.IntVar(&o.Height, "height", o.Height, "window height in pixels")
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	if fs.NArg() > 0 {
		return c, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	mode, err := scene.ParseMode(colour)
	if err != nil {
		return c, fmt.Errorf("--color: %w", err)
	}
	o.Mode = mode
	if c.svg == "" && (o.Width < netui.MinWidth || o.Height < netui.MinHeight) {
		return c, fmt.Errorf("the window must be at least %d × %d", netui.MinWidth, netui.MinHeight)
	}
	if c.svg != "" && o.Width < 100 {
		return c, errors.New("--width must be at least 100 for an SVG file")
	}
	if o.Seconds < 0 {
		return c, errors.New("--seconds must not be negative")
	}
	if !(o.Interval > 0) {
		return c, errors.New("--interval must be positive")
	}
	if o.Speed < netui.Speeds[0] || o.Speed > netui.Speeds[len(netui.Speeds)-1] {
		return c, fmt.Errorf("--speed must be from %g to %g", netui.Speeds[0], netui.Speeds[len(netui.Speeds)-1])
	}
	if o.BenchFrames < 0 {
		return c, errors.New("--bench-frames must not be negative")
	}
	exclusive := 0
	for _, set := range []bool{c.svg != "", o.Screenshot != "", o.BenchFrames > 0} {
		if set {
			exclusive++
		}
	}
	if exclusive > 1 {
		return c, errors.New("--svg, --screenshot and --bench-frames exclude one another")
	}
	if o.Synthetic && snapshot != "" {
		return c, errors.New("--synthetic and --snapshot exclude one another")
	}
	if selected != 0 {
		o.Select, o.HasSelect = selected, true
	}
	if snapshot != "" {
		snap, err := readSnapshot(snapshot)
		if err != nil {
			return c, err
		}
		o.Snapshot, o.SnapshotName = snap, snapshot
	}
	if o.Synthetic || snapshot != "" {
		ignored := modelFlags()
		if o.Synthetic {
			delete(ignored, "paused")
		} else {
			ignored["blobs"], ignored["seed"] = true, true
		}
		fs.Visit(func(f *flag.Flag) {
			if ignored[f.Name] {
				fmt.Fprintf(stderr, "network: --%s has no effect on a fixed state\n", f.Name)
			}
		})
	}
	o.Params = p
	c.options = o
	return c, nil
}

// readSnapshot loads a snapshot and checks that it can be drawn.
func readSnapshot(path string) (*network.Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var snap network.Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if !(snap.Width > 0) || !(snap.Height > 0) {
		return nil, fmt.Errorf("%s: not a snapshot: the field has no size", path)
	}
	for i, b := range snap.Bonds {
		if b.A < 0 || b.B < 0 || int(b.A) >= len(snap.Blobs) || int(b.B) >= len(snap.Blobs) {
			return nil, fmt.Errorf("%s: bond %d joins a blob that does not exist", path, i)
		}
	}
	return &snap, nil
}
