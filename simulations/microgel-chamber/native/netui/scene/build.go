package scene

import (
	"math"
	"strconv"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/lineage"
)

// Options choose what the picture shows. A zero value in a size field means
// its default.
type Options struct {
	Mode        Mode
	ShowTension bool
	// TensionScale is the tension in pN at which a bond is drawn fully warm.
	// The window passes the rupture force scale of the run. Default 0.5.
	TensionScale float64
	// Radii of a tight and of a loose blob in µm. The snapshot does not carry
	// them, so they come from the run's Params. Defaults 0.20 and 0.30.
	RadiusTight float64
	RadiusLoose float64
	// MinBlobs is the smallest connected component drawn as a gel. Default 8.
	MinBlobs int
	// Selected is the ID of the tracked gel to highlight.
	Selected    int
	HasSelected bool
	// Hairline is the width of the thinnest line in µm. The window passes the
	// size of one screen pixel, so that lines stay crisp at any window size.
	// Default: 1/900 of the field width.
	Hairline float64
	// LabelSize is the font size of the labels in µm. Default 12 hairlines.
	LabelSize float64
	// Note is added to the stamp, for example to mark a synthetic scene.
	Note string
}

func (o Options) withDefaults(width float64) Options {
	if !(o.TensionScale > 0) {
		o.TensionScale = 0.5
	}
	if !(o.RadiusTight > 0) {
		o.RadiusTight = 0.20
	}
	if !(o.RadiusLoose > 0) {
		o.RadiusLoose = 0.30
	}
	if o.MinBlobs <= 0 {
		o.MinBlobs = DefaultMinBlobs
	}
	if !(o.Hairline > 0) {
		o.Hairline = width / 900
	}
	if !(o.LabelSize > 0) {
		o.LabelSize = 12 * o.Hairline
	}
	return o
}

// DefaultMinBlobs is the protocol's smallest gel.
const DefaultMinBlobs = 8

// How a gel body is drawn. Lengths are multiples of the loose blob radius,
// so the outline keeps its character when the assumed radius changes.
const (
	bodyReach = 3.4  // reach of one blob's contribution to the density field
	bodyCell  = 1.0  // spacing of the field's nodes
	bodyLevel = 0.5  // density at the outline: about 1.5 radii from a lone blob
	coreLevel = 1.9  // density at the edge of the denser interior
	haloLevel = 0.22 // density at the highlight of the selected gel
	minHole   = 9.0  // smallest hole kept, in squared radii
	maxNodes  = 420  // most field nodes along x
)

// Stats are counts taken while building a scene.
type Stats struct {
	Blobs int
	Bound int // blobs that hold at least one bond
	Bonds int
	Gels  int // bodies
}

// BoundFraction is the share of blobs that hold a bond, and false with no blobs.
func (s Stats) BoundFraction() (float64, bool) {
	if s.Blobs == 0 {
		return 0, false
	}
	return float64(s.Bound) / float64(s.Blobs), true
}

// groups of bodies that share a density field and a colour: the four lineage
// families and the bodies not yet observed.
const groupCount = 5

func group(family int) int {
	if family >= lineage.FamilyA && family <= lineage.FamilyMixed {
		return family
	}
	return groupCount - 1
}

var groupFamily = [groupCount]int{lineage.FamilyA, lineage.FamilyB, lineage.FamilyNew, lineage.FamilyMixed, FamilyUntracked}

const maxBuckets = AgeBuckets

// Builder makes scenes. It keeps every buffer between calls, so building a
// scene for each frame settles to no allocation. The scene returned by Build,
// Bodies and Stats are valid until the next call of Build.
type Builder struct {
	scene    Scene
	bodies   bodies
	grids    [groupCount]Grid
	halo     Grid
	contours Contours
	segs     []Seg
	flow     []Line
	walls    []Line
	specks   [3][]Circle
	discs    [maxBuckets][]Circle
	bonds    [TensionLevels][]Line
	misc     []Line
	dots     []Circle
	stats    Stats
	width    float64
}

// Stats returns the counts of the last scene.
func (b *Builder) Stats() Stats { return b.stats }

// Bodies returns the gels of the last scene.
func (b *Builder) Bodies() []Body { return b.bodies.list }

// BodyOf returns the index into Bodies of the gel that holds a blob, or -1.
func (b *Builder) BodyOf(blob int) int {
	if blob < 0 || blob >= len(b.bodies.label) {
		return -1
	}
	return int(b.bodies.label[blob])
}

