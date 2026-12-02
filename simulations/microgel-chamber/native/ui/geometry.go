package ui

import (
	"math"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

// Point is a position in whatever unit the caller works in.
type Point struct{ X, Y float64 }

// OutlineVertices is the number of vertices of a gel outline.
const OutlineVertices = 60

// TrailSteps is how far back the trail of the selected gel reaches.
const TrailSteps = 40

// jsRound is JavaScript's Math.round: halves round towards +infinity.
func jsRound(x float64) int { return int(math.Floor(x + 0.5)) }

// Radius is the drawn radius in pixels of a gel of the given mass in a field
// of w by h pixels. Area scales with polymer mass.
func Radius(mass, w, h float64) float64 {
	return math.Max(4, math.Min(w, h)*0.041*math.Sqrt(mass/5))
}

// Outline returns the wobbly outline of gel id with base radius r, centred on
// the origin. The shape depends only on the ID, so a gel keeps its outline
// from step to step.
func Outline(id int, r float64) []Point {
	out := make([]Point, OutlineVertices)
	for i := range out {
		a := float64(i) / OutlineVertices * 2 * math.Pi
		shape := r * (1 + 0.11*math.Cos(3*a+float64(id)) + 0.07*math.Sin(5*a+float64(id)*0.7))
		out[i] = Point{shape * math.Cos(a), shape * math.Sin(a)}
	}
	return out
}

// DotCount is the number of packing dots drawn inside a gel.
func DotCount(packing float64) int { return 2 + jsRound(10*packing) }

// PackingDots returns the dot centres for a gel, on a golden-angle spiral
// around the origin.
func PackingDots(id int, packing, r float64) []Point {
	n := DotCount(packing)
	if n <= 0 {
		return nil
	}
	out := make([]Point, n)
	for i := range out {
		a := float64(i)*2.39996 + float64(id)
		rad := r * 0.72 * math.Sqrt((float64(i)+0.5)/float64(n))
		out[i] = Point{math.Cos(a) * rad, math.Sin(a) * rad}
	}
	return out
}

// SpeckCount is the number of specks that stand for the soluble pool.
func SpeckCount(free float64) int { return max(0, jsRound(2*free)) }

// Speck returns the position of speck i at a step, in field fractions.
func Speck(i, step int) Point {
	n, s := float64(i), float64(step)
	return Point{
		math.Mod(n*0.618034+0.0014*s*math.Sin(n+1)+2, 1),
		math.Mod(n*0.754878+0.0009*s*math.Cos(n+1)+2, 1),
	}
}

// Stripes is the number of solvent stripes across the field.
const Stripes = 80

// StripeShift is the signed packing preference of stripe i, from -1 to 1.
// Profiles below 3 have a uniform bath and return 0. Profile 4 reverses the
// pattern from step 80.
func StripeShift(i, profile, step int) float64 {
	if profile < 3 {
		return 0
	}
	sign := 1.0
	if profile == 4 && step >= 80 {
		sign = -1
	}
	return sign * math.Sin(2*math.Pi*(float64(i)+0.5)/Stripes)
}

// HitTest returns the gel nearest to pixel (x, y) among those whose centre is
// within radius + 5 pixels, in a field of w by h pixels.
func HitTest(particles []chamber.Particle, x, y, w, h float64) (id int, ok bool) {
	best := math.Inf(1)
	for _, p := range particles {
		d := math.Hypot(x-p.X*w, y-p.Y*h)
		if d <= Radius(p.Mass, w, h)+5 && d < best {
			best, id, ok = d, p.ID, true
		}
	}
	return id, ok
}

// FindParticle returns the particle with the given ID in a frame.
func FindParticle(particles []chamber.Particle, id int) (chamber.Particle, bool) {
	for _, p := range particles {
		if p.ID == id {
			return p, true
		}
	}
	return chamber.Particle{}, false
}

// Trail returns the path of gel id over the last TrailSteps steps up to step,
// in field fractions. The path is cut into separate runs where the gel is
// absent or wraps around the periodic field.
func Trail(frames []chamber.Frame, step, id int) [][]Point {
	var runs [][]Point
	var run []Point
	flush := func() {
		if len(run) > 0 {
			runs = append(runs, run)
		}
		run = nil
	}
	for i := max(0, step-TrailSteps); i <= step && i < len(frames); i++ {
		p, ok := FindParticle(frames[i].Particles, id)
		if !ok {
			flush()
			continue
		}
		if n := len(run); n > 0 && (math.Abs(run[n-1].X-p.X) > 0.5 || math.Abs(run[n-1].Y-p.Y) > 0.5) {
			flush()
		}
		run = append(run, Point{p.X, p.Y})
	}
	flush()
	return runs
}

// Dashes cuts a polyline into dash segments of length on separated by gaps of
// length off. The pattern carries over the corners of the line.
func Dashes(line []Point, on, off float64) [][2]Point {
	if on <= 0 || off < 0 || len(line) < 2 {
		return nil
	}
	var out [][2]Point
	drawing, left := true, on
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		length := math.Hypot(b.X-a.X, b.Y-a.Y)
		if length == 0 {
			continue
		}
		at := func(d float64) Point {
			return Point{a.X + (b.X-a.X)*d/length, a.Y + (b.Y-a.Y)*d/length}
		}
		pos := 0.0
		for pos < length {
			run := math.Min(left, length-pos)
			if drawing {
				out = append(out, [2]Point{at(pos), at(pos + run)})
			}
			pos += run
			left -= run
			if left <= 1e-9 {
				drawing = !drawing
				if drawing {
					left = on
				} else {
					left = off
				}
				if left == 0 {
					drawing, left = true, on
				}
			}
		}
	}
	return out
}

