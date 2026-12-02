package ui

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// hex builds an opaque colour from 0xRRGGBB.
func hex(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

// alpha returns the colour with the given opacity from 0 to 1.
func alpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(math.Round(255 * math.Min(1, math.Max(0, a))))
	return c
}

// FamilyColours are the gel colours of the browser view: family A, family B
// and every later nucleus.
var FamilyColours = [3]color.NRGBA{hex(0x78e2ca), hex(0xffba81), hex(0xcbcaf6)}

// FamilyColour returns the colour of a family.
func FamilyColour(family int) color.NRGBA {
	return FamilyColours[min(max(family, 0), len(FamilyColours)-1)]
}

// Colours of the particle field and the camera view, as in view.js and style.css.
var (
	colFieldCentre  = hex(0x204750)
	colFieldEdge    = hex(0x091d24)
	colGrid         = color.NRGBA{0x86, 0xb9, 0xae, 0x20}
	colSpeck        = color.NRGBA{0xa6, 0xe2, 0xd6, 0x70}
	colStripeLight  = color.NRGBA{91, 192, 168, 0xff}
	colStripeDark   = color.NRGBA{0, 12, 22, 0xff}
	colTrail        = color.NRGBA{0xea, 0xf7, 0xed, 0x9c}
	colSelectRing   = hex(0xf8fff8)
	colSelectLabel  = hex(0xf4fff4)
	colStampBack    = color.NRGBA{9, 34, 41, 217}
	colStampText    = hex(0xdef5ec)
	colCameraBack   = hex(0x091d24)
	colCameraFrame  = hex(0x678686)
	colCameraSpot   = hex(0xb6d2cb)
	colCameraText   = hex(0xd2e3dc)
	colMarkerBack   = color.NRGBA{58, 38, 8, 235}
	colMarkerText   = hex(0xffc875)
	colMarkerBorder = hex(0xb9822e)
)

// Colours of the window around the field. The browser view is light. The
// native window is dark, so the two chart lines keep the hue of the browser
// lines (#007564 and #835b36) at a lightness that reads on the dark panel.
var (
	ColWindow        = hex(0x0d1f24)
	ColPanel         = hex(0x12292f)
	colPanelBorder   = hex(0x29474e)
	colText          = hex(0xe3efe9)
	colTextSoft      = hex(0x9db5b1)
	ColChartContrast = hex(0x2fbfa6)
	ColChartPassive  = hex(0xd39a63)
	colChartGrid     = hex(0x2c4a50)
	colChartCursor   = hex(0xb4c9c6)
)

// Luminance is the relative luminance of an opaque sRGB colour (WCAG 2).
func Luminance(c color.NRGBA) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// Contrast is the WCAG contrast ratio of two opaque colours, from 1 to 21.
func Contrast(a, b color.NRGBA) float64 {
	la, lb := Luminance(a), Luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// fonts holds the embedded Go fonts. They cover the signs the labels need:
// µ, −, →, ·, ×, — and °.
type fonts struct {
	regular *text.GoTextFaceSource
	medium  *text.GoTextFaceSource
	mono    *text.GoTextFaceSource
	faces   map[faceKey]*text.GoTextFace
}

type faceKey struct {
	source *text.GoTextFaceSource
	size   float64
}

func newFonts() (*fonts, error) {
	f := &fonts{faces: map[faceKey]*text.GoTextFace{}}
	for _, load := range []struct {
		dst **text.GoTextFaceSource
		ttf []byte
	}{{&f.regular, goregular.TTF}, {&f.medium, gomedium.TTF}, {&f.mono, gomono.TTF}} {
		src, err := text.NewGoTextFaceSource(bytes.NewReader(load.ttf))
		if err != nil {
			return nil, err
		}
		*load.dst = src
	}
	return f, nil
}

func (f *fonts) face(source *text.GoTextFaceSource, size float64) *text.GoTextFace {
	key := faceKey{source, size}
	if face, ok := f.faces[key]; ok {
		return face
	}
	face := &text.GoTextFace{Source: source, Size: size}
	f.faces[key] = face
	return face
}

// textWidth is the advance of a single line in pixels.
func textWidth(s string, face text.Face) float64 { return text.Advance(s, face) }

// drawText draws one line with its top-left corner at (x, y).
func drawText(dst *ebiten.Image, s string, face text.Face, x, y float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(math.Round(x), math.Round(y))
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, face, op)
}

// drawTextBaseline draws one line with its baseline at y, like fillText on a canvas.
func drawTextBaseline(dst *ebiten.Image, s string, face text.Face, x, baseline float64, clr color.Color) {
	drawText(dst, s, face, x, baseline-face.Metrics().HAscent, clr)
}

// drawTextMiddle draws one line centred vertically in a row.
func drawTextMiddle(dst *ebiten.Image, s string, face text.Face, x float64, row image.Rectangle, clr color.Color) {
	m := face.Metrics()
	y := float64(row.Min.Y) + (float64(row.Dy())-(m.HAscent+m.HDescent))/2
	drawText(dst, s, face, x, y, clr)
}

// whitePixel returns the source image for triangles filled with vertex
// colours. It is created on first use, so that the pure parts of the package
// can be tested without a graphics device.
func whitePixel() *ebiten.Image {
	whiteOnce.Do(func() {
		img := ebiten.NewImage(3, 3)
		img.Fill(color.White)
		white = img.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
	})
	return white
}

var (
	whiteOnce sync.Once
	white     *ebiten.Image
)

// vertex returns a vertex with a straight-alpha colour.
func vertex(x, y float64, c color.NRGBA, opacity float64) ebiten.Vertex {
	return ebiten.Vertex{
		DstX: float32(x), DstY: float32(y), SrcX: 1, SrcY: 1,
		ColorR: float32(c.R) / 255, ColorG: float32(c.G) / 255, ColorB: float32(c.B) / 255,
		ColorA: float32(c.A) / 255 * float32(opacity),
	}
}

// quads collects axis-aligned rectangles for one DrawTriangles call.
type quads struct {
	vertices []ebiten.Vertex
	indices  []uint16
}

func (q *quads) reset() { q.vertices, q.indices = q.vertices[:0], q.indices[:0] }

func (q *quads) add(x, y, w, h float64, c color.NRGBA, opacity float64) {
	if len(q.vertices)+4 > ebiten.MaxVertexCount {
		return
	}
	n := uint16(len(q.vertices))
	q.vertices = append(q.vertices,
		vertex(x, y, c, opacity), vertex(x+w, y, c, opacity),
		vertex(x+w, y+h, c, opacity), vertex(x, y+h, c, opacity))
	q.indices = append(q.indices, n, n+1, n+2, n, n+2, n+3)
}

func (q *quads) draw(dst *ebiten.Image) {
	if len(q.indices) > 0 {
		dst.DrawTriangles(q.vertices, q.indices, whitePixel(), nil)
	}
}
