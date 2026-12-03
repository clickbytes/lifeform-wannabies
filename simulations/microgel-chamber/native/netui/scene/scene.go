// Package scene turns one state of the gel network into a picture made of
// resolution-independent primitives: filled and stroked paths, discs, line
// segments and labels, all in field coordinates (micrometres, y down).
//
// The package draws nothing itself and imports no graphics library. The window
// rasterises a Scene with Ebitengine, and WriteSVG writes the same primitives
// as a standalone SVG file, so the two pictures share every shape and colour.
package scene

// RGB is an opaque sRGB colour.
type RGB struct{ R, G, B uint8 }

// Hex builds a colour from 0xRRGGBB.
func Hex(v uint32) RGB { return RGB{uint8(v >> 16), uint8(v >> 8), uint8(v)} }

// Paint is a colour with an opacity from 0 to 1. Opacity 0 paints nothing.
type Paint struct {
	Color   RGB
	Opacity float64
}

// On reports whether the paint leaves a mark.
func (p Paint) On() bool { return p.Opacity > 0 }

// Point is a position in micrometres.
type Point struct{ X, Y float64 }

// SegKind is the kind of a path segment.
type SegKind uint8

// Path segment kinds. A quadratic segment uses C1 as its control point, a
// cubic segment C1 and C2. P is the end point. Close has no coordinates.
const (
	MoveTo SegKind = iota
	LineTo
	QuadTo
	CubicTo
	Close
)

// Seg is one segment of a path.
type Seg struct {
	Kind   SegKind
	C1, C2 Point
	P      Point
}

// Circle is a disc with its centre and radius in micrometres.
type Circle struct{ X, Y, R float64 }

// Line is a straight segment.
type Line struct{ X0, Y0, X1, Y1 float64 }

// Kind says which fields of an Item are in use.
type Kind uint8

// Item kinds.
const (
	KindPath    Kind = iota // Path, Fill, Stroke, Width
	KindCircles             // Circles, Fill
	KindLines               // Lines, Stroke, Width
	KindText                // Text, At, Size, Anchor, Fill
)

// Layer names what an item depicts. Items are drawn in the order of the
// slice. The layer is a label for tests, the SVG file and its readers.
type Layer uint8

// Layers, from the back of the picture to the front.
const (
	LayerFlow      Layer = iota // marks of the shear profile
	LayerWall                   // the two walls
	LayerBath                   // unbound blobs
	LayerBody                   // gel bodies
	LayerBlob                   // bonded blobs
	LayerBond                   // the mesh, over the blobs it joins
	LayerSelection              // highlight of the selected gel
	LayerOverlay                // stamp, key and scale bar
)

var layerNames = [...]string{"flow", "wall", "bath", "body", "blob", "bond", "selection", "overlay"}

// String returns the name used in the SVG file.
func (l Layer) String() string {
	if int(l) < len(layerNames) {
		return layerNames[l]
	}
	return "unknown"
}

// Anchor is the horizontal alignment of a label about its position.
type Anchor uint8

// Anchors.
const (
	AnchorStart Anchor = iota
	AnchorMiddle
	AnchorEnd
)

// Item is one primitive, or one batch of like primitives that share a paint.
type Item struct {
	Kind  Kind
	Layer Layer

	Fill   Paint
	Stroke Paint
	Width  float64 // stroke width in micrometres

	Path    []Seg
	Circles []Circle
	Lines   []Line

	// A label in the monospaced face. At is the start, middle or end of the
	// baseline, as the anchor says. Size is the font size in micrometres.
	Text   string
	At     Point
	Size   float64
	Anchor Anchor
}

// Gradient is the radial light of the field: Inner at the centre, fading
// linearly to Outer at the radius and beyond.
type Gradient struct {
	Centre Point
	Radius float64
	Inner  RGB
	Outer  RGB
}

// Scene is the picture of one state. Everything outside the rectangle from
// (0, 0) to (Width, Height) is cut off by the back end.
type Scene struct {
	Width      float64
	Height     float64
	Background Gradient
	Items      []Item
}

// Count returns the number of items of a kind on a layer, and the number of
// primitives they hold: segments of paths, discs, lines or labels.
func (s *Scene) Count(layer Layer, kind Kind) (items, primitives int) {
	for i := range s.Items {
		it := &s.Items[i]
		if it.Layer != layer || it.Kind != kind {
			continue
		}
		items++
		switch kind {
		case KindPath:
			primitives += len(it.Path)
		case KindCircles:
			primitives += len(it.Circles)
		case KindLines:
			primitives += len(it.Lines)
		case KindText:
			primitives++
		}
	}
	return items, primitives
}

// TextAdvance is the advance of one character of the monospaced face as a
// fraction of the font size. Go Mono, the face of the window, has 0.6.
const TextAdvance = 0.6

// TextWidth is the width of a single-line label in micrometres.
func TextWidth(s string, size float64) float64 {
	n := 0
	for range s {
		n++
	}
	return TextAdvance * size * float64(n)
}
