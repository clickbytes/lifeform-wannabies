package main

import (
	"bytes"
	"encoding/json"
	"runtime"
	"strconv"
	"strings"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/analysis"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// The tables use fixed formats so that a rerun gives the same bytes: inputs
// in their shortest exact form, results with six decimals, NA for a value
// that does not exist, and a line feed after every row.

func input(v float64) string  { return strconv.FormatFloat(v, 'g', -1, 64) }
func number(v float64) string { return strconv.FormatFloat(v, 'f', 6, 64) }
func count(v int) string      { return strconv.Itoa(v) }

func flag01(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

// optional writes a result only when it exists.
func optional(v float64, ok bool) string {
	if !ok {
		return "NA"
	}
	return number(v)
}

func text(v string) string {
	if v == "" {
		return "NA"
	}
	return v
}

var familyNames = map[int]string{
	lineage.FamilyA: "A", lineage.FamilyB: "B", lineage.FamilyNew: "new", lineage.FamilyMixed: "mixed",
}

func familyName(family int) string {
	if name, ok := familyNames[family]; ok {
		return name
	}
	return "NA"
}

// table collects tab-separated rows.
type table struct{ buf bytes.Buffer }

func (t *table) row(cells ...string) {
	t.buf.WriteString(strings.Join(cells, "\t"))
	t.buf.WriteByte('\n')
}

// condition gives the first columns of every table: the inputs that vary.
var conditionColumns = []string{"tight_strength", "founders", "feedback", "seed"}

func condition(p network.Params) []string {
	return []string{input(p.TightStrength), count(p.Founders), input(p.Feedback), strconv.FormatUint(p.Seed, 10)}
}

var runsColumns = append(append([]string{}, conditionColumns...),
	"seconds", "steps", "observations",
	"founder_packing_a", "founder_packing_b", "tied", "orientation",
	"eligible_a", "eligible_b", "contrast", "oriented_contrast", "comparison", "reason", "reason_a", "reason_b",
	"gels", "gels_a", "gels_b", "gels_new", "gels_mixed", "median_blobs", "largest_blobs", "share_in_gels",
	"max_generation", "diluted_founder_descendants",
	"assemblies", "splits", "merges", "dissolutions",
	"qualifying_splits", "used_splits", "sister_pairs", "depth_measured",
	"bonds_formed", "bonds_ruptured", "recruited", "recruited_tight", "released",
	// Added after the first ensembles, so that the columns above keep their place.
	// merges_* split "merges" by the families of the source gels
	// (analysis.CountMergers). eligible_generation_* are the smallest, median
	// and largest number of splits in the lineage of the eligible gels at the
	// last observation. third_sister_splits counts the qualifying splits where
	// sisters beyond the two largest held founder blobs. foreign_* count the
	// living gels of family A holding blobs of origin B plus those of family B
	// holding blobs of origin A, and those blobs.
	"merges_founder_bath", "merges_a_b", "merges_mixed", "merges_bath_only", "merges_other",
	"eligible_generation_min", "eligible_generation_median", "eligible_generation_max",
	"third_sister_splits", "foreign_founder_gels", "foreign_founder_blobs",
)

type generationCells struct{ min, median, max string }

// generations gives the smallest, median and largest of the (ascending) split
// counts of the eligible gels, or NA for each when there is none.
func generations(sorted []int) generationCells {
	if len(sorted) == 0 {
		return generationCells{"NA", "NA", "NA"}
	}
	r := analysis.GenerationRange(sorted)
	return generationCells{count(sorted[0]), number(r.Median), count(sorted[len(sorted)-1])}
}

// runsTable has one row for every run.
func runsTable(runs []run, pl plan) []byte {
	var t table
	t.row(runsColumns...)
	for _, r := range runs {
		f := r.Outcome.Family
		qualifying, used, measured, third := 0, 0, 0, 0
		for _, p := range r.Outcome.Partitions {
			if p.Qualifies {
				qualifying++
				if p.Further[0]+p.Further[1] > 0 {
					third++
				}
			}
			if p.Used {
				used++
			}
		}
		for _, d := range r.Outcome.Depth {
			if d.Measured {
				measured++
			}
		}
		comparison := "missing"
		if f.OK {
			comparison = "ok"
		}
		m := r.Outcome.Mergers
		generation := generations(r.Outcome.EligibleGenerations)
		t.row(append(condition(r.Params),
			input(pl.Seconds), strconv.FormatInt(r.Steps, 10), count(r.Observations),
			number(f.Founders[0]), number(f.Founders[1]), flag01(f.Tied), count(f.Orientation),
			count(f.Contrast.EligibleA), count(f.Contrast.EligibleB),
			optional(f.Contrast.Value, f.Contrast.OK), optional(f.Oriented, f.OK), comparison,
			text(f.Reason), text(f.ReasonA), text(f.ReasonB),
			count(r.Gels.Gels), count(r.Gels.ByFamily[0]), count(r.Gels.ByFamily[1]), count(r.Gels.ByFamily[2]), count(r.Gels.ByFamily[3]),
			optional(r.Gels.MedianBlobs, r.Gels.Gels > 0), count(r.Gels.LargestBlobs), number(r.Gels.InGels),
			count(r.Gels.MaxGeneration), count(r.Gels.DilutedDescendants),
			count(r.Events.Assembly), count(r.Events.Split), count(r.Events.Merge), count(r.Events.Dissolution),
			count(qualifying), count(used), count(len(r.Outcome.Sisters)), count(measured),
			strconv.FormatInt(r.Counters.BondsFormed, 10), strconv.FormatInt(r.Counters.BondsRuptured, 10),
			strconv.FormatInt(r.Counters.Recruited, 10), strconv.FormatInt(r.Counters.RecruitedTight, 10),
			strconv.FormatInt(r.Counters.Released, 10),
			count(m.FounderWithBath), count(m.AWithB), count(m.MixedGel), count(m.BathOnly), count(m.Other),
			generation.min, generation.median, generation.max,
			count(third), count(r.Outcome.Foreign.Gels), count(r.Outcome.Foreign.Blobs),
		)...)
	}
	return t.buf.Bytes()
}

func partColumns(prefix string) []string {
	return []string{prefix + "_id", prefix + "_blobs", prefix + "_founder_a", prefix + "_founder_b"}
}

func partCells(p lineage.Part) []string {
	return []string{count(p.ID), count(p.Blobs), count(p.Founder[0]), count(p.Founder[1])}
}

var splitsColumns = concat(conditionColumns,
	[]string{"time_s", "family"}, partColumns("parent"),
	[]string{"sisters", "clean", "qualifies", "used"}, partColumns("large"), partColumns("small"),
	[]string{"share", "expected", "null_variance"},
	// Added later. third_sisters_* are the founder blobs of origin A and B in
	// sisters beyond the two largest, lost_* those of the parent that no
	// sister holds, and founder_accounting is "two_largest", "further",
	// "lost" or "further_and_lost" (analysis.Partition.Accounting).
	[]string{"third_sisters_founder_a", "third_sisters_founder_b", "lost_founder_a", "lost_founder_b", "founder_accounting"},
)

// concat joins lists of column names.
func concat(lists ...[]string) []string {
	var out []string
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

// splitsTable has one row for every split of every run, in time order within a run.
func splitsTable(runs []run) []byte {
	var t table
	t.row(splitsColumns...)
	for _, r := range runs {
		for _, p := range r.Outcome.Partitions {
			founders := p.Large.Founder[0] + p.Large.Founder[1] + p.Small.Founder[0] + p.Small.Founder[1]
			t.row(concat(condition(r.Params),
				[]string{number(p.Time), familyName(p.Family)}, partCells(p.Parent),
				[]string{count(p.Sisters), flag01(p.Clean), flag01(p.Qualifies), flag01(p.Used)},
				partCells(p.Large), partCells(p.Small),
				[]string{optional(p.Share, founders > 0), optional(p.Expected, founders > 0), optional(p.NullVariance, founders > 0)},
				[]string{count(p.Further[0]), count(p.Further[1]), count(p.Lost[0]), count(p.Lost[1]), p.Accounting()},
			)...)
		}
	}
	return t.buf.Bytes()
}

var depthColumns = concat(conditionColumns, []string{
	"family", "measured", "reason", "time_s", "gel_id", "splits", "mergers",
	"blobs", "founder_a", "founder_b", "depth_founder", "depth_all", "founder_deeper",
})

// depthTable has one row for each founder line of every run.
func depthTable(runs []run) []byte {
	var t table
	t.row(depthColumns...)
	for _, r := range runs {
		for _, d := range r.Outcome.Depth {
			deeper := "NA"
			if d.Measured {
				deeper = flag01(d.FounderDeeper)
			}
			t.row(concat(condition(r.Params), []string{
				familyName(d.Family), flag01(d.Measured), text(d.Reason), number(d.Time), count(d.Gel),
				count(d.Splits), count(d.Mergers),
				count(d.Blobs), count(d.Depth.Founder[0]), count(d.Depth.Founder[1]),
				optional(d.FounderMean, d.Measured), optional(d.All, d.Measured), deeper,
			})...)
		}
	}
	return t.buf.Bytes()
}

func readoutColumns(prefix string) []string {
	return []string{prefix + "_w1", prefix + "_w10", prefix + "_w100"}
}

func readoutCells(r [3]float64) []string {
	return []string{number(r[0]), number(r[1]), number(r[2])}
}

func followedColumns(prefix string) []string {
	return concat(
		[]string{prefix + "_id", prefix + "_blobs_at_split", prefix + "_founder_a_at_split", prefix + "_founder_b_at_split",
			prefix + "_end", prefix + "_end_time_s", prefix + "_blobs", prefix + "_founder_a", prefix + "_founder_b"},
		readoutColumns(prefix),
	)
}

func followedCells(f analysis.Followed) []string {
	return concat(
		[]string{count(f.ID), count(f.AtSplit.Blobs), count(f.AtSplit.Founder[0]), count(f.AtSplit.Founder[1]),
			strings.ReplaceAll(f.End, " ", "_"), number(f.Time), count(f.Blobs), count(f.Founder[0]), count(f.Founder[1])},
		readoutCells(f.Readout),
	)
}

var sistersColumns = concat(conditionColumns, []string{"time_s", "family"}, partColumns("parent"),
	readoutColumns("parent"), followedColumns("rich"), followedColumns("poor"))

// sistersTable has one row for every split with a core-rich sister.
func sistersTable(runs []run) []byte {
	var t table
	t.row(sistersColumns...)
	for _, r := range runs {
		for _, s := range r.Outcome.Sisters {
			t.row(concat(condition(r.Params), []string{number(s.Time), familyName(s.Family)}, partCells(s.Parent),
				readoutCells(s.ParentReadout), followedCells(s.Rich), followedCells(s.Poor))...)
		}
	}
	return t.buf.Bytes()
}

// conditionSummary holds the protocol's outcomes for one founder preparation and feedback value.
type conditionSummary struct {
	Founders      int         `json:"founders"`
	Feedback      float64     `json:"feedback"`
	TightStrength float64     `json:"tight_strength"`
	Runs          int         `json:"runs"`
	Events        eventCounts `json:"events"`
	// MedianGelBlobs is the median over runs of the median gel size at the end.
	MedianGelBlobs float64                  `json:"median_of_median_gel_blobs"`
	Retention      analysis.DepthSummary    `json:"retention_by_position"`
	Partition      analysis.VarianceRatio   `json:"partition_at_splits"`
	Family         analysis.FamilySummary   `json:"family_contrast"`
	Sisters        []analysis.SisterSummary `json:"core_poor_sisters"`
	// Added after the first ensembles. Mergers sums the runs' mergers by kind.
	// EligibleSplits is the range of the splits in the lineage of the eligible
	// gels at the last observation, pooled over runs (n is the number of gels).
	// Accounting counts where the parents' founder blobs went at each split.
	// CorePoor says how the core-poor sisters' records ended and for how long
	// they were followed. Foreign sums the runs' foreign founder blobs.
	Mergers        analysis.MergerKinds         `json:"mergers_by_kind"`
	EligibleSplits analysis.Range               `json:"eligible_gel_splits"`
	Accounting     analysis.PartitionAccounting `json:"partition_accounting"`
	CorePoor       analysis.PoorSummary         `json:"core_poor_sister_records"`
	Foreign        analysis.Foreign             `json:"foreign_founder_material"`
}

// comparison sets a feedback condition against the passive runs of the same
// founder preparation and seeds.
type comparison struct {
	Founders int     `json:"founders"`
	Feedback float64 `json:"feedback"`
	Passive  float64 `json:"passive_feedback"`
	// Excess is the family contrast of the feedback runs over the passive runs.
	Excess analysis.ExcessSummary `json:"oriented_excess"`
	// Sisters compares the passive readout of core-poor sisters at each
	// weight with the feedback readout at unit weight. OverlapWeights lists
	// the weights at which the two intervals of the distance from the parent
	// overlap, and UndecidedWeights those where an interval is missing.
	Sisters          []analysis.SisterComparison `json:"core_poor_sisters"`
	OverlapWeights   []float64                   `json:"weights_with_overlapping_intervals"`
	UndecidedWeights []float64                   `json:"weights_without_intervals"`
	// AsWrittenWeights lists the weights at which the protocol's rule holds
	// exactly as written, without the non-overlap condition
	// (analysis.SisterComparison.DistinguishableAsWritten).
	AsWrittenWeights []float64 `json:"weights_distinguishable_as_written"`
}

type summary struct {
	Protocol  string         `json:"protocol"`
	Go        string         `json:"go_version"`
	Platform  string         `json:"platform"`
	Params    network.Params `json:"params"`
	ParamNote string         `json:"params_note"`
	Grid      struct {
		Seeds         []uint64  `json:"seeds"`
		Feedback      []float64 `json:"feedback"`
		Founders      []int     `json:"founders"`
		TightStrength float64   `json:"tight_strength"`
	} `json:"grid"`
	Seconds       float64            `json:"seconds"`
	Observe       float64            `json:"observe_s"`
	MinBlobs      int                `json:"min_blobs"`
	BathNeutral   bool               `json:"bath_neutral"`
	Bath          float64            `json:"bath_tight_fraction"`
	Target        float64            `json:"target"`
	Weights       [3]float64         `json:"readout_weights"`
	BootstrapSeed uint64             `json:"bootstrap_seed"`
	Resamples     int                `json:"bootstrap_resamples"`
	Runs          int                `json:"runs"`
	Conditions    []conditionSummary `json:"conditions"`
	Comparisons   []comparison       `json:"comparisons"`
}

// summaryJSON computes the decision quantities of the protocol for every
// condition of the grid. runs must be in the order of g.params.
func summaryJSON(g grid, pl plan, runs []run, bootSeed uint64, resamples int) ([]byte, error) {
	s := summary{
		Protocol: "iterations/plan-gel-network.md", Go: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Params:    g.Base,
		ParamNote: "seed, feedback and founders are set by the grid for each run",
		Seconds:   pl.Seconds, Observe: pl.Observe, MinBlobs: pl.MinBlobs, BathNeutral: pl.BathNeutral,
		Bath: network.BathPreference(g.Base.Ions), Target: analysis.Target, Weights: analysis.Weights,
		BootstrapSeed: bootSeed, Resamples: resamples, Runs: len(runs),
		Conditions: []conditionSummary{}, Comparisons: []comparison{},
	}
	s.Grid.Seeds, s.Grid.Feedback, s.Grid.Founders, s.Grid.TightStrength = g.Seeds, g.Feedback, g.Founders, g.Base.TightStrength

	// The runs of one condition are consecutive and ordered by seed.
	type key struct {
		founders int
		feedback float64
	}
	family := map[key][]analysis.FamilyResult{}
	sisters := map[key][]analysis.SisterSummary{}
	n := len(g.Seeds)
	at := 0
	for _, founders := range g.Founders {
		for _, feedback := range g.Feedback {
			cell := runs[at : at+n]
			at += n
			c := conditionSummary{Founders: founders, Feedback: feedback, TightStrength: g.Base.TightStrength, Runs: n}
			var depth [][]analysis.DepthRecord
			var partitions [][]analysis.Partition
			var pairs [][]analysis.SisterRecord
			var results []analysis.FamilyResult
			var medians []float64
			var generations [][]int
			for _, r := range cell {
				c.Events.Assembly += r.Events.Assembly
				c.Events.Split += r.Events.Split
				c.Events.Merge += r.Events.Merge
				c.Events.Dissolution += r.Events.Dissolution
				depth = append(depth, r.Outcome.Depth)
				partitions = append(partitions, r.Outcome.Partitions)
				pairs = append(pairs, r.Outcome.Sisters)
				results = append(results, r.Outcome.Family)
				c.Mergers.Add(r.Outcome.Mergers)
				generations = append(generations, r.Outcome.EligibleGenerations)
				c.Foreign.Gels += r.Outcome.Foreign.Gels
				c.Foreign.Blobs += r.Outcome.Foreign.Blobs
				if r.Gels.Gels > 0 {
					medians = append(medians, r.Gels.MedianBlobs)
				}
			}
			c.MedianGelBlobs = analysis.Median(medians)
			c.Retention = analysis.SummarizeDepth(depth)
			c.Partition = analysis.PartitionRatio(partitions, bootSeed, resamples)
			c.Family = analysis.SummarizeFamily(results)
			c.EligibleSplits = analysis.GenerationRange(generations...)
			c.Accounting = analysis.SummarizeAccounting(partitions)
			c.CorePoor = analysis.SummarizePoor(pairs)
			for w := range analysis.Weights {
				c.Sisters = append(c.Sisters, analysis.SummarizeSisters(pairs, w, s.Bath, bootSeed, resamples))
			}
			family[key{founders, feedback}] = results
			sisters[key{founders, feedback}] = c.Sisters
			s.Conditions = append(s.Conditions, c)
		}
	}
	for _, founders := range g.Founders {
		passive, ok := family[key{founders, 0}]
		if !ok {
			continue
		}
		for _, feedback := range g.Feedback {
			if feedback == 0 {
				continue
			}
			c := comparison{
				Founders: founders, Feedback: feedback,
				Excess:         analysis.SummarizeExcess(family[key{founders, feedback}], passive),
				OverlapWeights: []float64{}, UndecidedWeights: []float64{}, AsWrittenWeights: []float64{},
			}
			for w, weight := range analysis.Weights {
				cmp := analysis.CompareSisters(sisters[key{founders, 0}][w], sisters[key{founders, feedback}][0])
				c.Sisters = append(c.Sisters, cmp)
				if cmp.DistinguishableAsWritten {
					c.AsWrittenWeights = append(c.AsWrittenWeights, weight)
				}
				switch {
				case !cmp.Comparable:
					c.UndecidedWeights = append(c.UndecidedWeights, weight)
				case cmp.Overlap:
					c.OverlapWeights = append(c.OverlapWeights, weight)
				}
			}
			s.Comparisons = append(s.Comparisons, c)
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