// Hit returns the index into Bodies of the gel nearest to a point of the
// field, measured to its closest blob centre and the short way round the
// periodic boundary. ok is false when no gel has a blob within reach.
func (b *Builder) Hit(s *network.Snapshot, x, y, reach float64) (body int, ok bool) {
	best := reach * reach
	body = -1
	for i := range s.Blobs {
		l := b.BodyOf(i)
		if l < 0 {
			continue
		}
		dx, dy := WrapDelta(s.Blobs[i].X-x, b.width), s.Blobs[i].Y-y
		if d := dx*dx + dy*dy; d <= best {
			best, body = d, l
		}
	}
	return body, body >= 0
}

// Build makes the picture of a snapshot. gels are the tracked gels of the
// latest observation. They give the bodies their identity and family, and
// may be older than the snapshot or empty.
func (b *Builder) Build(s *network.Snapshot, gels []lineage.Gel, o Options) *Scene {
	w, h := s.Width, s.Height
	if !(w > 0) || !(h > 0) {
		w, h = 80, 50
	}
	o = o.withDefaults(w)
	b.width = w
	sc := &b.scene
	sc.Width, sc.Height = w, h
	sc.Background = Gradient{Centre: Point{0.48 * w, 0.5 * h}, Radius: 0.8 * w, Inner: FieldCentre, Outer: FieldEdge}
	sc.Items = sc.Items[:0]
	b.segs = b.segs[:0]
	b.misc = b.misc[:0]
	b.dots = b.dots[:0]

	b.bodies.build(s, gels, o.MinBlobs, w)
	b.stats = Stats{Blobs: len(s.Blobs), Bonds: len(s.Bonds), Gels: len(b.bodies.list)}
	for _, d := range b.bodies.degree {
		if d > 0 {
			b.stats.Bound++
		}
	}

	b.addFlow(s.Conditions.ShearRate, w, h, o)
	b.addWalls(w, h, o)
	b.addBath(s, w, o)
	b.addBodies(s, w, h, o)
	b.addBlobs(s, w, o)
	b.addBonds(s, w, o)
	b.addSelection(s, w, h, o)
	b.addOverlay(s, w, h, o)
	return sc
}

// FlowSpan is the time in seconds whose travel a flow mark shows: its length
// is the local velocity times this span, up to FlowLimit micrometres.
const (
	FlowSpan  = 0.03
	FlowLimit = 14.0
)

// FlowLength is the signed length of the flow mark at height y.
func FlowLength(shearRate, y, height float64) float64 {
	l := shearRate * (y - height/2) * FlowSpan
	return math.Max(-FlowLimit, math.Min(FlowLimit, l))
}

// addFlow draws the shear profile u = rate·(y − H/2) as rows of faint
// streaks. Each streak is as long as the water at its height travels in
// FlowSpan and carries a small head at its downstream end.
func (b *Builder) addFlow(rate, w, h float64, o Options) {
	const rows, columns = 9, 5
	b.flow = b.flow[:0]
	for k := range rows {
		y := h * (float64(k) + 0.5) / rows
		l := FlowLength(rate, y, h)
		if math.Abs(l) < 0.35 {
			continue
		}
		head := math.Min(0.9, math.Abs(l)*0.3)
		dir := math.Copysign(1, l)
		for c := range columns {
			x := w * (float64(c) + 0.25 + 0.5*float64(k%2)) / columns
			for _, shift := range [3]float64{0, -w, w} {
				x0, x1 := x-l/2+shift, x+l/2+shift
				if math.Max(x0, x1) < 0 || math.Min(x0, x1) > w {
					continue
				}
				b.flow = append(b.flow,
					Line{x0, y, x1, y},
					Line{x1, y, x1 - dir*head, y - head*0.5},
					Line{x1, y, x1 - dir*head, y + head*0.5})
			}
		}
	}
	if len(b.flow) > 0 {
		b.scene.Items = append(b.scene.Items, Item{Kind: KindLines, Layer: LayerFlow,
			Stroke: Paint{colFlow, 0.3}, Width: o.Hairline, Lines: b.flow})
	}
}

