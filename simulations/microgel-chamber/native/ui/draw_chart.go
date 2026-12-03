package ui

import (
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// CameraScale returns the pixels per micrometre and the top-left corner of the
// camera frame inside a view of w by h pixels, as in cameraField() of view.js.
func CameraScale(w, h float64, fieldUM [2]float64) (scale, x, y float64) {
	scale = math.Min((w-26)/fieldUM[0], (h-46)/fieldUM[1])
	return scale, (w - fieldUM[0]*scale) / 2, (h - fieldUM[1]*scale) / 2
}

// drawCamera paints what the camera resolved at one step, a port of
// cameraField() in view.js: grey disks at their diameter in an 80 × 50 µm frame.
func (p *painter) drawCamera(screen *ebiten.Image, r image.Rectangle, frame observe.Frame, fieldUM [2]float64) {
	if r.Empty() {
		return
	}
	dst := screen.SubImage(r).(*ebiten.Image)
	x0, y0 := float64(r.Min.X), float64(r.Min.Y)
	w, h := float64(r.Dx()), float64(r.Dy())
	vector.FillRect(dst, float32(x0), float32(y0), float32(w), float32(h), colCameraBack, false)

	scale, fx, fy := CameraScale(w, h, fieldUM)
	fx, fy = x0+fx, y0+fy
	fw, fh := fieldUM[0]*scale, fieldUM[1]*scale
	vector.StrokeRect(dst, float32(math.Round(fx))+0.5, float32(math.Round(fy))+0.5, float32(math.Round(fw)), float32(math.Round(fh)), 1, colCameraFrame, false)

	if frame.Spots == nil {
		face := p.fonts.face(p.fonts.regular, 14)
		s := "No exposure at this step"
		drawTextBaseline(dst, s, face, x0+(w-textWidth(s, face))/2, y0+h/2, colCameraText)
		return
	}
	for _, spot := range frame.Spots {
		vector.FillCircle(dst, float32(fx+scale*spot.XUM), float32(fy+scale*spot.YUM), float32(scale*spot.DiameterUM/2), colCameraSpot, true)
	}
	vector.FillRect(dst, float32(fx+5), float32(fy+fh-8), float32(5*scale), 2, colCameraText, false)
	drawTextBaseline(dst, "5 µm", p.fonts.face(p.fonts.regular, 11), fx+5, fy+fh-12, colCameraText)
}

// ChartRuns returns the stretches of consecutive frames in which the
// two-family comparison exists, as index ranges [from, to). The chart leaves a
// gap between them.
func ChartRuns(frames []chamber.Frame) [][2]int {
	var runs [][2]int
	start := -1
	for i, f := range frames {
		switch {
		case f.Excess != nil && start < 0:
			start = i
		case f.Excess == nil && start >= 0:
			runs = append(runs, [2]int{start, i})
			start = -1
		}
	}
	if start >= 0 {
		runs = append(runs, [2]int{start, len(frames)})
	}
	return runs
}

// chartPlot is the plotting area inside the chart rectangle, with the margins
// of chart() in view.js.
type chartPlot struct{ left, right, top, bottom float64 }

func newChartPlot(r image.Rectangle) chartPlot {
	return chartPlot{float64(r.Min.X) + 32, float64(r.Max.X) - 8, float64(r.Min.Y) + 8, float64(r.Max.Y) - 17}
}

func (c chartPlot) x(step float64) float64 {
	return c.left + (c.right-c.left)*step/chamber.Steps
}

func (c chartPlot) y(q float64) float64 { return c.top + (c.bottom-c.top)*(1-q)/2 }

// drawChart paints the signed A − B packing contrast (solid) and its matched
// passive control (dashed) over the steps, a port of chart() in view.js.
func (p *painter) drawChart(screen *ebiten.Image, r image.Rectangle, frames []chamber.Frame, step int) {
	if r.Empty() {
		return
	}
	dst := screen.SubImage(r).(*ebiten.Image)
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), ColPanel, false)
	vector.StrokeRect(dst, float32(r.Min.X)+0.5, float32(r.Min.Y)+0.5, float32(r.Dx())-1, float32(r.Dy())-1, 1, colPanelBorder, false)

	plot := newChartPlot(r)
	face := p.fonts.face(p.fonts.mono, 10)
	x0, h := float64(r.Min.X), float64(r.Dy())
	for _, v := range []int{-1, 0, 1} {
		y := float32(math.Round(plot.y(float64(v)))) + 0.5
		vector.StrokeLine(dst, float32(plot.left), y, float32(plot.right), y, 1, colChartGrid, false)
		drawTextBaseline(dst, strconv.Itoa(v), face, x0+8, float64(r.Min.Y)+math.Min(h-15, plot.y(float64(v))-float64(r.Min.Y)+4), colTextSoft)
	}
	drawTextBaseline(dst, "0", face, plot.left, float64(r.Max.Y)-3, colTextSoft)
	last := strconv.Itoa(chamber.Steps)
	drawTextBaseline(dst, last, face, plot.right-textWidth(last, face), float64(r.Max.Y)-3, colTextSoft)

	value := func(f chamber.Frame, passive bool) float64 {
		v := f.Contrast
		if passive {
			v = f.Passive
		}
		if v == nil {
			return 0
		}
		return math.Max(-1.2, math.Min(1.2, *v))
	}
	for _, run := range ChartRuns(frames) {
		for _, passive := range []bool{false, true} {
			line := make([]Point, 0, run[1]-run[0])
			for i := run[0]; i < run[1]; i++ {
				line = append(line, Point{plot.x(float64(frames[i].Step)), plot.y(value(frames[i], passive))})
			}
			if passive {
				for _, d := range Dashes(line, 5, 4) {
					vector.StrokeLine(dst, float32(d[0].X), float32(d[0].Y), float32(d[1].X), float32(d[1].Y), 2, ColChartPassive, true)
				}
				continue
			}
			if len(line) < 2 {
				continue
			}
			p.path.Reset()
			p.path.MoveTo(float32(line[0].X), float32(line[0].Y))
			for _, q := range line[1:] {
				p.path.LineTo(float32(q.X), float32(q.Y))
			}
			draw := &vector.DrawPathOptions{AntiAlias: true}
			draw.ColorScale.ScaleWithColor(ColChartContrast)
			vector.StrokePath(dst, &p.path, &vector.StrokeOptions{Width: 2, LineJoin: vector.LineJoinRound}, draw)
		}
	}

	cx := float32(math.Round(plot.x(float64(step)))) + 0.5
	vector.StrokeLine(dst, cx, float32(plot.top), cx, float32(plot.bottom), 1, colChartCursor, false)
}

