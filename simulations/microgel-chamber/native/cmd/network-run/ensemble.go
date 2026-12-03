package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/background"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// run is one cell of the grid with what it left behind. The tracker and the
// final state are dropped so that a large grid stays small in memory.
type run struct {
	Params       network.Params
	Steps        int64
	Observations int
	Events       eventCounts
	Gels         gelSummary
	Outcome      outcome
	Counters     network.Counters
	Wall         time.Duration
}

// grid is the set of runs of an ensemble. Its lists are ascending.
type grid struct {
	Base     network.Params
	Seeds    []uint64
	Feedback []float64
	Founders []int
}

// params lists the inputs of every run, ordered by founders, then feedback, then seed.
func (g grid) params() []network.Params {
	var out []network.Params
	for _, founders := range g.Founders {
		for _, feedback := range g.Feedback {
			for _, seed := range g.Seeds {
				p := g.Base
				p.Founders, p.Feedback, p.Seed = founders, feedback, seed
				out = append(out, p)
			}
		}
	}
	return out
}

// defaultWorkers leaves part of the machine to its user.
//
// Three quarters of the logical processors, measured on a 12th-generation Intel
// i5-12600K with six performance cores, four efficiency cores and sixteen
// threads: 48 runs of 15 simulated seconds took 9 s on all 16, 11 s on 12, 12 s
// on 10 and 17 s on 6. Twelve is 82 per cent of the throughput of sixteen, which
// is what the four efficiency cores were contributing, and it leaves them for
// everything else. Every one of those settings wrote a byte-identical
// summary.json, as it must: the runs are independent and the tables are written
// in grid order.
//
// Lowering the process priority instead is the obvious move and it is wrong
// here. On that hybrid CPU the scheduler reads a low priority as licence to park
// the work on the efficiency cores, and the same 48 runs took 36 s, four times
// the wall clock, with the machine idle. -background is kept for a processor
// whose cores are all alike, where it costs nothing, and is off by default.
func defaultWorkers() int {
	return max(1, runtime.NumCPU()*3/4)
}

// runGrid runs every cell with the given number of workers, one world to a
// goroutine. The result is in the order of g.params whatever the scheduling.
// done is called after each run, from the worker's goroutine.
func runGrid(g grid, pl plan, workers int, world factory, done func(network.Params, error)) ([]run, error) {
	cells := g.params()
	runs := make([]run, len(cells))
	errs := make([]error, len(cells))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < max(1, min(workers, len(cells))); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				r, err := simulate(cells[i], pl, world)
				if err != nil {
					errs[i] = fmt.Errorf("founders %d, feedback %v, seed %d: %w", cells[i].Founders, cells[i].Feedback, cells[i].Seed, err)
				} else {
					runs[i] = run{
						Params: r.Params, Steps: r.Steps, Observations: r.Observations, Events: r.Events,
						Gels: r.Gels, Outcome: r.Outcome, Counters: r.Final.Counters, Wall: r.Wall,
					}
				}
				if done != nil {
					done(cells[i], errs[i])
				}
			}
		}()
	}
	for i := range cells {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	// The first failure in grid order, so that the message does not depend on timing.
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return runs, nil
}

// The files an ensemble writes.
var ensembleFiles = []string{"runs.tsv", "splits.tsv", "depth.tsv", "sisters.tsv", "summary.json"}

// prepareDir makes sure the output directory exists and may be written to.
func prepareDir(dir string, force bool) error {
	entries, err := os.ReadDir(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return os.MkdirAll(dir, 0o755)
	case err != nil:
		return err
	case len(entries) > 0 && !force:
		return fmt.Errorf("%s is not empty; choose another directory or pass -force to overwrite its tables", dir)
	}
	return nil
}

