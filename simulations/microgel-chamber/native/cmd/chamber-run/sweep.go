package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

const sweepHeader = "founders\tprofile\tfeedback\truns\teligible\ttarget_hits\tmean_A_minus_B\tmean_passive_A_minus_B\tmean_oriented_excess"

// sweepTable reproduces table() in sweep.py: twelve seeds for each founder
// preparation, each of the first three water profiles and feedback off and on.
func sweepTable() (string, error) {
	const runs = 12
	rows := []string{sweepHeader}
	for founders, preparation := range []string{"contrasting", "sampled"} {
		for profile := 0; profile < 3; profile++ {
			for _, feedback := range []float64{0.0, 0.85} {
				var contrast, passive, excess []float64
				hits := 0
				for seed := 1; seed <= runs; seed++ {
					p := chamber.DefaultParams()
					p.Founders, p.Profile, p.Feedback, p.Seed = founders, profile, feedback, seed
					run, err := chamber.Run(p)
					if err != nil {
						return "", err
					}
					s := run.Summary
					if s.Eligible == 0 {
						continue
					}
					contrast = append(contrast, s.QualifiedContrast)
					passive = append(passive, s.PassiveReference)
					excess = append(excess, s.QualifiedExcess)
					if s.QualifiedExcess >= chamber.Target {
						hits++
					}
				}
				row := []string{
					preparation, chamber.Profiles[profile], pyRepr(feedback),
					strconv.Itoa(runs), strconv.Itoa(len(excess)), strconv.Itoa(hits),
				}
				for _, values := range [][]float64{contrast, passive, excess} {
					if len(values) == 0 {
						row = append(row, "NA")
						continue
					}
					row = append(row, strconv.FormatFloat(exactMean(values), 'f', 6, 64))
				}
				rows = append(rows, strings.Join(row, "\t"))
			}
		}
	}
	return strings.Join(rows, "\n") + "\n", nil
}

// exactMean is Python's statistics.mean for floats: the exact rational mean,
// rounded to the nearest float once. A running float sum can differ in the last digit.
func exactMean(values []float64) float64 {
	sum := new(big.Rat)
	for _, v := range values {
		term := new(big.Rat).SetFloat64(v)
		if term == nil {
			return math.NaN()
		}
		sum.Add(sum, term)
	}
	mean, _ := sum.Quo(sum, big.NewRat(int64(len(values)), 1)).Float64()
	return mean
}

// pyRepr formats a finite float like Python's str(): the shortest digits that
// round-trip, a trailing ".0" on a whole number, and an exponent below 1e-4 or
// from 1e16.
func pyRepr(x float64) string {
	scientific := strconv.FormatFloat(x, 'e', -1, 64)
	exponent, err := strconv.Atoi(scientific[strings.IndexByte(scientific, 'e')+1:])
	if err != nil {
		return strings.ToLower(scientific)
	}
	if exponent < -4 || exponent >= 16 {
		return scientific
	}
	fixed := strconv.FormatFloat(x, 'f', -1, 64)
	if !strings.Contains(fixed, ".") {
		fixed += ".0"
	}
	return fixed
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// findSweepFile looks for the saved table beside model.py. It walks up from
// the working directory, so it works from the module root, from the repository
// root and from any folder below them, then from this source file and from the
// executable.
func findSweepFile() (string, error) {
	var starts []string
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	if _, source, _, ok := runtime.Caller(0); ok {
		starts = append(starts, filepath.Dir(source))
	}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	for _, start := range starts {
		for dir := start; ; {
			for _, root := range []string{dir, filepath.Join(dir, "simulations", "microgel-chamber")} {
				if path := filepath.Join(root, "sweep.tsv"); isFile(path) && isFile(filepath.Join(root, "model.py")) {
					return path, nil
				}
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", errors.New("sweep.tsv was not found beside model.py; name it with --file")
}

// firstDifference names the first line at which two tables differ.
func firstDifference(current, saved string) string {
	a, b := strings.Split(current, "\n"), strings.Split(saved, "\n")
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y string
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return fmt.Sprintf("line %d\n  native: %q\n  saved:  %q\n", i+1, x, y)
		}
	}
	return ""
}

func sweepCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sweep", flag.ContinueOnError)
	fs.SetOutput(stderr)
	check := fs.Bool("check", false, "compare with the saved table and exit 1 when it differs")
	file := fs.String("file", "", "saved table for --check (default: sweep.tsv beside model.py)")
	if code, ok := parseFlags(fs, args); !ok {
		return code
	}
	table, err := sweepTable()
	if err != nil {
		return fail(stderr, err)
	}
	if !*check {
		if _, err := io.WriteString(stdout, table); err != nil {
			return fail(stderr, err)
		}
		return 0
	}
	path := *file
	if path == "" {
		if path, err = findSweepFile(); err != nil {
			return fail(stderr, err)
		}
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		return fail(stderr, err)
	}
	// sweep.py reads the saved table in text mode, so a checkout that converted
	// the line endings still passes there. Read it the same way here.
	saved = bytes.ReplaceAll(saved, []byte("\r\n"), []byte("\n"))
	if table != string(saved) {
		fmt.Fprintf(stderr, "The saved chamber sweep differs from the native model.\n%s: %s", path, firstDifference(table, string(saved)))
		return 1
	}
	return 0
}