// addWalls draws the two reflecting walls just inside the field.
func (b *Builder) addWalls(w, h float64, o Options) {
	width := 2.5 * o.Hairline
	b.walls = append(b.walls[:0], Line{0, width / 2, w, width / 2}, Line{0, h - width/2, w, h - width/2})
	b.scene.Items = append(b.scene.Items, Item{Kind: KindLines, Layer: LayerWall,
		Stroke: Paint{colWall, 0.6}, Width: width, Lines: b.walls})
}

// appendWrapped adds a disc and, where it reaches over a periodic edge, its
// image on the other side.
func appendWrapped(dst []Circle, x, y, r, w float64) []Circle {
	dst = append(dst, Circle{x, y, r})
	if x < r {
		dst = append(dst, Circle{x + w, y, r})
	}
	if x > w-r {
		dst = append(dst, Circle{x - w, y, r})
	}
	return dst
}

// addBath draws the unbound blobs as faint small marks: a suspension, not
// matter to follow. In the origin mode a released founder blob keeps a tint.
func (b *Builder) addBath(s *network.Snapshot, w float64, o Options) {
	for i := range b.specks {
		b.specks[i] = b.specks[i][:0]
	}
	r := 0.5 * o.RadiusLoose
	for i := range s.Blobs {
		if b.bodies.degree[i] > 0 {
			continue
		}
		blob := &s.Blobs[i]
		k := 0
		if o.Mode == ModeOrigin && (blob.Origin == network.OriginA || blob.Origin == network.OriginB) {
			k = 1 + int(blob.Origin)
		}
		b.specks[k] = appendWrapped(b.specks[k], blob.X, blob.Y, r, w)
	}
	paints := [3]Paint{{colSpeck, 0.26}, {colFamilyA, 0.6}, {colFamilyB, 0.6}}
	for k, list := range b.specks {
		if len(list) > 0 {
			b.scene.Items = append(b.scene.Items, Item{Kind: KindCircles, Layer: LayerBath, Fill: paints[k], Circles: list})
		}
	}
}

// fieldUnits returns the cell size and the reach of the density field in µm.
func fieldUnits(o Options, w float64) (cell, reach float64) {
	cell = math.Max(bodyCell*o.RadiusLoose, w/maxNodes)
	return cell, math.Max(bodyReach*o.RadiusLoose, 2.5*cell)
}

// splat adds a blob to a field together with its periodic images.
func splat(g *Grid, x, y, reach, w float64) {
	g.Splat(x, y, reach)
	if x < reach+g.Cell {
		g.Splat(x+w, y, reach)
	}
	if x > w-reach-g.Cell {
		g.Splat(x-w, y, reach)
	}
}

// outline traces a field at a level and returns the smooth closed curves.
func (b *Builder) outline(g *Grid, level float64, o Options) []Seg {
	b.contours.Reset()
	b.contours.Trace(g, float32(level), 0, minHole*o.RadiusLoose*o.RadiusLoose)
	start := len(b.segs)
	for _, loop := range b.contours.Loops {
		b.segs = AppendSmooth(b.segs, b.contours.Points[loop.Start:loop.End])
	}
	return b.segs[start:len(b.segs):len(b.segs)]
}

// addBodies draws each gel as a soft closed shape: the level line of a
// density field summed from its blobs. Gels of one family share a field, so
// two that touch flow into one outline. A second, higher level marks the
// denser interior with a little more colour.
func (b *Builder) addBodies(s *network.Snapshot, w, h float64, o Options) {
	cell, reach := fieldUnits(o, w)
	for g := range b.grids {
		b.grids[g].Reset(w, h, cell, reach+cell)
	}
	for i := range s.Blobs {
		if l := b.bodies.label[i]; l >= 0 {
			splat(&b.grids[group(b.bodies.list[l].Family)], s.Blobs[i].X, s.Blobs[i].Y, reach, w)
		}
	}
	for g := range b.grids {
		if b.grids[g].Empty() {
			continue
		}
		ink := FamilyColour(groupFamily[g])
		if path := b.outline(&b.grids[g], bodyLevel, o); len(path) > 0 {
			b.scene.Items = append(b.scene.Items, Item{Kind: KindPath, Layer: LayerBody,
				Fill: Paint{ink, 0.13}, Stroke: Paint{ink, 0.8}, Width: 1.3 * o.Hairline, Path: path})
		}
		if path := b.outline(&b.grids[g], coreLevel, o); len(path) > 0 {
			b.scene.Items = append(b.scene.Items, Item{Kind: KindPath, Layer: LayerBody,
				Fill: Paint{ink, 0.09}, Path: path})
		}
	}
}