func ensembleCommand(args []string, stdout, stderr io.Writer, world factory) int {
	fs := flag.NewFlagSet("ensemble", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := network.DefaultParams()
	paramFlags(fs, &base, "seed", "feedback", "founders")
	pl := plan{MinBlobs: MinBlobs}
	seedList := fs.String("seeds", "", "seeds to run, such as 900-905 or 3,7,20-22 (required)")
	feedbackList := fs.String("feedback", "0,0.85", "feedback values to run, comma-separated; 0 is the passive control")
	foundersList := fs.String("founders", "0,1", "founder preparations to run: 0 contrasting, 1 both from the bath")
	fs.Float64Var(&pl.Seconds, "seconds", 600, "simulated duration of every run, s")
	fs.Float64Var(&pl.Observe, "observe", 1, "seconds between observations of the gels")
	fs.IntVar(&pl.MinBlobs, "min-blobs", pl.MinBlobs, "smallest connected component that counts as a gel")
	fs.BoolVar(&pl.BathNeutral, "bath-neutral", false, "a gel nucleated from the bath does not make a merger mixed (default: it does, as the protocol reads)")
	out := fs.String("out", "", "`directory` for runs.tsv, splits.tsv, depth.tsv, sisters.tsv and summary.json (required)")
	workers := fs.Int("workers", defaultWorkers(), "runs computed at the same time")
	nice := fs.Bool("background", false, "lower the process priority; on a hybrid CPU this is a trap, see defaultWorkers")
	force := fs.Bool("force", false, "write into a directory that is not empty")
	bootSeed := fs.Uint64("bootstrap-seed", 1, "seed of the bootstrap resampling over seeds")
	resamples := fs.Int("resamples", 10000, "bootstrap resamples for each interval")
	quiet := fs.Bool("quiet", false, "do not report each finished run on standard error")
	if code, ok := parseFlags(fs, args); !ok {
		return code
	}
	if *seedList == "" || *out == "" {
		fmt.Fprintln(stderr, "network-run ensemble: -seeds and -out are required")
		return 2
	}
	g := grid{Base: base}
	var err error
	if g.Seeds, err = parseSeeds(*seedList); err != nil {
		return fail(stderr, err)
	}
	if g.Feedback, err = parseFloats("feedback", *feedbackList); err != nil {
		return fail(stderr, err)
	}
	if g.Founders, err = parseInts("founders", *foundersList); err != nil {
		return fail(stderr, err)
	}
	slices.Sort(g.Feedback)
	slices.Sort(g.Founders)
	if *workers < 1 || *resamples < 1 {
		return fail(stderr, errors.New("-workers and -resamples must be at least 1"))
	}
	if err := prepareDir(*out, *force); err != nil {
		return fail(stderr, err)
	}
	// Scheduling only. The runs are independent and the tables are written in
	// grid order, so this cannot reach a number; it is reported, not silent.
	if *nice && background.Supported() {
		if err := background.Lower(); err != nil {
			fmt.Fprintf(stderr, "could not lower the process priority: %v\n", err)
		} else if !*quiet {
			fmt.Fprintln(stderr, "running at below-normal priority; pass -background=false to compete for the cores")
		}
	}

	started := time.Now()
	total := len(g.params())
	var mu sync.Mutex
	finished := 0
	report := func(p network.Params, err error) {
		mu.Lock()
		defer mu.Unlock()
		finished++
		if *quiet || err != nil {
			return
		}
		fmt.Fprintf(stderr, "%d/%d founders %d feedback %v seed %d (%.0f s elapsed)\n",
			finished, total, p.Founders, p.Feedback, p.Seed, time.Since(started).Seconds())
	}
	runs, err := runGrid(g, pl, *workers, world, report)
	if err != nil {
		return fail(stderr, err)
	}

	files := map[string][]byte{
		"runs.tsv":    runsTable(runs, pl),
		"splits.tsv":  splitsTable(runs),
		"depth.tsv":   depthTable(runs),
		"sisters.tsv": sistersTable(runs),
	}
	if files["summary.json"], err = summaryJSON(g, pl, runs, *bootSeed, *resamples); err != nil {
		return fail(stderr, err)
	}
	for _, name := range ensembleFiles {
		if err := os.WriteFile(filepath.Join(*out, name), files[name], 0o644); err != nil {
			return fail(stderr, err)
		}
	}

	// Timing goes to the caller and stays out of the files, which are the same on every rerun.
	var steps int64
	var busy time.Duration
	for _, r := range runs {
		steps += r.Steps
		busy += r.Wall
	}
	wall := time.Since(started).Seconds()
	receipt := struct {
		Out     string   `json:"out"`
		Files   []string `json:"files"`
		Runs    int      `json:"runs"`
		Workers int      `json:"workers"`
		Wall    float64  `json:"wall_seconds"`
		// Rate is the mean speed of one world while it runs, and Throughput
		// the steps of all worlds over the wall-clock time.
		Rate       float64 `json:"steps_per_second_per_world"`
		Throughput float64 `json:"steps_per_second_total"`
	}{Out: *out, Files: ensembleFiles, Runs: len(runs), Workers: *workers, Wall: wall}
	if busy > 0 {
		receipt.Rate = float64(steps) / busy.Seconds()
	}
	if wall > 0 {
		receipt.Throughput = float64(steps) / wall
	}
	if err := writeJSON(stdout, receipt); err != nil {
		return fail(stderr, err)
	}
	return 0
}
