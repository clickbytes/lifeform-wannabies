package main

// Independent review (R1). Tests that demonstrate a defect are skipped unless
// REVIEW_FAILING is set.

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// FINDING: quantities the protocol's clarifications ask to be reported are
// not in the ensemble tables: the number of mergers of each kind per run
// (clarification 1), the range of split counts among eligible gels
// (clarification 6), and the count of splits whose founder blobs went to a
// third sister (clarification 3). runs.tsv has one "merges" total and
// "max_generation" over all living gels.
//
// Fixed: the guard that skipped this test is gone. The names it looks for fit
// the columns that were added (merges_*, eligible_generation_* and
// third_sister_splits in runs.tsv, third_sisters_* in splits.tsv), so the
// test is otherwise unchanged.
func TestReviewTablesCarryTheClarifiedCounts(t *testing.T) {
	have := strings.Join(runsColumns, " ")
	var missing []string
	for _, want := range []string{"merge", "generation"} {
		n := 0
		for _, c := range runsColumns {
			if strings.Contains(c, want) {
				n++
			}
		}
		if n < 2 {
			missing = append(missing, want+" (by kind / among eligible gels)")
		}
	}
	if !slices.ContainsFunc(splitsColumns, func(c string) bool { return strings.Contains(c, "third") || strings.Contains(c, "other_sisters") }) {
		missing = append(missing, "founder blobs in sisters beyond the two largest")
	}
	if len(missing) > 0 {
		t.Fatalf("missing %v; runs.tsv columns: %s", missing, have)
	}
}

// The comparison is to use the bath-neutral rule (clarification 1), but the
// ensemble's default is the literal reading. This documents the default (it
// passes); summary.json records bath_neutral, so a run can be checked.
func TestReviewEnsembleDefaultIsLiteral(t *testing.T) {
	var pl plan
	if pl.BathNeutral {
		t.Fatal("unexpected")
	}
	dir := t.TempDir()
	var out, errOut strings.Builder
	args := []string{"-seeds", "5001", "-seconds", "0.01", "-total-blobs", "120", "-founder-blobs", "20", "-out", dir, "-quiet", "-feedback", "0", "-founders", "0", "-resamples", "1"}
	if code := dispatch(append([]string{"ensemble"}, args...), &out, &errOut, realWorld); code != 0 {
		t.Fatalf("%d %s", code, errOut.String())
	}
	data, err := os.ReadFile(dir + "/summary.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"bath_neutral": false`) {
		t.Fatalf("default is not the literal reading")
	}
}

// A real run must fill the counts that the tables print. The first build that
// added the columns left them unset in simulate, so every run reported zero
// mergers by kind while the hand-built tests passed.
func TestRunFillsTheClarifiedCounts(t *testing.T) {
	p := network.DefaultParams()
	p.Seed = 905
	r, err := simulate(p, plan{Seconds: 30, Observe: 1, MinBlobs: MinBlobs, BathNeutral: true}, realWorld)
	if err != nil {
		t.Fatal(err)
	}
	if r.Events.Merge == 0 {
		t.Skip("no merger in this short run")
	}
	if got := r.Outcome.Mergers.Total(); got != r.Events.Merge {
		t.Errorf("mergers by kind add up to %d, the run counted %d", got, r.Events.Merge)
	}
}
