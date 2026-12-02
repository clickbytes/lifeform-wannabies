package analysis

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

func part(id, blobs, founderA, founderB int) lineage.Part {
	return lineage.Part{ID: id, Blobs: blobs, Founder: [2]int{founderA, founderB}}
}

func split(time float64, parent lineage.Part, children ...lineage.Part) lineage.Event {
	return lineage.Event{Time: time, Kind: lineage.Split, Before: []lineage.Part{parent}, After: children}
}

func TestHypergeometricVarianceAgainstEnumeration(t *testing.T) {
	choose := func(n, k int) float64 {
		if k < 0 || k > n {
			return 0
		}
		return math.Exp(logChoose(n, k))
	}
	for _, c := range [][3]int{{40, 12, 25}, {20, 10, 8}, {17, 3, 9}, {30, 30, 12}, {30, 0, 12}, {9, 4, 9}} {
		total, marked, n := c[0], c[1], c[2]
		var mean, square float64
		for k := 0; k <= n; k++ {
			p := choose(marked, k) * choose(total-marked, n-k) / choose(total, n)
			mean += p * float64(k)
			square += p * float64(k*k)
		}
		near(t, "mean", HypergeometricMean(total, marked, n), mean)
		if got, want := HypergeometricVariance(total, marked, n), square-mean*mean; math.Abs(got-want) > 1e-9 {
			t.Fatalf("variance(%d, %d, %d) = %v, want %v", total, marked, n, got, want)
		}
	}
	if HypergeometricVariance(1, 1, 1) != 0 || HypergeometricMean(0, 0, 0) != 0 {
		t.Fatal("degenerate populations")
	}
}

func TestSplitPartitions(t *testing.T) {
	events := []lineage.Event{
		split(5, part(1, 40, 12, 0), part(2, 25, 10, 0), part(3, 15, 2, 0)),
		{Time: 6, Kind: lineage.Assembly, After: []lineage.Part{part(4, 9, 0, 0)}},
		// Three sisters: the two largest are compared.
		split(7, part(2, 60, 6, 5), part(5, 10, 0, 0), part(6, 30, 5, 5), part(7, 20, 1, 0)),
		// Nine founder blobs: the parent does not qualify.
		split(8, part(6, 30, 5, 4), part(8, 15, 5, 0), part(9, 15, 0, 4)),
		// One sister merged with another gel in the same interval.
		split(9, part(8, 50, 20, 0), part(10, 30, 15, 0), part(11, 45, 5, 0)),
		{Time: 9, Kind: lineage.Merge, Before: []lineage.Part{part(8, 50, 20, 0), part(9, 25, 0, 4)}, After: []lineage.Part{part(11, 45, 5, 0)}},
		// The founder blobs all left with fragments: the sisters hold none.
		split(10, part(10, 30, 15, 0), part(12, 10, 0, 0), part(13, 9, 0, 0)),
	}
	family := func(id int) int { return id % 2 }
	got := SplitPartitions(events, family, MinParentFounder)
	if len(got) != 5 {
		t.Fatalf("got %d partitions, want 5", len(got))
	}

	p := got[0]
	equal(t, "sisters", [3]any{p.Sisters, p.Large, p.Small}, [3]any{2, part(2, 25, 10, 0), part(3, 15, 2, 0)})
	if !p.Clean || !p.Qualifies || !p.Used || p.Family != 1 || p.Time != 5 {
		t.Fatalf("first split: %+v", p)
	}
	near(t, "share", p.Share, 10.0/12)
	near(t, "expected", p.Expected, 25.0/40)
	near(t, "null variance", p.NullVariance, 25*0.3*0.7*(15.0/39)/144)

	p = got[1]
	equal(t, "three sisters", [3]any{p.Sisters, p.Large, p.Small}, [3]any{3, part(6, 30, 5, 5), part(7, 20, 1, 0)})
	near(t, "share with both origins", p.Share, 10.0/11)
	near(t, "expected", p.Expected, 30.0/50)
	if !p.Used || p.Family != 0 {
		t.Fatalf("three-way split: %+v", p)
	}

	if p = got[2]; p.Qualifies || p.Used || !p.Clean {
		t.Fatalf("nine founder blobs: %+v", p)
	}
	// Equal sizes: the lower ID is the first sister.
	equal(t, "tie", p.Large.ID, 8)

	if p = got[3]; p.Clean || p.Used || !p.Qualifies || p.Large.ID != 11 {
		t.Fatalf("split with a merged sister: %+v", p)
	}
	if p = got[4]; p.Used || !p.Qualifies || !p.Clean || p.Share != 0 || p.NullVariance != 0 {
		t.Fatalf("sisters without founder blobs: %+v", p)
	}

	if p := SplitPartitions(events[:1], nil, 13)[0]; p.Family != -1 || p.Qualifies || p.Used {
		t.Fatalf("without a family and with a higher minimum: %+v", p)
	}
	equal(t, "no events", SplitPartitions(nil, nil, 10), []Partition{})
}

