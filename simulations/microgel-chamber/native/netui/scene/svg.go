package scene

import (
	"bufio"
	"encoding/xml"
	"io"
	"strconv"
)

// SVGFont is the font stack of the labels in an SVG file. The window uses Go
// Mono. Every face named here is monospaced, and each label also carries its
// width, so the plates behind the labels fit whichever face a viewer has.
const SVGFont = "'Go Mono', 'DejaVu Sans Mono', Consolas, Menlo, monospace"

// WriteSVG writes a scene as a standalone SVG document, pixelWidth pixels
// wide at its natural size. Coordinates stay in micrometres through the
// viewBox, so the file holds the same numbers as the scene. Each item becomes
// one element that carries its layer in data-layer: a path, a group of
// circles, a path of separate strokes, or a text.
func WriteSVG(dst io.Writer, s *Scene, pixelWidth int) error {
	w := &svgWriter{w: bufio.NewWriter(dst)}
	if pixelWidth <= 0 {
		pixelWidth = 1600
	}
	pixelHeight := int(float64(pixelWidth)*s.Height/s.Width + 0.5)

	w.str(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	w.str(`<svg xmlns="http://www.w3.org/2000/svg" width="`).int(pixelWidth).str(`" height="`).int(pixelHeight)
	w.str(`" viewBox="0 0 `).num(s.Width).str(" ").num(s.Height).str(`">` + "\n")
	w.str("<title>Gel network · Project LIFE</title>\n")
	w.str("<desc>One state of the gel network model. Units are micrometres. Blobs are coarse-grained parcels of polymer, not molecules.</desc>\n")
	g := s.Background
	w.str(`<defs>` + "\n")
	w.str(`<radialGradient id="field" gradientUnits="userSpaceOnUse" cx="`).num(g.Centre.X).str(`" cy="`).num(g.Centre.Y).str(`" r="`).num(g.Radius).str(`">`)
	w.str(`<stop offset="0" stop-color="`).rgb(g.Inner).str(`"/><stop offset="1" stop-color="`).rgb(g.Outer).str(`"/></radialGradient>` + "\n")
	w.str(`<clipPath id="frame"><rect width="`).num(s.Width).str(`" height="`).num(s.Height).str(`"/></clipPath>` + "\n")
	w.str(`</defs>` + "\n")
	w.str(`<rect width="`).num(s.Width).str(`" height="`).num(s.Height).str(`" fill="url(#field)"/>` + "\n")
	w.str(`<g clip-path="url(#frame)" stroke-linecap="butt" stroke-linejoin="round">` + "\n")
	for i := range s.Items {
		w.item(&s.Items[i])
	}
	w.str("</g>\n</svg>\n")
	if w.err != nil {
		return w.err
	}
	return w.w.Flush()
}

type svgWriter struct {
	w   *bufio.Writer
	buf []byte
	err error
}

func (w *svgWriter) str(s string) *svgWriter {
	if w.err == nil {
		_, w.err = w.w.WriteString(s)
	}
	return w
}

func (w *svgWriter) int(v int) *svgWriter { return w.str(strconv.Itoa(v)) }

// num writes a coordinate with at most four decimals: a tenth of a nanometre.
func (w *svgWriter) num(v float64) *svgWriter {
	w.buf = strconv.AppendFloat(w.buf[:0], v, 'f', 4, 64)
	n := len(w.buf)
	for n > 0 && w.buf[n-1] == '0' {
		n--
	}
	if n > 0 && w.buf[n-1] == '.' {
		n--
	}
	if string(w.buf[:n]) == "-0" {
		return w.str("0")
	}
	if w.err == nil {
		_, w.err = w.w.Write(w.buf[:n])
	}
	return w
}

func (w *svgWriter) rgb(c RGB) *svgWriter {
	const digits = "0123456789abcdef"
	w.buf = append(w.buf[:0], '#', digits[c.R>>4], digits[c.R&15], digits[c.G>>4], digits[c.G&15], digits[c.B>>4], digits[c.B&15])
	if w.err == nil {
		_, w.err = w.w.Write(w.buf)
	}
	return w
}

func (w *svgWriter) fill(p Paint) *svgWriter {
	if !p.On() {
		return w.str(` fill="none"`)
	}
	w.str(` fill="`).rgb(p.Color).str(`"`)
	if p.Opacity < 1 {
		w.str(` fill-opacity="`).num(p.Opacity).str(`"`)
	}
	return w
}

func (w *svgWriter) stroke(p Paint, width float64) *svgWriter {
	if !p.On() || !(width > 0) {
		return w
	}
	w.str(` stroke="`).rgb(p.Color).str(`" stroke-width="`).num(width).str(`"`)
	if p.Opacity < 1 {
		w.str(` stroke-opacity="`).num(p.Opacity).str(`"`)
	}
	return w
}

func (w *svgWriter) point(p Point) *svgWriter { return w.num(p.X).str(" ").num(p.Y) }

func (w *svgWriter) item(it *Item) {
	layer := ` data-layer="` + it.Layer.String() + `"`
	switch it.Kind {
	case KindPath:
		w.str(`<path`+layer).fill(it.Fill).stroke(it.Stroke, it.Width).str(` d="`)
		for i, seg := range it.Path {
			if i > 0 {
				w.str(" ")
			}
			switch seg.Kind {
			case MoveTo:
				w.str("M").point(seg.P)
			case LineTo:
				w.str("L").point(seg.P)
			case QuadTo:
				w.str("Q").point(seg.C1).str(" ").point(seg.P)
			case CubicTo:
				w.str("C").point(seg.C1).str(" ").point(seg.C2).str(" ").point(seg.P)
			case Close:
				w.str("Z")
			}
		}
		w.str(`"/>` + "\n")
	case KindCircles:
		w.str(`<g` + layer).fill(it.Fill).str(">\n")
		for _, c := range it.Circles {
			w.str(`<circle cx="`).num(c.X).str(`" cy="`).num(c.Y).str(`" r="`).num(c.R).str(`"/>` + "\n")
		}
		w.str("</g>\n")
	case KindLines:
		w.str(`<path`+layer+` fill="none"`).stroke(it.Stroke, it.Width).str(` d="`)
		for i, l := range it.Lines {
			if i > 0 {
				w.str(" ")
			}
			w.str("M").num(l.X0).str(" ").num(l.Y0).str("L").num(l.X1).str(" ").num(l.Y1)
		}
		w.str(`"/>` + "\n")
	case KindText:
		anchor := [...]string{"start", "middle", "end"}[min(int(it.Anchor), 2)]
		w.str(`<text` + layer + ` x="`).num(it.At.X).str(`" y="`).num(it.At.Y)
		w.str(`" font-family="` + SVGFont + `" font-size="`).num(it.Size)
		w.str(`" text-anchor="` + anchor + `" textLength="`).num(TextWidth(it.Text, it.Size)).str(`"`)
		w.fill(it.Fill).str(">")
		if w.err == nil {
			w.err = xml.EscapeText(w.w, []byte(it.Text))
		}
		w.str("</text>\n")
	}
}