// addBonds draws the mesh over the blobs: a bond at rest is as long as the
// two radii it joins, so under the discs it could not be seen. A bond across
// the periodic boundary is drawn from both of its ends, each copy running off
// its side of the field.
func (b *Builder) addBonds(s *network.Snapshot, w float64, o Options) {
	for i := range b.bonds {
		b.bonds[i] = b.bonds[i][:0]
	}
	n := int32(len(s.Blobs))
	for _, bond := range s.Bonds {
		if bond.A < 0 || bond.B < 0 || bond.A >= n || bond.B >= n {
			continue
		}
		level := 0
		if o.ShowTension {
			level = TensionLevel(bond.Tension, o.TensionScale)
		}
		p, q := &s.Blobs[bond.A], &s.Blobs[bond.B]
		dx := q.X - p.X
		if short := WrapDelta(dx, w); short != dx {
			b.bonds[level] = append(b.bonds[level],
				Line{p.X, p.Y, p.X + short, q.Y}, Line{q.X - short, p.Y, q.X, q.Y})
			continue
		}
		b.bonds[level] = append(b.bonds[level], Line{p.X, p.Y, q.X, q.Y})
	}
	for level, list := range b.bonds {
		if len(list) == 0 {
			continue
		}
		paint, width := TensionPaint(level)
		b.scene.Items = append(b.scene.Items, Item{Kind: KindLines, Layer: LayerBond,
			Stroke: paint, Width: width * o.Hairline, Lines: list})
	}
}

// blobBucket sorts a bonded blob into a batch of one colour.
func (b *Builder) blobBucket(s *network.Snapshot, i int, o Options) int {
	blob := &s.Blobs[i]
	switch o.Mode {
	case ModeState:
		if blob.Tight {
			return 1
		}
		return 0
	case ModeAge:
		f, _ := AgeFraction(blob.Joined, s.Time)
		return int(f*(AgeBuckets-1) + 0.5)
	case ModeFamily:
		if l := b.bodies.label[i]; l >= 0 {
			return groupOrder[group(b.bodies.list[l].Family)]
		}
		return 0
	}
	switch blob.Origin {
	case network.OriginA:
		return 1
	case network.OriginB:
		return 2
	}
	return 0
}

// groupOrder is the drawing order of the family batches: bodies not yet
// observed first, family A last.
var groupOrder = [groupCount]int{lineage.FamilyA: 4, lineage.FamilyB: 3, lineage.FamilyNew: 2, lineage.FamilyMixed: 1, groupCount - 1: 0}

// bucketPaint returns the fill of a batch. Batches are drawn in rising
// order, so the batch that matters most in a mode comes last, on top.
func bucketPaint(mode Mode, bucket int) Paint {
	switch mode {
	case ModeState:
		return Paint{StateColour(bucket == 1), 0.8}
	case ModeAge:
		return Paint{AgeColour(float64(bucket) / (AgeBuckets - 1)), 0.85}
	case ModeFamily:
		for g, order := range groupOrder {
			if order == bucket {
				if groupFamily[g] == FamilyUntracked {
					return Paint{colUntracked, 0.7}
				}
				return Paint{FamilyColour(groupFamily[g]), 0.8}
			}
		}
	}
	switch bucket {
	case 1:
		return Paint{colFamilyA, 1}
	case 2:
		return Paint{colFamilyB, 1}
	}
	return Paint{colBath, 0.55}
}

// addBlobs draws every bonded blob as a disc of its true radius.
func (b *Builder) addBlobs(s *network.Snapshot, w float64, o Options) {
	for i := range b.discs {
		b.discs[i] = b.discs[i][:0]
	}
	for i := range s.Blobs {
		if b.bodies.degree[i] == 0 {
			continue
		}
		r := o.RadiusLoose
		if s.Blobs[i].Tight {
			r = o.RadiusTight
		}
		k := b.blobBucket(s, i, o)
		b.discs[k] = appendWrapped(b.discs[k], s.Blobs[i].X, s.Blobs[i].Y, r, w)
	}
	for k, list := range b.discs {
		if len(list) > 0 {
			b.scene.Items = append(b.scene.Items, Item{Kind: KindCircles, Layer: LayerBlob,
				Fill: bucketPaint(o.Mode, k), Circles: list})
		}
	}
}