// drawChartLegend draws the key of the two lines under the chart.
func (p *painter) drawChartLegend(screen *ebiten.Image, r image.Rectangle) {
	face := p.fonts.face(p.fonts.mono, 12)
	x, mid := float64(r.Min.X)+2, float32(r.Min.Y)+float32(r.Dy())/2
	vector.StrokeLine(screen, float32(x), mid, float32(x)+17, mid, 3, ColChartContrast, false)
	drawTextMiddle(screen, "Selected rule", face, x+22, r, colText)
	x += 22 + textWidth("Selected rule", face) + 14
	for _, d := range Dashes([]Point{{x, float64(mid)}, {x + 17, float64(mid)}}, 5, 4) {
		vector.StrokeLine(screen, float32(d[0].X), mid, float32(d[1].X), mid, 2, ColChartPassive, false)
	}
	drawTextMiddle(screen, "Passive control", face, x+22, r, colText)
	x += 22 + textWidth("Passive control", face) + 14
	drawTextMiddle(screen, "Gaps = insufficient history", face, x, r, colTextSoft)
}

// drawTitle draws a section heading with an optional note at the right edge.
func (p *painter) drawTitle(screen *ebiten.Image, r image.Rectangle, title, note string) {
	drawTextMiddle(screen, title, p.fonts.face(p.fonts.medium, 15), float64(r.Min.X)+2, r, colText)
	if note != "" {
		face := p.fonts.face(p.fonts.mono, 12)
		drawTextMiddle(screen, note, face, float64(r.Max.X)-2-textWidth(note, face), r, colTextSoft)
	}
}
