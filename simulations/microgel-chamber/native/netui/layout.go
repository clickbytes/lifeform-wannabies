package netui

import "image"

// Default and smallest supported window sizes, in logical pixels.
const (
	DefaultWidth  = 1360
	DefaultHeight = 860
	MinWidth      = 1100
	MinHeight     = 700
)

// FieldAspect is the width of the field over its height: 80 µm by 50 µm.
const FieldAspect = 80.0 / 50.0

// Layout places the parts of the window. The field takes the upper left,
// with the transport bar, the chart and the caption under it. The controls
// and the readouts share the right column.
type Layout struct {
	Size       image.Point
	FieldTitle image.Rectangle
	Field      image.Rectangle
	Transport  image.Rectangle
	ChartTitle image.Rectangle
	Chart      image.Rectangle
	Caption    image.Rectangle
	Controls   image.Rectangle
	Readouts   image.Rectangle
}

const (
	layoutMargin    = 12
	layoutGap       = 8
	titleHeight     = 22
	captionHeight   = 34
	transportHeight = 80
)

// ComputeLayout returns the layout for a window of w by h logical pixels and
// a field of the given aspect. Sizes below the supported minimum are laid out
// as the minimum, so that no part collapses to nothing.
func ComputeLayout(w, h int, aspect float64) Layout {
	w, h = max(w, MinWidth), max(h, MinHeight)
	if !(aspect > 0) {
		aspect = FieldAspect
	}
	l := Layout{Size: image.Pt(w, h)}

	right := min(440, max(404, w*31/100))
	leftX0, leftX1 := layoutMargin, w-right-2*layoutMargin
	rightX0, rightX1 := leftX1+layoutMargin, w-layoutMargin
	top, bottom := layoutMargin, h-layoutMargin

	chartHeight := min(132, max(88, h*14/100))
	l.Caption = image.Rect(leftX0, bottom-captionHeight, leftX1, bottom)
	l.Chart = image.Rect(leftX0, l.Caption.Min.Y-4-chartHeight, leftX1, l.Caption.Min.Y-4)
	l.ChartTitle = image.Rect(leftX0, l.Chart.Min.Y-titleHeight, leftX1, l.Chart.Min.Y)
	l.Transport = image.Rect(leftX0, l.ChartTitle.Min.Y-layoutGap-transportHeight, leftX1, l.ChartTitle.Min.Y-layoutGap)
	l.FieldTitle = image.Rect(leftX0, top, leftX1, top+titleHeight)

	// The field keeps its aspect: as large as the space allows, centred.
	space := image.Rect(leftX0, l.FieldTitle.Max.Y+2, leftX1, l.Transport.Min.Y-layoutGap)
	fw, fh := space.Dx(), int(float64(space.Dx())/aspect+0.5)
	if fh > space.Dy() {
		fw, fh = int(float64(space.Dy())*aspect+0.5), space.Dy()
	}
	x0 := space.Min.X + (space.Dx()-fw)/2
	y0 := space.Min.Y + (space.Dy()-fh)/2
	l.Field = image.Rect(x0, y0, x0+fw, y0+fh)

	split := top + (bottom-top)*49/100
	l.Controls = image.Rect(rightX0, top, rightX1, split)
	l.Readouts = image.Rect(rightX0, split+layoutGap, rightX1, bottom)
	return l
}

// Parts lists the rectangles of a layout with their names, for checks.
func (l Layout) Parts() map[string]image.Rectangle {
	return map[string]image.Rectangle{
		"field title": l.FieldTitle, "field": l.Field, "transport": l.Transport,
		"chart title": l.ChartTitle, "chart": l.Chart, "caption": l.Caption,
		"controls": l.Controls, "readouts": l.Readouts,
	}
}
