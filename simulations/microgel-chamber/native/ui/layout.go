package ui

import "image"

// Default and smallest supported window sizes, in logical pixels.
const (
	DefaultWidth  = 1360
	DefaultHeight = 860
	MinWidth      = 1000
	MinHeight     = 600
)

// Layout places the parts of the window. The particle field takes the upper
// left, with the playback bar and the chart under it. The control panel and
// the readouts share the right column.
type Layout struct {
	Size        image.Point
	FieldTitle  image.Rectangle
	Field       image.Rectangle
	Playback    image.Rectangle
	ChartTitle  image.Rectangle
	Chart       image.Rectangle
	ChartLegend image.Rectangle
	Conditions  image.Rectangle
	Results     image.Rectangle
}

const (
	layoutMargin   = 12
	layoutGap      = 8
	titleHeight    = 22
	legendHeight   = 18
	playbackHeight = 100
)

// ComputeLayout returns the layout for a window of w by h logical pixels.
// Sizes below the supported minimum are laid out as the minimum, so that no
// part collapses to nothing.
func ComputeLayout(w, h int) Layout {
	w, h = max(w, MinWidth), max(h, MinHeight)
	l := Layout{Size: image.Pt(w, h)}

	right := min(440, max(404, w*31/100))
	leftX0, leftX1 := layoutMargin, w-right-2*layoutMargin
	rightX0, rightX1 := leftX1+layoutMargin, w-layoutMargin
	top, bottom := layoutMargin, h-layoutMargin

	chartHeight := min(150, max(96, h*15/100))
	l.ChartLegend = image.Rect(leftX0, bottom-legendHeight, leftX1, bottom)
	l.Chart = image.Rect(leftX0, l.ChartLegend.Min.Y-2-chartHeight, leftX1, l.ChartLegend.Min.Y-2)
	l.ChartTitle = image.Rect(leftX0, l.Chart.Min.Y-titleHeight, leftX1, l.Chart.Min.Y)
	l.Playback = image.Rect(leftX0, l.ChartTitle.Min.Y-layoutGap-playbackHeight, leftX1, l.ChartTitle.Min.Y-layoutGap)
	l.FieldTitle = image.Rect(leftX0, top, leftX1, top+titleHeight)
	l.Field = image.Rect(leftX0, l.FieldTitle.Max.Y+2, leftX1, l.Playback.Min.Y-layoutGap)

	split := top + min(368, (bottom-top)*52/100)
	l.Conditions = image.Rect(rightX0, top, rightX1, split)
	l.Results = image.Rect(rightX0, split+layoutGap, rightX1, bottom)
	return l
}

// Parts lists the rectangles of a layout with their names, for checks.
func (l Layout) Parts() map[string]image.Rectangle {
	return map[string]image.Rectangle{
		"field title": l.FieldTitle, "field": l.Field, "playback": l.Playback,
		"chart title": l.ChartTitle, "chart": l.Chart, "chart legend": l.ChartLegend,
		"conditions": l.Conditions, "results": l.Results,
	}
}