// addSelection outlines the selected gel a little outside its body and
// writes its ID beside it.
func (b *Builder) addSelection(s *network.Snapshot, w, h float64, o Options) {
	if !o.HasSelected {
		return
	}
	cell, reach := fieldUnits(o, w)
	b.halo.Reset(w, h, cell, reach+cell)
	found := -1
	for i := range s.Blobs {
		l := b.bodies.label[i]
		if l < 0 || !b.bodies.list[l].Tracked || b.bodies.list[l].Gel != o.Selected {
			continue
		}
		// After a split that the tracker has not observed yet, two bodies
		// carry the ID. The label goes to the larger one.
		if found < 0 || b.bodies.list[l].Size > b.bodies.list[found].Size {
			found = int(l)
		}
		splat(&b.halo, s.Blobs[i].X, s.Blobs[i].Y, reach, w)
	}
	if found < 0 {
		return
	}
	if path := b.outline(&b.halo, haloLevel, o); len(path) > 0 {
		b.scene.Items = append(b.scene.Items, Item{Kind: KindPath, Layer: LayerSelection,
			Stroke: Paint{colSelect, 0.95}, Width: 1.6 * o.Hairline, Path: path})
	}
	body := b.bodies.list[found]
	text := "#" + strconv.Itoa(body.Gel)
	size := 1.3 * o.LabelSize
	tw := TextWidth(text, size)
	// The label sits at the upper right of the body, or at its upper left
	// when that would leave the field.
	x := body.MaxX + reach*0.8
	if x >= w {
		x -= w
	}
	if x+tw > w-size*0.5 {
		x = body.MinX - reach*0.8 - tw
		if x < 0 && body.MinX >= 0 {
			x = size * 0.5
		} else if x < 0 {
			x += w
		}
	}
	x = math.Min(math.Max(x, size*0.5), w-tw-size*0.5)
	y := math.Min(math.Max(body.MinY-reach*0.2, size*1.5), h-size)
	b.scene.Items = append(b.scene.Items, Item{Kind: KindText, Layer: LayerSelection,
		Fill: Paint{colSelect, 1}, Text: text, At: Point{x, y}, Size: size})
}

// appendRect adds a rectangle to a path.
func appendRect(path []Seg, x, y, w, h float64) []Seg {
	return append(path,
		Seg{Kind: MoveTo, P: Point{x, y}}, Seg{Kind: LineTo, P: Point{x + w, y}},
		Seg{Kind: LineTo, P: Point{x + w, y + h}}, Seg{Kind: LineTo, P: Point{x, y + h}}, Seg{Kind: Close})
}

// plate draws the dark backing of a label and returns the baseline for one
// line of text centred on it.
func (b *Builder) plate(x, y, w, h, size float64) (baseline float64) {
	start := len(b.segs)
	b.segs = appendRect(b.segs, x, y, w, h)
	b.scene.Items = append(b.scene.Items, Item{Kind: KindPath, Layer: LayerOverlay,
		Fill: Paint{colPlate, 0.85}, Path: b.segs[start:len(b.segs):len(b.segs)]})
	return y + h/2 + 0.36*size
}

func (b *Builder) label(text string, x, baseline, size float64, anchor Anchor) {
	b.scene.Items = append(b.scene.Items, Item{Kind: KindText, Layer: LayerOverlay,
		Fill: Paint{colInk, 1}, Text: text, At: Point{x, baseline}, Size: size, Anchor: anchor})
}

// Stamp is the summary in the corner of the field.
func Stamp(time float64, st Stats, note string) string {
	text := "t = " + strconv.FormatFloat(time, 'f', 1, 64) + " s · " + strconv.Itoa(st.Gels) + " gel"
	if st.Gels != 1 {
		text += "s"
	}
	if f, ok := st.BoundFraction(); ok {
		text += " · " + strconv.FormatFloat(100*f, 'f', 1, 64) + "% bound"
	}
	if note != "" {
		text += " · " + note
	}
	return text
}

// KeyEntry is one entry of the colour key of a mode.
type KeyEntry struct {
	Label string
	Paint Paint
}

