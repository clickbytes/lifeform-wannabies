package analysis

import (
	"math"
	"reflect"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// field returns n unbound, loose bath blobs on a grid inside an 80 × 50 field.
func field(n int, time float64) network.Snapshot {
	s := network.Snapshot{Time: time, Width: 80, Height: 50, Blobs: make([]network.Blob, n)}
	for i := range s.Blobs {
		s.Blobs[i] = network.Blob{X: 10 + float64(i%50), Y: 5 + float64(i/50), Origin: network.OriginBath, Joined: -1}
	}
	return s
}

// span lists the blobs from to through to.
func span(from, to int) []int32 {
	out := make([]int32, 0, to-from+1)
	for i := from; i <= to; i++ {
		out = append(out, int32(i))
	}
	return out
}

func join(groups ...[]int32) []int32 {
	var out []int32
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

// chain bonds the given blobs one to the next.
func chain(s *network.Snapshot, blobs []int32) {
	for i := 1; i < len(blobs); i++ {
		a, b := blobs[i-1], blobs[i]
		if a > b {
			a, b = b, a
		}
		s.Bonds = append(s.Bonds, network.Bond{A: a, B: b})
	}
}

func setOrigin(s *network.Snapshot, blobs []int32, origin int8) {
	for _, b := range blobs {
		s.Blobs[b].Origin = origin
	}
}

func setTight(s *network.Snapshot, blobs []int32) {
	for _, b := range blobs {
		s.Blobs[b].Tight = true
	}
}

// scene builds a snapshot of 400 blobs in which blobs 0–11 have origin A and
// 12–23 origin B, with one chain for each group given. tight lists the tight blobs.
func scene(time float64, tight []int32, groups ...[]int32) network.Snapshot {
	s := field(400, time)
	setOrigin(&s, span(0, 11), network.OriginA)
	setOrigin(&s, span(12, 23), network.OriginB)
	setTight(&s, tight)
	for _, g := range groups {
		chain(&s, g)
	}
	return s
}

// watch feeds snapshots to a tracker and to the observers given.
type observer interface {
	Observe(network.Snapshot, *lineage.Tracker, []lineage.Event)
}

func watch(snapshots []network.Snapshot, observers ...observer) *lineage.Tracker {
	t := lineage.NewTracker(8)
	for _, s := range snapshots {
		events := t.Observe(s)
		for _, o := range observers {
			o.Observe(s, t, events)
		}
	}
	return t
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 || math.IsNaN(got) {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: got %+v, want %+v", what, got, want)
	}
}