// used returns a partition that enters the ratio with the given numbers.
func used(share, expected, variance float64) Partition {
	return Partition{Used: true, Share: share, Expected: expected, NullVariance: variance}
}

func TestPartitionRatioByHand(t *testing.T) {
	bySeed := [][]Partition{
		{used(0.9, 0.5, 0.02), used(0.4, 0.5, 0.03), {Share: 1, Expected: 0, NullVariance: 5}}, // the last is not used
		{used(0.2, 0.6, 0.05)},
		{},
	}
	r := PartitionRatio(bySeed, 1, 2000)
	equal(t, "counts", [3]int{r.Splits, r.Seeds, r.TotalSeeds}, [3]int{3, 2, 3})
	near(t, "observed", r.Observed, (0.16+0.01+0.16)/3)
	near(t, "null", r.Null, 0.10/3)
	near(t, "ratio", r.Ratio, 3.3)
	if !r.OK || !r.Interval.OK || r.Resamples != 2000 {
		t.Fatalf("ratio: %+v", r)
	}
	// With two seeds a resample is one of: seed 1 twice, seed 2 twice, one of each.
	lowest, highest := 0.16/0.05, 0.17/0.05
	if r.Interval.Low < lowest-1e-9 || r.Interval.High > highest+1e-9 || r.Interval.Low > r.Ratio || r.Interval.High < r.Ratio {
		t.Fatalf("interval %+v outside [%v, %v]", r.Interval, lowest, highest)
	}
	if !r.Supported {
		t.Fatal("an interval above one supports unequal partition")
	}

	// The same seed gives the same interval, and another seed may differ only in the resampling.
	equal(t, "repeat", PartitionRatio(bySeed, 1, 2000), r)
	if again := PartitionRatio(bySeed, 2, 2000); again.Ratio != r.Ratio {
		t.Fatalf("the ratio depends on the bootstrap seed: %v against %v", again.Ratio, r.Ratio)
	}

	// One seed: a ratio and no interval, so no support.
	one := PartitionRatio(bySeed[:1], 1, 2000)
	near(t, "ratio of one seed", one.Ratio, 0.17/0.05)
	if !one.OK || one.Interval.OK || one.Supported {
		t.Fatalf("one seed: %+v", one)
	}
	// Nothing to use.
	if none := PartitionRatio([][]Partition{{}, {{Share: 1}}}, 1, 2000); none.OK || none.Splits != 0 || none.Interval.OK {
		t.Fatalf("no splits: %+v", none)
	}
}

// randomSplits draws splits of gels whose founder blobs are allocated at
// random (cluster 1) or travel in clusters of the given size.
func randomSplits(rng *rand.Rand, seeds, perSeed, cluster int) [][]Partition {
	var bySeed [][]Partition
	id := 1
	for s := 0; s < seeds; s++ {
		var events []lineage.Event
		for i := 0; i < perSeed; i++ {
			total := 40 + rng.IntN(80)
			founders := cluster * ((10 + rng.IntN(total/3)) / cluster)
			if founders < 10 {
				founders += cluster
			}
			first := 8 + rng.IntN(total-15)
			// Deal the gel's blobs to the first sister in clusters: a founder
			// cluster goes to one sister whole.
			order := rng.Perm(total / cluster)
			k, n := 0, 0
			for _, unit := range order {
				if n >= first {
					break
				}
				n += cluster
				if unit < founders/cluster {
					k += cluster
				}
			}
			events = append(events, split(float64(i), part(id, total, founders, 0), part(id+1, n, k, 0), part(id+2, total-n, founders-k, 0)))
			id += 3
		}
		bySeed = append(bySeed, SplitPartitions(events, nil, MinParentFounder))
	}
	return bySeed
}

func TestPartitionRatioUnderTheNullAndUnderClustering(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 12))
	null := PartitionRatio(randomSplits(rng, 24, 80, 1), 5, 2000)
	if null.Splits != 24*80 || null.Seeds != 24 {
		t.Fatalf("null splits: %+v", null)
	}
	if null.Ratio < 0.85 || null.Ratio > 1.15 || null.Interval.Low > 1 || null.Interval.High < 1 || null.Supported {
		t.Fatalf("random allocation should give a ratio near one: %+v", null)
	}
	// Founder blobs that move five at a time vary about five times as much.
	clustered := PartitionRatio(randomSplits(rng, 24, 80, 5), 5, 2000)
	if clustered.Ratio < 3 || clustered.Ratio > 7 || !clustered.Supported {
		t.Fatalf("clustered allocation should give a ratio near five: %+v", clustered)
	}
}
