package network

// Independent review (R1). Seeds 5000 and above. Tests that demonstrate a
// defect are skipped unless REVIEW_FAILING is set.

import (
	"math"
	"os"
	"testing"
)

// Feedback = 0 gives exactly the bath preference whatever the neighbours.
func TestReviewFeedbackZeroIgnoresNeighbours(t *testing.T) {
	for _, n := range []int{1, 2, 4, 8} {
		for _, ions := range []float64{0, 0.3, 0.75, 1} {
			for q := 0.0; q <= 1; q += 0.05 {
				for _, has := range []bool{false, true} {
					if got := TightProbability(0, n, ions, q, has); got != BathPreference(ions) {
						t.Fatalf("n %d ions %v q %v: %v, want %v", n, ions, q, got, BathPreference(ions))
					}
				}
			}
		}
	}
}

// sense counts bonded blobs within SenseRange across the periodic seam,
// leaves out unbound blobs, itself and blobs out of range.
func TestReviewSenseAcrossTheSeam(t *testing.T) {
	p := physicsParams()
	p.Blobs = 8
	p.Valence = 2
	p.Seed = 5001
	w := bareWorld(t, p)
	place := func(i int, x, y float64) { w.x[i], w.y[i] = x, y }
	place(0, 0.2, 25)   // the recruit, unbound
	place(1, 79.6, 25)  // bonded, tight, 0.6 across the seam
	place(2, 79.1, 25)  // its partner, 1.1 across the seam: in range
	place(3, 1.0, 25)   // bonded, loose, 0.8 away
	place(4, 1.5, 25)   // partner of 3, 1.3 away: out of range
	place(5, 0.5, 25.3) // unbound, close: not sensed
	place(6, 40, 40)
	place(7, 40, 45)
	w.testBond(1, 2, true, false)
	w.testBond(3, 4, false, false)
	w.buildGrid()
	seen, tight := w.sense(0)
	if seen != 3 || tight != 1 {
		t.Fatalf("seen %d tight %d, want 3 and 1", seen, tight)
	}
	// A bonded blob does not sense itself.
	if s, _ := w.sense(1); s != 1 { // only blob 2 (0.5 away); 3 is 1.4 away across the seam
		t.Fatalf("blob 1 senses %d, want 1", s)
	}
}

// A bond straddling the seam at its rest length pulls with no force, and a
// stretched one pulls the two ends together across the seam.
func TestReviewBondAcrossTheSeam(t *testing.T) {
	p := physicsParams()
	p.Blobs = 4
	p.Seed = 5002
	w := bareWorld(t, p)
	w.x[0], w.y[0] = 79.8, 25
	w.x[1], w.y[1] = 0.4, 25 // 0.6 apart through the seam = 2 * RadiusLoose
	w.x[2], w.y[2] = 40, 10
	w.x[3], w.y[3] = 40, 40
	w.testBond(0, 1, false, false)
	clear(w.fx)
	clear(w.fy)
	w.bondPass()
	if math.Abs(w.fx[0]) > 1e-12 || math.Abs(w.fx[1]) > 1e-12 {
		t.Fatalf("rest-length bond across the seam pulls: %v %v", w.fx[0], w.fx[1])
	}
	w.x[1] = 0.6 // stretched by 0.2
	clear(w.fx)
	w.bondPass()
	want := p.BondStiffness * 0.2
	if math.Abs(w.fx[0]-want) > 1e-12 || math.Abs(w.fx[1]+want) > 1e-12 {
		t.Fatalf("stretched bond: fx %v %v, want %v and %v", w.fx[0], w.fx[1], want, -want)
	}
	s := w.Snapshot()
	if math.Abs(s.Bonds[0].Tension-want) > 1e-12 {
		t.Fatalf("snapshot tension %v, want %v", s.Bonds[0].Tension, want)
	}
}

