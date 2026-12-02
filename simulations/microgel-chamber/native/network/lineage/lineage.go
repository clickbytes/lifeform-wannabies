// Package lineage follows gels through time. A gel is a connected component
// of the bond graph with at least a minimum number of blobs. Protocol:
// iterations/plan-gel-network.md.
//
// The types and signatures in this file are the frozen contract. The rules the
// protocol leaves open are stated here and in match.go.
//
// # Matching rule
//
// Two observations are compared by the blobs their gels share. A previous gel
// P and a new gel N are linked when the number of blobs they share is at least
//
//	min(minBlobs, ceil(min(|P|, |N|) / 2))
//
// that is, when the shared piece is itself large enough to be a gel, or is at
// least half of the smaller of the two gels. The first clause follows the
// protocol's definitions (a split and a merger involve gels, so a fragment
// below the minimum that moves from one large gel to another is erosion of
// the first and growth of the second). The second clause keeps the identity of
// a small gel that turns over a few blobs between observations.
//
// The sources of a new gel are the previous gels linked to it, and the
// products of a previous gel are the new gels linked to it. Then, for a new gel:
//
//   - no source: assembly. It gets a new ID, FamilyNew and generation 0.
//   - one source that has this gel as its only product: the same gel. It keeps its ID.
//   - one source that has several products: a child of a split. It gets a new
//     ID, the source as its parent, the source's family and its generation plus one.
//   - several sources: the product of a merger. It gets a new ID and all the
//     sources as parents. Its family is their common family, or FamilyMixed
//     when they differ. Its generation is that of the parent that contributed
//     the most blobs (ties: the larger parent, then the lower ID), plus one if
//     that parent also split in the same interval.
//
// A previous gel with several products is reported as a split whose After
// side lists all of them, and a new gel with several sources as a merger. A
// split and a merger in the same interval therefore give both events, and the
// gel they share appears in After of both. A split is clean when none of its
// children is also the product of a merger. A previous gel with no product is
// a dissolution, whether its blobs dispersed or joined other gels in pieces
// below the link threshold.
//
// The first observation has no predecessor and gives no events. Its gels are
// the founders: a gel in which more than half of the blobs have origin A is
// family A, likewise for B, and any other gel is FamilyNew. IDs start at 1 and
// go to the family A gels first, then family B, then the rest.
package lineage