// Glow describes the fill of a gel: a radial fade whose focus sits up and to
// the left of the centre, like the lit side of a droplet.
const (
	glowFocus  = -0.25 // focus offset on both axes, in radii
	glowExtent = 1.25  // radius of the outer circle, in radii
	glowKnee   = 0.68  // position of the middle colour stop
)

// GlowT is the gradient position (0 at the focus, 1 on the outer circle) of a
// point given relative to the gel centre, for base radius r. It follows the
// two-circle radial gradient of the HTML canvas.
func GlowT(p Point, r float64) float64 {
	if r <= 0 {
		return 1
	}
	fx, fy := glowFocus*r, glowFocus*r
	dx, dy := p.X-fx, p.Y-fy
	d := math.Hypot(dx, dy)
	if d == 0 {
		return 0
	}
	// The ray from the focus through p leaves the outer circle at distance s.
	ux, uy := dx/d, dy/d
	b := fx*ux + fy*uy
	c := fx*fx + fy*fy - glowExtent*glowExtent*r*r
	s := -b + math.Sqrt(b*b-c)
	return d / s
}

// GlowAlpha is the opacity of the fill at gradient position t, from the three
// colour stops a8, 45 and 08 (hexadecimal alpha).
func GlowAlpha(t float64) float64 {
	const a0, a1, a2 = 0xa8 / 255.0, 0x45 / 255.0, 0x08 / 255.0
	switch {
	case t <= 0:
		return a0
	case t < glowKnee:
		return a0 + (a1-a0)*t/glowKnee
	case t < 1:
		return a1 + (a2-a1)*(t-glowKnee)/(1-glowKnee)
	}
	return a2
}

// GlowFocus is the gradient focus relative to the gel centre.
func GlowFocus(r float64) Point { return Point{glowFocus * r, glowFocus * r} }

// GlowKneeAlong returns how far along the ray from the focus to an outline
// vertex the middle colour stop lies, as a fraction from 0 to 1 of that ray.
func GlowKneeAlong(tOutline float64) float64 {
	if tOutline <= glowKnee {
		return 1
	}
	return glowKnee / tOutline
}
