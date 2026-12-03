package ui

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
)

// painter draws the field, the camera view and the chart. It keeps the
// buffers that are reused from frame to frame.
type painter struct {
	fonts *fonts

	background     *ebiten.Image
	backgroundSize image.Point

	quads    quads
	vertices []ebiten.Vertex
	indices  []uint16
	path     vector.Path
}

func newPainter() (*painter, error) {
	f, err := newFonts()
	if err != nil {
		return nil, err
	}
	return &painter{fonts: f}, nil
}

// fieldBackground returns the radial light of the field: #204750 at 48% of the
// width and half the height, fading to #091d24 at a distance of 0.8 widths.
func (p *painter) fieldBackground(w, h int) *ebiten.Image {
	if p.background != nil && p.backgroundSize == image.Pt(w, h) {
		return p.background
	}
	if p.background != nil {
		p.background.Deallocate()
	}
	pix := make([]byte, 4*w*h)
	cx, cy, reach := float64(w)*0.48, float64(h)*0.5, float64(w)*0.8
	mix := func(a, b uint8, t float64) byte { return byte(math.Round(float64(a) + (float64(b)-float64(a))*t)) }
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := math.Min(1, math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)/reach)
			i := 4 * (y*w + x)
			pix[i] = mix(colFieldCentre.R, colFieldEdge.R, t)
			pix[i+1] = mix(colFieldCentre.G, colFieldEdge.G, t)
			pix[i+2] = mix(colFieldCentre.B, colFieldEdge.B, t)
			pix[i+3] = 0xff
		}
	}
	p.background = ebiten.NewImage(w, h)
	p.background.WritePixels(pix)
	p.backgroundSize = image.Pt(w, h)
	return p.background
}

// drawField paints the particle histories of one frame into r, a port of
// field() in view.js. profile and step place the solvent stripes. trail holds
// the runs of the selected gel's path in field fractions.
func (p *painter) drawField(screen *ebiten.Image, r image.Rectangle, frame chamber.Frame, profile, step int, selected int, hasSel bool, trail [][]Point) {
	if r.Empty() {
		return
	}
	dst := screen.SubImage(r).(*ebiten.Image)
	x0, y0 := float64(r.Min.X), float64(r.Min.Y)
	w, h := float64(r.Dx()), float64(r.Dy())

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x0, y0)
	dst.DrawImage(p.fieldBackground(r.Dx(), r.Dy()), op)

	// Solvent stripes: lighter where the water favours tight packing. The
	// browser view widens each stripe by a pixel to hide anti-aliasing gaps.
	// Here neighbours share an edge exactly, so the extra pixel would only
	// draw a seam where two stripes overlap.
	p.quads.reset()
	if profile >= 3 {
		for i := 0; i < Stripes; i++ {
			shift := StripeShift(i, profile, step)
			x, next := x0+float64(i)*w/Stripes, x0+float64(i+1)*w/Stripes
			if shift > 0 {
				p.quads.add(x, y0, next-x, h, colStripeLight, shift*0.32)
			} else {
				p.quads.add(x, y0, next-x, h, colStripeDark, -shift*0.62)
			}
		}
	}
	p.quads.draw(dst)

	for i := 1; i < 10; i++ {
		gx := float32(math.Round(x0 + w*float64(i)/10))
		gy := float32(math.Round(y0 + h*float64(i)/10))
		vector.StrokeLine(dst, gx+0.5, float32(y0), gx+0.5, float32(y0+h), 1, colGrid, false)
		vector.StrokeLine(dst, float32(x0), gy+0.5, float32(x0+w), gy+0.5, 1, colGrid, false)
	}

	// Fine specks indicate the soluble pool. Only the outlined gels are tracked particles.
	p.quads.reset()
	for i := 0; i < SpeckCount(frame.Free); i++ {
		s := Speck(i, step)
		p.quads.add(x0+s.X*w, y0+s.Y*h, 1.4, 1.4, colSpeck, 1)
	}
	p.quads.draw(dst)

	for _, run := range trail {
		line := make([]Point, len(run))
		for i, q := range run {
			line[i] = Point{x0 + q.X*w, y0 + q.Y*h}
		}
		for _, d := range Dashes(line, 3, 3) {
			vector.StrokeLine(dst, float32(d[0].X), float32(d[0].Y), float32(d[1].X), float32(d[1].Y), 1.2, colTrail, true)
		}
	}

	// All fills go out in one call, then the outlines and dots on top.
	p.vertices, p.indices = p.vertices[:0], p.indices[:0]
	for _, g := range frame.Particles {
		p.appendGlow(x0+g.X*w, y0+g.Y*h, Radius(g.Mass, w, h), g.ID, FamilyColour(g.Family))
	}
	if len(p.indices) > 0 {
		dst.DrawTriangles(p.vertices, p.indices, whitePixel(), nil)
	}

	label := p.fonts.face(p.fonts.mono, 12)
	for _, g := range frame.Particles {
		cx, cy := x0+g.X*w, y0+g.Y*h
		rad := Radius(g.Mass, w, h)
		ink := FamilyColour(g.Family)

		p.path.Reset()
		for i, v := range Outline(g.ID, rad) {
			if i == 0 {
				p.path.MoveTo(float32(cx+v.X), float32(cy+v.Y))
			} else {
				p.path.LineTo(float32(cx+v.X), float32(cy+v.Y))
			}
		}
		p.path.Close()
		stroke := &vector.StrokeOptions{Width: 1.4, LineJoin: vector.LineJoinRound}
		draw := &vector.DrawPathOptions{AntiAlias: true}
		draw.ColorScale.ScaleWithColor(ink)
		vector.StrokePath(dst, &p.path, stroke, draw)

		for _, d := range PackingDots(g.ID, g.Packing, rad) {
			vector.FillCircle(dst, float32(cx+d.X), float32(cy+d.Y), 1.05, ink, true)
		}
		if hasSel && g.ID == selected {
			vector.StrokeCircle(dst, float32(cx), float32(cy), float32(rad*1.38), 1.4, colSelectRing, true)
			drawTextBaseline(dst, "#"+strconv.Itoa(g.ID), label, cx+rad+5, cy-rad, colSelectLabel)
		}
	}
}