// The two founders sit at (W/4, H/4) and (3W/4, 3H/4), mirror images under
// the point inversion (x, y) -> (W - x, H - y), which also reverses the shear
// flow. With equal blob sizes, no noise, no kinetics and no bath, the two
// founders must drift with opposite velocities and keep identical shapes.
func TestReviewFoundersAreMirrorImages(t *testing.T) {
	p := DefaultParams()
	p.Seed = 5003
	p.Blobs = 2 * p.FounderBlobs
	p.RadiusTight = p.RadiusLoose // packing then changes nothing mechanical
	p.OffRate, p.OffRateNoIons, p.OnRate = 0, 0, 0
	w, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	w.noNoise = true
	nf := p.FounderBlobs
	centroid := func(first int) (float64, float64) {
		// unwrap around the first blob of the founder
		cx, cy := 0.0, 0.0
		for k := 0; k < nf; k++ {
			cx += w.x[first] + w.wrapDx(w.x[first+k]-w.x[first])
			cy += w.y[first+k]
		}
		return cx / float64(nf), cy / float64(nf)
	}
	ax0, ay0 := centroid(0)
	bx0, by0 := centroid(nf)
	if math.Abs(ax0-p.Width/4) > 1e-9 || math.Abs(ay0-p.Height/4) > 1e-9 ||
		math.Abs(bx0-3*p.Width/4) > 1e-9 || math.Abs(by0-3*p.Height/4) > 1e-9 {
		t.Fatalf("founder centres (%v, %v) and (%v, %v)", ax0, ay0, bx0, by0)
	}
	w.Advance(3000)
	ax, ay := centroid(0)
	bx, by := centroid(nf)
	dax := w.wrapDx(ax - ax0)
	dbx := w.wrapDx(bx - bx0)
	t.Logf("after 3 s: A moved (%.6f, %.3g), B moved (%.6f, %.3g)", dax, ay-ay0, dbx, by-by0)
	if math.Abs(dax+dbx) > 1e-6 || math.Abs((ay-ay0)-(by-by0)) > 1e-6 {
		t.Fatalf("founders do not drift as mirror images")
	}
	worst := 0.0
	for k := 0; k < nf; k++ {
		rax := w.wrapDx(w.x[k] - w.x[0])
		rbx := w.wrapDx(w.x[nf+k] - w.x[nf])
		worst = math.Max(worst, math.Abs(rax-rbx)+math.Abs((w.y[k]-w.y[0])-(w.y[nf+k]-w.y[nf])))
	}
	if worst > 1e-6 {
		t.Fatalf("founder shapes differ by %v µm", worst)
	}
}

// FINDING (minor): a blob whose only bond ruptures in the same step in which
// it forms a new bond is never unbound in the engine's bookkeeping. Bonds
// form (pass 4) before ruptures are applied (pass 5), so the blob changes
// partner, possibly to another gel, keeping its packing state and Joined
// time, without the recruitment draw the protocol attaches to joining.
func TestReviewPartnerSwitchSkipsTheDraw(t *testing.T) {
	if os.Getenv("REVIEW_FAILING") == "" {
		t.Skip("review finding (minor): a same-step partner switch keeps the packing state; set REVIEW_FAILING=1")
	}
	p := physicsParams()
	p.Blobs = 4
	p.Valence = 2
	p.OnRate, p.Ions, p.Feedback = 1e6, 1, 1 // formation certain within a step
	p.OffRate = 1e6                          // rupture certain within a step
	p.Seed = 5004
	w := bareWorld(t, p)
	w.frozen = true
	// 0-1 bonded, both tight. Blob 2 loose and bonded to 3 (loose), and within
	// capture of blob 1. Under full feedback with only loose bonded
	// neighbours a recruit draws loose.
	w.x[0], w.y[0] = 10, 25
	w.x[1], w.y[1] = 10.4, 25
	w.x[2], w.y[2] = 10.4+0.5+0.05, 25
	w.x[3], w.y[3] = 10.4+0.5+0.05+0.6, 25
	w.testBond(0, 1, true, true)
	w.testBond(2, 3, false, false)
	w.Advance(1)
	t.Logf("blob 1: bonds %d, tight %v, joined %v; bonded to 2: %v", w.nb[1], w.tight[1], w.joined[1], w.bonded(1, 2))
	if w.bonded(1, 2) && w.tight[1] && w.joined[1] == 0 {
		t.Fatalf("blob 1 moved to a new partner in one step and kept its tight state without a draw")
	}
}