import (
	"sort"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// Families. A gel that nucleates from the bath starts a new family.
const (
	FamilyA     = 0
	FamilyB     = 1
	FamilyNew   = 2 // descends from a nucleus that formed from bath polymer
	FamilyMixed = 3 // descends from a merger of gels of different families
)

// Event kinds.
const (
	Assembly    = "assembly"    // a component first reaches the minimum size
	Split       = "split"       // one gel becomes two or more gels
	Merge       = "merge"       // two or more gels become one
	Dissolution = "dissolution" // a gel falls below the minimum size without a gel descendant
)

// Gel is a tracked gel at the latest observation that contained it.
type Gel struct {
	ID int `json:"id"`
	// Parents is empty for a founder or a nucleus, holds one ID for a split
	// child and several after a merger. The IDs are ascending.
	Parents []int `json:"parents"`
	Family  int   `json:"family"`
	// Generation counts the splits along the lineage. A merger takes the
	// larger parent's value.
	Generation int     `json:"generation"`
	Born       float64 `json:"born_s"`
	Blobs      []int32 `json:"blobs"` // blob indices, ascending
	// Tight is the fraction of the blobs that are tight.
	Tight float64 `json:"tight"`
	// Founder counts the blobs of origin A and of origin B.
	Founder [2]int `json:"founder"`
	// CX, CY is the centroid and Rg the radius of gyration, in µm, computed
	// with the gel unwrapped across the periodic x boundary. CX lies in [0, Width).
	CX float64 `json:"cx"`
	CY float64 `json:"cy"`
	Rg float64 `json:"rg"`
}

// Part describes one gel on either side of a split or merger.
type Part struct {
	ID      int    `json:"id"`
	Blobs   int    `json:"blobs"`
	Founder [2]int `json:"founder"`
}

// Event is a change in the set of gels between two observations. For a split,
// Before holds the parent and After the children. For a merger, Before holds
// the parents and After the product. Assembly has only After, dissolution only Before.
//
// Time is the time of the observation where the change is first seen. The
// After side is recorded at that observation and the Before side at the one
// before it, the last that contained those gels. Parts are in ascending ID order.
type Event struct {
	Time   float64 `json:"time_s"`
	Kind   string  `json:"kind"`
	Before []Part  `json:"before"`
	After  []Part  `json:"after"`
}

// Tracker assigns persistent IDs to gels across observations.
type Tracker struct {
	minBlobs    int
	bathNeutral bool    // see SetBathNeutral
	seen        int     // observations so far
	gels        []Gel   // gels[id-1] is the latest record of gel id
	info        []info  // info[id-1] belongs to gel id
	live        []int   // IDs in the latest observation, ascending
	label       []int32 // gel ID of each blob at the latest observation, 0 for none
	events      []Event
}

// info is what the tracker knows about a gel beyond its public record.
type info struct {
	main  int     // the parent Ancestry follows, 0 for none
	roots uint8   // one bit for each family among the gel and all its ancestors
	seen  float64 // time of the latest observation that contained the gel
}

// NewTracker returns a tracker that treats components of at least minBlobs blobs as gels.
// A minimum below one is read as one.
func NewTracker(minBlobs int) *Tracker {
	if minBlobs < 1 {
		minBlobs = 1
	}
	return &Tracker{minBlobs: minBlobs}
}

// SetBathNeutral chooses how a merger treats a gel that nucleated from the
// bath (FamilyNew). By default, as the protocol reads literally, it is a family
// like any other, so that a merger of a founder's descendant with a bath gel is
// FamilyMixed. When on, a bath gel is neutral: the product keeps the family of
// the founder-derived sources, is FamilyMixed only when those differ or one of
// them is already mixed, and is FamilyNew when every source is. The generation
// and the parent Ancestry follows are then taken from the founder-derived
// sources too, so that merging a founder line with a young bath gel does not
// reset its count of splits. Call it before the first Observe.
func (t *Tracker) SetBathNeutral(on bool) { t.bathNeutral = on }

// BathNeutral reports the setting of SetBathNeutral.
func (t *Tracker) BathNeutral() bool { return t.bathNeutral }

// MinBlobs is the smallest number of blobs in a gel.
func (t *Tracker) MinBlobs() int { return t.minBlobs }

// Observations is the number of snapshots observed so far.
func (t *Tracker) Observations() int { return t.seen }

// Observe labels the gels of a snapshot, matches them with the previous
// observation by shared blobs and returns the events since then. Snapshots
// must come from one run in increasing time. The snapshot is not retained.
func (t *Tracker) Observe(s network.Snapshot) []Event {
	g := newGraph(&s)
	comps := g.components(t.minBlobs)
	recs := make([]Gel, len(comps))
	for j, blobs := range comps {
		recs[j] = g.describe(blobs)
	}
	ids := make([]int, len(comps))
	events := []Event{}
	if t.seen == 0 {
		for _, j := range founderOrder(recs) {
			family := startFamily(recs[j])
			ids[j] = t.add(recs[j], family, 0, nil, 0, 1<<family, s.Time)
		}
	} else {
		events = t.match(recs, ids, s.Time)
	}
	t.seen++

	t.live = append(t.live[:0], ids...)
	sort.Ints(t.live)
	if cap(t.label) < len(s.Blobs) {
		t.label = make([]int32, len(s.Blobs))
	}
	t.label = t.label[:len(s.Blobs)]
	clear(t.label)
	for j, blobs := range comps {
		t.info[ids[j]-1].seen = s.Time
		for _, b := range blobs {
			t.label[b] = int32(ids[j])
		}
	}
	t.events = append(t.events, events...)
	return events
}

// Gels returns the gels of the latest observation, ordered by ID. The slices
// inside a Gel are shared with the tracker and must not be changed.
func (t *Tracker) Gels() []Gel {
	out := make([]Gel, len(t.live))
	for i, id := range t.live {
		out[i] = t.gels[id-1]
	}
	return out
}

// Events returns every event so far, in time order. Events of one observation
// are ordered splits, mergers, dissolutions, assemblies, each by ascending ID.
func (t *Tracker) Events() []Event { return t.events[:len(t.events):len(t.events)] }

// Gel returns the latest record of a gel, living or gone, by ID.
func (t *Tracker) Gel(id int) (Gel, bool) {
	if id < 1 || id > len(t.gels) {
		return Gel{}, false
	}
	return t.gels[id-1], true
}

// Alive reports whether the gel was present at the latest observation.
func (t *Tracker) Alive(id int) bool {
	i := sort.SearchInts(t.live, id)
	return i < len(t.live) && t.live[i] == id
}

// LastSeen is the time of the latest observation that contained the gel.
func (t *Tracker) LastSeen(id int) (float64, bool) {
	if id < 1 || id > len(t.gels) {
		return 0, false
	}
	return t.info[id-1].seen, true
}

// Descends reports whether the gel or any of its ancestors, through every
// parent of every merger, belonged to the family. For a FamilyMixed gel it
// tells which families were merged into it.
func (t *Tracker) Descends(id, family int) bool {
	if id < 1 || id > len(t.gels) || family < 0 || family > 7 {
		return false
	}
	return t.info[id-1].roots&(1<<family) != 0
}

// Ancestry returns the chain of IDs from the earliest ancestor to id,
// following the larger parent at a merger. It is nil for an unknown ID.
func (t *Tracker) Ancestry(id int) []int {
	if id < 1 || id > len(t.gels) {
		return nil
	}
	var chain []int
	for at := id; at != 0; at = t.info[at-1].main {
		chain = append(chain, at)
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain
}

// add registers a new gel and returns its ID.
func (t *Tracker) add(rec Gel, family, generation int, parents []int, main int, roots uint8, now float64) int {
	rec.ID = len(t.gels) + 1
	rec.Family = family
	rec.Generation = generation
	rec.Born = now
	rec.Parents = append([]int{}, parents...)
	t.gels = append(t.gels, rec)
	t.info = append(t.info, info{main: main, roots: roots, seen: now})
	return rec.ID
}

// part is the event record of a gel's latest observation.
func (t *Tracker) part(id int) Part {
	g := &t.gels[id-1]
	return Part{ID: id, Blobs: len(g.Blobs), Founder: g.Founder}
}

// startFamily is the family of a gel at the first observation.
func startFamily(g Gel) int {
	switch n := len(g.Blobs); {
	case 2*g.Founder[0] > n:
		return FamilyA
	case 2*g.Founder[1] > n:
		return FamilyB
	}
	return FamilyNew
}

// founderOrder is the order in which the gels of the first observation get
// their IDs: family A, then B, then the rest. Within a family the gel holding
// more blobs of that origin comes first, then the one with the lower first blob.
func founderOrder(recs []Gel) []int {
	order := make([]int, len(recs))
	for i := range order {
		order[i] = i
	}
	own := func(g Gel) int {
		if f := startFamily(g); f <= FamilyB {
			return g.Founder[f]
		}
		return 0
	}
	sort.SliceStable(order, func(a, b int) bool {
		ga, gb := recs[order[a]], recs[order[b]]
		if fa, fb := startFamily(ga), startFamily(gb); fa != fb {
			return fa < fb
		}
		if oa, ob := own(ga), own(gb); oa != ob {
			return oa > ob
		}
		return ga.Blobs[0] < gb.Blobs[0]
	})
	return order
}
