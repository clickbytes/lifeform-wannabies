package lineage

import "sort"

// linkThreshold is the number of shared blobs at which a previous gel of
// prevSize blobs and a new gel of newSize blobs are linked: a piece that is
// itself a gel, or half of the smaller gel. See the package comment.
func linkThreshold(minBlobs, prevSize, newSize int) int {
	half := (min(prevSize, newSize) + 1) / 2
	return max(1, min(minBlobs, half))
}

// link is a previous gel that shares enough blobs with a new gel.
type link struct {
	prev   int // ID of the previous gel
	shared int // blobs in both
}

// match gives every new gel an ID, in ids, and returns the events between the
// previous observation and this one. recs are the new gels in the order of
// their first blob. New IDs are handed out in that order.
func (t *Tracker) match(recs []Gel, ids []int, now float64) []Event {
	sources := make([][]link, len(recs))
	products := make(map[int][]int, len(t.live)) // previous ID to the indices of its products
	counts := map[int]int{}
	for j, rec := range recs {
		clear(counts)
		for _, b := range rec.Blobs {
			if int(b) < len(t.label) && t.label[b] != 0 {
				counts[int(t.label[b])]++
			}
		}
		prev := make([]int, 0, len(counts))
		for id := range counts {
			prev = append(prev, id)
		}
		sort.Ints(prev)
		for _, id := range prev {
			if counts[id] >= linkThreshold(t.minBlobs, len(t.gels[id-1].Blobs), len(rec.Blobs)) {
				sources[j] = append(sources[j], link{prev: id, shared: counts[id]})
				products[id] = append(products[id], j)
			}
		}
	}

	// A gel that continues overwrites its record, so the parts of the gels
	// that end are taken first.
	before := make(map[int]Part, len(t.live))
	for _, id := range t.live {
		if len(products[id]) != 1 || len(sources[products[id][0]]) != 1 {
			before[id] = t.part(id)
		}
	}

	for j, rec := range recs {
		src := sources[j]
		switch {
		case len(src) == 0:
			ids[j] = t.add(rec, FamilyNew, 0, nil, 0, 1<<FamilyNew, now)
		case len(src) == 1 && len(products[src[0].prev]) == 1:
			id := src[0].prev
			old := &t.gels[id-1]
			rec.ID, rec.Parents, rec.Family = id, old.Parents, old.Family
			rec.Generation, rec.Born = old.Generation, old.Born
			*old = rec
			ids[j] = id
		case len(src) == 1:
			id := src[0].prev
			parent := t.gels[id-1]
			ids[j] = t.add(rec, parent.Family, parent.Generation+1, []int{id}, id, t.info[id-1].roots, now)
		default:
			family, main := t.mergeFamily(src)
			parents := make([]int, len(src))
			var roots uint8
			for i, l := range src {
				parents[i] = l.prev
				roots |= t.info[l.prev-1].roots
			}
			generation := t.gels[main.prev-1].Generation
			if len(products[main.prev]) > 1 {
				generation++
			}
			ids[j] = t.add(rec, family, generation, parents, main.prev, roots, now)
		}
	}

	events := []Event{}
	parts := func(indices []int) []Part {
		out := make([]Part, len(indices))
		for i, j := range indices {
			out[i] = t.part(ids[j])
		}
		sort.Slice(out, func(a, b int) bool { return out[a].ID < out[b].ID })
		return out
	}
	for _, id := range t.live {
		if len(products[id]) > 1 {
			events = append(events, Event{Time: now, Kind: Split, Before: []Part{before[id]}, After: parts(products[id])})
		}
	}
	for j, src := range sources {
		if len(src) > 1 {
			from := make([]Part, len(src))
			for i, l := range src {
				from[i] = before[l.prev]
			}
			events = append(events, Event{Time: now, Kind: Merge, Before: from, After: parts([]int{j})})
		}
	}
	for _, id := range t.live {
		if len(products[id]) == 0 {
			events = append(events, Event{Time: now, Kind: Dissolution, Before: []Part{before[id]}, After: []Part{}})
		}
	}
	for j, src := range sources {
		if len(src) == 0 {
			events = append(events, Event{Time: now, Kind: Assembly, Before: []Part{}, After: parts([]int{j})})
		}
	}
	return events
}

// mergeFamily gives the family of a merger's product and the source whose
// generation and ancestry it takes: the one sharing the most blobs with it
// (ties: the larger source, then the lower ID, as src is in ascending order).
// With SetBathNeutral on, bath gels are passed over when a founder-derived
// source exists.
func (t *Tracker) mergeFamily(src []link) (int, link) {
	skipBath := false
	if t.bathNeutral {
		for _, l := range src {
			skipBath = skipBath || t.gels[l.prev-1].Family != FamilyNew
		}
	}
	decide := func(l link) bool { return !skipBath || t.gels[l.prev-1].Family != FamilyNew }
	var main link
	family, have := FamilyNew, false
	for _, l := range src {
		if !decide(l) {
			continue
		}
		f := t.gels[l.prev-1].Family
		if !have {
			family, main, have = f, l, true
			continue
		}
		if f != family {
			family = FamilyMixed
		}
		if l.shared > main.shared || l.shared == main.shared &&
			len(t.gels[l.prev-1].Blobs) > len(t.gels[main.prev-1].Blobs) {
			main = l
		}
	}
	return family, main
}