// appendGlow adds the fill of one gel: a fan around the gradient focus, with
// an extra ring where the middle colour stop falls, so that the straight-line
// blend between vertices follows the three stops of the canvas gradient.
func (p *painter) appendGlow(cx, cy, r float64, id int, ink color.NRGBA) {
	const n = OutlineVertices
	if len(p.vertices)+2*n+1 > ebiten.MaxVertexCount {
		return
	}
	base := uint16(len(p.vertices))
	focus := GlowFocus(r)
	p.vertices = append(p.vertices, vertex(cx+focus.X, cy+focus.Y, ink, GlowAlpha(0)))
	for _, v := range Outline(id, r) {
		t := GlowT(v, r)
		k := GlowKneeAlong(t)
		knee := Point{focus.X + (v.X-focus.X)*k, focus.Y + (v.Y-focus.Y)*k}
		p.vertices = append(p.vertices,
			vertex(cx+knee.X, cy+knee.Y, ink, GlowAlpha(t*k)),
			vertex(cx+v.X, cy+v.Y, ink, GlowAlpha(t)))
	}
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		ki, oi := base+1+uint16(2*i), base+2+uint16(2*i)
		kj, oj := base+1+uint16(2*j), base+2+uint16(2*j)
		p.indices = append(p.indices, base, ki, kj, ki, oi, oj, ki, oj, kj)
	}
}

// overlayLabel draws a text on the dark rounded plate of the browser stamp and
// returns the plate.
func (p *painter) overlayLabel(dst *ebiten.Image, s string, x, y float64, back, ink color.Color) image.Rectangle {
	face := p.fonts.face(p.fonts.mono, 12)
	w := textWidth(s, face) + 16
	plate := image.Rect(int(x), int(y), int(x+math.Ceil(w)), int(y)+24)
	vector.FillRect(dst, float32(plate.Min.X), float32(plate.Min.Y), float32(plate.Dx()), float32(plate.Dy()), back, false)
	drawTextMiddle(dst, s, face, float64(plate.Min.X)+8, plate, ink)
	return plate
}

// drawStamp draws the frame summary in the top-left corner of the field.
func (p *painter) drawStamp(screen *ebiten.Image, r image.Rectangle, s string) {
	dst := screen.SubImage(r).(*ebiten.Image)
	p.overlayLabel(dst, s, float64(r.Min.X)+12, float64(r.Min.Y)+12, colStampBack, colStampText)
}

// drawFamilyKey draws the colour key in the bottom-left corner of the field.
func (p *painter) drawFamilyKey(screen *ebiten.Image, r image.Rectangle) {
	dst := screen.SubImage(r).(*ebiten.Image)
	face := p.fonts.face(p.fonts.mono, 12)
	entries := []string{"Family A", "Family B", "New nucleus"}
	width := 16.0 - 14
	for _, e := range entries {
		width += 13 + textWidth(e, face) + 14
	}
	plate := image.Rect(r.Min.X+12, r.Max.Y-12-24, r.Min.X+12+int(math.Ceil(width)), r.Max.Y-12)
	vector.FillRect(dst, float32(plate.Min.X), float32(plate.Min.Y), float32(plate.Dx()), float32(plate.Dy()), colStampBack, false)
	x := float64(plate.Min.X) + 8
	for i, e := range entries {
		vector.FillCircle(dst, float32(x+4), float32(plate.Min.Y)+12, 4, FamilyColours[i], true)
		drawTextMiddle(dst, e, face, x+13, plate, colStampText)
		x += 13 + textWidth(e, face) + 14
	}
}

// drawMarker draws the warning of an exploratory run in the top-right corner
// of the field, below the stamp when the two would collide.
func (p *painter) drawMarker(screen *ebiten.Image, r image.Rectangle, s string, stampWidth float64) {
	dst := screen.SubImage(r).(*ebiten.Image)
	face := p.fonts.face(p.fonts.mono, 12)
	w := math.Ceil(textWidth(s, face)) + 16
	x, y := float64(r.Max.X)-12-w, float64(r.Min.Y)+12
	if x < float64(r.Min.X)+12+stampWidth+8 {
		y += 30
	}
	x = math.Max(x, float64(r.Min.X)+12)
	plate := p.overlayLabel(dst, s, x, y, colMarkerBack, colMarkerText)
	vector.StrokeRect(dst, float32(plate.Min.X)+0.5, float32(plate.Min.Y)+0.5, float32(plate.Dx())-1, float32(plate.Dy())-1, 1, colMarkerBorder, false)
}

// stampWidth is the width of the stamp plate for a text.
func (p *painter) stampWidth(s string) float64 {
	return math.Ceil(textWidth(s, p.fonts.face(p.fonts.mono, 12))) + 16
}
