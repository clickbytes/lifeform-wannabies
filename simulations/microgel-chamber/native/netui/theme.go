package netui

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

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
)

// hex builds an opaque colour from 0xRRGGBB.
func hex(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

// nrgba converts a scene paint to a straight-alpha colour.
func nrgba(p scene.Paint) color.NRGBA {
	a := math.Round(255 * math.Min(1, math.Max(0, p.Opacity)))
	return color.NRGBA{R: p.Color.R, G: p.Color.G, B: p.Color.B, A: uint8(a)}
}

// Colours of the window around the field, the same as the chamber window's.
var (
	colWindow      = hex(0x0d1f24)
	colPanel       = hex(0x12292f)
	colPanelBorder = hex(0x29474e)
	colText        = hex(0xe3efe9)
	colTextSoft    = hex(0x9db5b1)
	colChartLine   = hex(0x2fbfa6)
	colChartTarget = hex(0xd39a63)
	colChartGrid   = hex(0x2c4a50)
	colChartZero   = hex(0x47676c)
	colBar         = hex(0xc7a841) // the middle of the age ramp
)

// fonts holds the embedded Go fonts. They cover the signs the labels need:
// µ, −, →, ·, ×, — and ….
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

// face returns a face of a size. Sizes are kept to a quarter of a pixel, so
// that resizing the window does not fill the cache with faces.
func (f *fonts) face(source *text.GoTextFaceSource, size float64) *text.GoTextFace {
	size = math.Max(4, math.Round(size*4)/4)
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

// drawTextBaseline draws one line with its baseline at y.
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

// WrapText breaks a text into lines of at most width, measured by measure, at
// spaces. A word longer than a line stays whole on a line of its own.
func WrapText(s string, width float64, measure func(string) float64) []string {
	var lines []string
	line := ""
	start := 0
	flush := func(word string) {
		switch {
		case line == "":
			line = word
		case measure(line+" "+word) <= width:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ' ' {
			if i > start {
				flush(s[start:i])
			}
			start = i + 1
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
