// Package analysis computes the readouts named in iterations/plan-gel-network.md
// from snapshots and tracked gels.
//
// The signatures in this file are the frozen part of the contract, used by the
// window. The remaining protocol outcomes are in further files: depth.go
// (retention by position), partition.go (partition at a split), sisters.go
// (weighted readout and core-poor sisters), family.go (family contrast per run
// and across seeds) and stats.go (intervals and tests).
//
// # Founder blobs
//
// The protocol speaks of founder blobs without naming an origin. Everywhere in
// this package a founder blob is a blob whose origin is A or B, whichever gel
// holds it, so a count of founder blobs is Gel.Founder[0] + Gel.Founder[1].
// The tables written by network-run keep the two origins apart so that a
// reading by the family's own origin can be recomputed.
package analysis

import (
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// Target is the oriented excess a family contrast must reach, as in the chamber.
const Target = 0.20

// The eligibility limits of the family comparison.
const (
	MinSplits       = 2    // splits in the lineage of an eligible gel
	MaxFounderShare = 0.10 // largest share of founder blobs in an eligible gel (Eligible tests it in whole numbers)
)

// IsFounder reports whether an origin is one of the two founder gels.
func IsFounder(origin int8) bool {
	return origin == network.OriginA || origin == network.OriginB
}

// FounderBlobs is the number of founder blobs of either origin in a gel.
func FounderBlobs(g lineage.Gel) int { return g.Founder[0] + g.Founder[1] }

// FounderPacking returns the tight fraction of the blobs of origin A and of
// origin B in a snapshot. Call it on the first snapshot of a run. Every blob
// of the origin counts, bonded or not. An origin with no blobs gives 0.
func FounderPacking(s network.Snapshot) [2]float64 {
	var tight, total [2]int
	for _, b := range s.Blobs {
		if !IsFounder(b.Origin) {
			continue
		}
		total[b.Origin]++
		if b.Tight {
			tight[b.Origin]++
		}
	}
	var out [2]float64
	for i := range out {
		if total[i] > 0 {
			out[i] = float64(tight[i]) / float64(total[i])
		}
	}
	return out
}

// Contrast is the family comparison at one observation.
type Contrast struct {
	EligibleA int `json:"eligible_a"`
	EligibleB int `json:"eligible_b"`
	// Value is the mean tight fraction of eligible A gels minus that of
	// eligible B gels. OK is false when either group is empty.
	Value float64 `json:"value"`
	OK    bool    `json:"ok"`
}

// Eligible reports whether a gel enters the family comparison: family A or B,
// at least two splits in its lineage and at most 10% founder blobs.
//
// The splits are Gel.Generation. Founder blobs of both origins count. A gel
// with mixed ancestry has FamilyMixed and is therefore left out.
func Eligible(g lineage.Gel) bool {
	if g.Family != lineage.FamilyA && g.Family != lineage.FamilyB {
		return false
	}
	n := len(g.Blobs)
	// 10 f <= n is f/n <= MaxFounderShare in whole numbers.
	return g.Generation >= MinSplits && n > 0 && 10*FounderBlobs(g) <= n
}

// FamilyContrast compares the eligible gels of families A and B. Each gel has equal weight.
func FamilyContrast(gels []lineage.Gel) Contrast {
	var c Contrast
	var sum [2]float64
	for _, g := range gels {
		if !Eligible(g) {
			continue
		}
		sum[g.Family] += g.Tight
		if g.Family == lineage.FamilyA {
			c.EligibleA++
		} else {
			c.EligibleB++
		}
	}
	if c.EligibleA > 0 && c.EligibleB > 0 {
		c.Value = sum[0]/float64(c.EligibleA) - sum[1]/float64(c.EligibleB)
		c.OK = true
	}
	return c
}
