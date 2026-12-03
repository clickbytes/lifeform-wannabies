// Command network-run runs the gel network model without a window.
//
// It has two modes: one run printed as a JSON document, and the ensemble of
// iterations/plan-gel-network.md, written as tables and a summary.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

const usage = `network-run runs the gel network model without a window.

Usage:
  network-run run [flags]        one run, printed as one JSON document
  network-run ensemble [flags]   a grid of seeds, feedback values and founder
                                 preparations, written as tables and a summary

Run "network-run <command> -h" for the flags of a command. Every input of the
model has a flag named after its JSON key without the unit, with hyphens.

The outcomes and their decision rules are those of iterations/plan-gel-network.md.
Seeds 1 to 32 are reserved by that protocol for its one comparison run.
`

// engine is what the command needs from a world. network.World provides it.
type engine interface {
	Advance(steps int)
	Params() network.Params
	Fill(dst *network.Snapshot)
}

// factory builds the world of one run.
type factory func(network.Params) (engine, error)

func realWorld(p network.Params) (engine, error) {
	w, err := network.New(p)
	if err != nil {
		return nil, err
	}
	return w, nil
}

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdout, os.Stderr, realWorld))
}

func dispatch(args []string, stdout, stderr io.Writer, world factory) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run":
		return runCommand(args[1:], stdout, stderr, world)
	case "ensemble":
		return ensembleCommand(args[1:], stdout, stderr, world)
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "network-run: unknown command %q\n\n%s", args[0], usage)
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
		fmt.Fprintf(fs.Output(), "network-run %s: unexpected argument %q\n", fs.Name(), fs.Arg(0))
		return 2, false
	}
	return 0, true
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "network-run: %v\n", err)
	return 1
}

// writeJSON writes one compact JSON value and a newline.
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// paramFlags registers one flag for every field of Params except those named
// in skip, with the values of p as defaults.
func paramFlags(fs *flag.FlagSet, p *network.Params, skip ...string) {
	skipped := map[string]bool{}
	for _, name := range skip {
		skipped[name] = true
	}
	float := func(name string, target *float64, text string) {
		if !skipped[name] {
			fs.Float64Var(target, name, *target, text)
		}
	}
	whole := func(name string, target *int, text string) {
		if !skipped[name] {
			fs.IntVar(target, name, *target, text)
		}
	}
	float("width", &p.Width, "field length along the flow, periodic, µm")
	float("height", &p.Height, "field height between the reflecting walls, µm")
	// The key is "blobs". The run command uses -blobs for listing blob indices.
	whole("total-blobs", &p.Blobs, "total polymer blobs, founders included (assumed)")
	whole("founder-blobs", &p.FounderBlobs, "blobs in each of the two founder gels (assumed)")
	float("radius-tight", &p.RadiusTight, "radius of a tight blob, µm (assumed)")
	float("radius-loose", &p.RadiusLoose, "radius of a loose or unbound blob, µm (assumed)")
	whole("valence", &p.Valence, "most bonds one blob can hold (assumed)")
	float("temperature", &p.Temperature, "water temperature, K")
	float("viscosity", &p.Viscosity, "water viscosity, pN·s/µm²")
	float("ions", &p.Ions, "relative bridging-ion availability, 0 to 1")
	float("shear-rate", &p.ShearRate, "shear rate du_x/dy, 1/s")
	float("bond-stiffness", &p.BondStiffness, "stiffness of a bond, pN/µm (assumed)")
	float("repulsion-stiffness", &p.RepulsionStiffness, "stiffness of the repulsion on overlap, pN/µm (assumed)")
	float("capture-gap", &p.CaptureGap, "surface gap within which a bond can form, µm (assumed)")
	float("on-rate", &p.OnRate, "bond formation rate per eligible pair at ions = 1, 1/s (assumed)")
	float("off-rate", &p.OffRate, "rupture rate at zero tension and ions = 1, 1/s (assumed)")
	float("off-rate-no-ions", &p.OffRateNoIons, "extra rupture rate at ions = 0, 1/s (assumed)")
	float("rupture-force", &p.RuptureForce, "Bell force scale of rupture, pN (assumed)")
	float("tight-strength", &p.TightStrength, "multiplier on the rupture force of a bond between two tight blobs; 1 = none")
	float("feedback", &p.Feedback, "structure-dependent recruitment, 0 (passive) to 1")
	whole("cooperativity", &p.Cooperativity, "exponent of the recruitment response: 1, 2, 4 or 8")
	float("sense-range", &p.SenseRange, "centre distance within which bonded blobs are sensed, µm")
	whole("founders", &p.Founders, "founder preparation: 0 contrasting (80% and 20% tight), 1 both from the bath")
	if !skipped["seed"] {
		fs.Uint64Var(&p.Seed, "seed", p.Seed, "random seed")
	}
	float("dt", &p.Dt, "time step, s")
}

// parseSeeds reads a list such as "900-905" or "3,7,20-22" into ascending seeds without repeats.
func parseSeeds(text string) ([]uint64, error) {
	seen := map[uint64]bool{}
	var out []uint64
	for _, item := range strings.Split(text, ",") {
		item = strings.TrimSpace(item)
		first, last, ranged := strings.Cut(item, "-")
		from, err := strconv.ParseUint(first, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("seeds: %q is not a seed or a range of seeds", item)
		}
		to := from
		if ranged {
			if to, err = strconv.ParseUint(last, 10, 64); err != nil || to < from {
				return nil, fmt.Errorf("seeds: %q is not a range of seeds", item)
			}
		}
		if to-from >= 1<<20 {
			return nil, fmt.Errorf("seeds: %q names too many seeds", item)
		}
		for s := from; ; s++ {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
			if s == to {
				break
			}
		}
	}
	slices.Sort(out)
	return out, nil
}

// parseFloats reads a comma-separated list of numbers, keeping its order and dropping repeats.
func parseFloats(name, text string) ([]float64, error) {
	var out []float64
	for _, item := range strings.Split(text, ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(item), 64)
		if err != nil || v != v {
			return nil, fmt.Errorf("%s: %q is not a number", name, item)
		}
		repeat := false
		for _, have := range out {
			repeat = repeat || have == v
		}
		if !repeat {
			out = append(out, v)
		}
	}
	return out, nil
}

// parseInts reads a comma-separated list of whole numbers, keeping its order and dropping repeats.
func parseInts(name, text string) ([]int, error) {
	var out []int
	for _, item := range strings.Split(text, ",") {
		v, err := strconv.Atoi(strings.TrimSpace(item))
		if err != nil {
			return nil, fmt.Errorf("%s: %q is not a whole number", name, item)
		}
		repeat := false
		for _, have := range out {
			repeat = repeat || have == v
		}
		if !repeat {
			out = append(out, v)
		}
	}
	return out, nil
}