// Key returns the entries of the colour key of a mode. The age mode has a
// ramp instead and returns nothing.
func Key(mode Mode) []KeyEntry {
	switch mode {
	case ModeOrigin:
		return []KeyEntry{{"Founder A", bucketPaint(mode, 1)}, {"Founder B", bucketPaint(mode, 2)}, {"Bath polymer", bucketPaint(mode, 0)}}
	case ModeState:
		return []KeyEntry{{"Tight", bucketPaint(mode, 1)}, {"Loose", bucketPaint(mode, 0)}}
	case ModeFamily:
		return []KeyEntry{{"Family A", bucketPaint(mode, 4)}, {"Family B", bucketPaint(mode, 3)},
			{"New nucleus", bucketPaint(mode, 2)}, {"Mixed", bucketPaint(mode, 1)}}
	}
	return nil
}

// ScaleBar returns a round length in µm for the scale bar of a field.
func ScaleBar(width float64) float64 {
	best := 1.0
	for _, v := range []float64{1, 2, 5, 10, 20, 50, 100, 200, 500} {
		if v <= width/6 {
			best = v
		}
	}
	return best
}

// addOverlay draws the stamp, the colour key and the scale bar.
func (b *Builder) addOverlay(s *network.Snapshot, w, h float64, o Options) {
	size := o.LabelSize
	margin, pad, tall := size, 0.65*size, 2*size

	stamp := Stamp(s.Time, b.stats, o.Note)
	base := b.plate(margin, margin, TextWidth(stamp, size)+2*pad, tall, size)
	b.label(stamp, margin+pad, base, size, AnchorStart)

	// Colour key, bottom left.
	y := h - margin - tall
	if entries := Key(o.Mode); len(entries) > 0 {
		gap, dot := 1.2*size, 0.36*size
		total := 2*pad - gap
		for _, e := range entries {
			total += 2*dot + 0.45*size + TextWidth(e.Label, size) + gap
		}
		base = b.plate(margin, y, total, tall, size)
		x := margin + pad
		for _, e := range entries {
			first := len(b.dots)
			b.dots = append(b.dots, Circle{x + dot, y + tall/2, dot})
			b.scene.Items = append(b.scene.Items, Item{Kind: KindCircles, Layer: LayerOverlay,
				Fill: Paint{e.Paint.Color, 1}, Circles: b.dots[first:len(b.dots):len(b.dots)]})
			x += 2*dot + 0.45*size
			b.label(e.Label, x, base, size, AnchorStart)
			x += TextWidth(e.Label, size) + gap
		}
	} else {
		const steps = 12
		left, right := "In a gel since the start", "joined now"
		bar := 6 * size
		total := 2*pad + TextWidth(left, size) + TextWidth(right, size) + bar + 1.2*size
		base = b.plate(margin, y, total, tall, size)
		x := margin + pad
		b.label(left, x, base, size, AnchorStart)
		x += TextWidth(left, size) + 0.6*size
		for k := range steps {
			start := len(b.segs)
			// Neighbouring steps overlap by a sliver, which hides the seam.
			b.segs = appendRect(b.segs, x+bar*float64(k)/steps, y+0.62*size, bar/steps*1.04, 0.76*size)
			b.scene.Items = append(b.scene.Items, Item{Kind: KindPath, Layer: LayerOverlay,
				Fill: Paint{AgeColour(1 - float64(k)/(steps-1)), 1}, Path: b.segs[start:len(b.segs):len(b.segs)]})
		}
		b.label(right, x+bar+0.6*size, base, size, AnchorStart)
	}

	// Scale bar, bottom right.
	length := ScaleBar(w)
	text := strconv.FormatFloat(length, 'f', -1, 64) + " µm"
	tw := TextWidth(text, size)
	plateW := length + tw + 2*pad + 0.7*size
	x := w - margin - plateW
	base = b.plate(x, y, plateW, tall, size)
	mid, tick := y+tall/2, 0.3*size
	first := len(b.misc)
	b.misc = append(b.misc, Line{x + pad, mid, x + pad + length, mid},
		Line{x + pad, mid - tick, x + pad, mid + tick}, Line{x + pad + length, mid - tick, x + pad + length, mid + tick})
	b.scene.Items = append(b.scene.Items, Item{Kind: KindLines, Layer: LayerOverlay,
		Stroke: Paint{colInk, 1}, Width: 1.5 * o.Hairline, Lines: b.misc[first:len(b.misc):len(b.misc)]})
	b.label(text, x+plateW-pad, base, size, AnchorEnd)
}
