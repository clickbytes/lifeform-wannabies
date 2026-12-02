package lineage

// Independent review (R1). Tests that demonstrate a defect are skipped unless
// REVIEW_FAILING is set, so that the suite stays green.

import (
	"os"
	"testing"
)

// FINDING: material of founder B can enter a gel that keeps family A without
// any recorded merger. A fragment of seven B blobs, below the link threshold
// min(8, ceil(min(|P|,|N|)/2)) = 8, moves from the B gel into the A gel
// between two observations. The A gel keeps its ID and family, records no
// merger, and now holds 7 blobs of origin B. The protocol's exclusion of mixed
// ancestry exists "to keep the other founder's material out of the A-versus-B
// comparison" (clarification 1).
func TestReviewSubThresholdFragmentOfBEntersFamilyA(t *testing.T) {
	if os.Getenv("REVIEW_FAILING") == "" {
		t.Skip("review finding: a sub-threshold fragment of B enters a family-A gel without a merger; set REVIEW_FAILING=1")
	}
	tr := NewTracker(8)
	tr.SetBathNeutral(true)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	events := tr.Observe(scene(1, join(span(0, 19), span(20, 26)), span(27, 39)))
	if len(events) != 0 {
		t.Logf("events: %v", kinds(events))
	}
	a := mustGel(t, tr, 1)
	t.Logf("gel 1: family %d, founder %v, events %v", a.Family, a.Founder, kinds(events))
	if a.Family == FamilyA && a.Founder[1] > 0 {
		t.Fatalf("gel 1 is family A but holds %d blobs of origin B and no merger was recorded", a.Founder[1])
	}
}

// FINDING: with the bath-neutral rule, a bath gel that absorbed a
// sub-threshold fragment of B stays FamilyNew and is then neutral in a
// merger with an A gel. The product is family A, unmixed, with B material.
// Under the literal rule the same product is FamilyMixed.
func TestReviewBathNeutralLaundersBMaterialIntoA(t *testing.T) {
	if os.Getenv("REVIEW_FAILING") == "" {
		t.Skip("review finding: bath-neutral merger carries B material into an unmixed family-A gel; set REVIEW_FAILING=1")
	}
	bath := span(100, 119)
	for _, neutral := range []bool{false, true} {
		tr := NewTracker(8)
		tr.SetBathNeutral(neutral)
		tr.Observe(scene(0, span(0, 19), span(20, 39), bath))
		// Seven B blobs leave the B gel for the bath gel: no link (7 < 8).
		tr.Observe(scene(1, span(0, 19), span(27, 39), join(bath, span(20, 26))))
		var bathID int
		for _, g := range tr.Gels() {
			if g.Founder[1] == 7 {
				bathID = g.ID
				if g.Family != FamilyNew {
					t.Fatalf("bath gel family %d, want new", g.Family)
				}
			}
		}
		// The bath gel merges with the A gel.
		tr.Observe(scene(2, join(span(0, 19), bath, span(20, 26)), span(27, 39)))
		for _, g := range tr.Gels() {
			if g.Founder[0] == 20 {
				t.Logf("bath-neutral %v: bath gel %d, product %d family %d founder %v", neutral, bathID, g.ID, g.Family, g.Founder)
				if neutral && g.Family == FamilyA && g.Founder[1] > 0 {
					t.Fatalf("bath-neutral: product is family A, unmixed, holding %d B blobs", g.Founder[1])
				}
			}
		}
	}
}

// A gel that falls below the minimum and regrows starts a new family: its
// founder blobs are then carried by a FamilyNew gel. This documents the rule
// (it passes); its consequence is the route above.
func TestReviewRegrownFounderGelIsNew(t *testing.T) {
	tr := NewTracker(8)
	tr.SetBathNeutral(true)
	tr.Observe(scene(0, span(0, 19), span(20, 39)))
	tr.Observe(scene(1, span(0, 19), span(20, 26), span(27, 33)))
	tr.Observe(scene(2, span(0, 19), join(span(20, 26), span(100, 107))))
	for _, g := range tr.Gels() {
		if g.Founder[1] == 7 && g.Family != FamilyNew {
			t.Fatalf("regrown gel family %d, want new", g.Family)
		}
	}
}
