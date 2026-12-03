package netui

import (
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network/analysis"
)

// chartPlot is the plotting area inside the chart rectangle.
type chartPlot struct {
	left, right, top, bottom float64
	span                     float64 // seconds on the time axis
}

func newChartPlot(r image.Rectangle, span float64) chartPlot {
	return chartPlot{float64(r.Min.X) + 34, float64(r.Max.X) - 10, float64(r.Min.Y) + 9, float64(r.Max.Y) - 18, span}
}

func (c chartPlot) x(time float64) float64 { return c.left + (c.right-c.left)*time/c.span }

// y places a contrast from −1 at the bottom to +1 at the top.
func (c chartPlot) y(v float64) float64 {
	v = math.Max(-1, math.Min(1, v))
	return c.top + (c.bottom-c.top)*(1-v)/2
}

// drawChart paints the family contrast A − B over simulated time, with the
// target in the direction of the founders' initial difference. Observations
// without eligible gels of both families leave a gap.
func (r *Renderer) drawChart(screen *ebiten.Image, rect image.Rectangle, o Observed, now float64) {
	if rect.Empty() {
		return
	}
	dst := screen.SubImage(rect).(*ebiten.Image)
	vector.FillRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), colPanel, false)
	vector.StrokeRect(dst, float32(rect.Min.X)+0.5, float32(rect.Min.Y)+0.5, float32(rect.Dx())-1, float32(rect.Dy())-1, 1, colPanelBorder, false)

	plot := newChartPlot(rect, ChartSpan(now))
	face := r.fonts.face(r.fonts.mono, 10)
	for _, v := range []int{-1, 0, 1} {
		y := float32(math.Round(plot.y(float64(v)))) + 0.5
		grid := colChartGrid
		if v == 0 {
			grid = colChartZero
		}
		vector.StrokeLine(dst, float32(plot.left), y, float32(plot.right), y, 1, grid, false)
		label := strconv.Itoa(v)
		if v < 0 {
			label = "−1"
		}
		drawTextBaseline(dst, label, face, plot.left-6-textWidth(label, face), float64(y)+3.5, colTextSoft)
	}
	drawTextBaseline(dst, "0 s", face, plot.left, float64(rect.Max.Y)-5, colTextSoft)
	end := strconv.FormatFloat(plot.span, 'f', -1, 64) + " s"
	drawTextBaseline(dst, end, face, plot.right-textWidth(end, face), float64(rect.Max.Y)-5, colTextSoft)

	// The target, dashed, with its name at the right end. Without an
	// orientation both signs are marked.
	signs := []float64{float64(Orientation(o))}
	if signs[0] == 0 {
		signs = []float64{1, -1}
	}
	for i, sign := range signs {
		y := float32(math.Round(plot.y(sign*analysis.Target))) + 0.5
		for x := plot.left; x < plot.right; x += 9 {
			vector.StrokeLine(dst, float32(x), y, float32(math.Min(x+5, plot.right)), y, 1, colChartTarget, false)
		}
		if i == 0 {
			label := "target +" + Fixed(analysis.Target, 2)
			if sign < 0 {
				label = "target −" + Fixed(analysis.Target, 2)
			}
			ly := float64(y) - 4
			if sign < 0 {
				ly = float64(y) + 11
			}
			drawTextBaseline(dst, label, face, plot.right-textWidth(label, face), ly, colTextSoft)
		}
	}

	runs := ContrastRuns(o.History)
	if len(runs) == 0 {
		note := "No observation with eligible descendants of both families yet"
		if len(o.History) == 0 {
			note = "No lineage observations"
		}
		soft := r.fonts.face(r.fonts.regular, 12)
		drawTextBaseline(dst, note, soft, (plot.left+plot.right-textWidth(note, soft))/2, plot.y(0.5)+4, colTextSoft)
		return
	}
	for _, run := range runs {
		first := o.History[run[0]]
		if run[1]-run[0] == 1 {
			vector.FillCircle(dst, float32(plot.x(first.Time)), float32(plot.y(first.Contrast.Value)), 2, colChartLine, true)
			continue
		}
		r.path.Reset()
		r.path.MoveTo(float32(plot.x(first.Time)), float32(plot.y(first.Contrast.Value)))
		for _, p := range o.History[run[0]+1 : run[1]] {
			r.path.LineTo(float32(plot.x(p.Time)), float32(plot.y(p.Contrast.Value)))
		}
		draw := &vector.DrawPathOptions{AntiAlias: true}
		draw.ColorScale.ScaleWithColor(colChartLine)
		vector.StrokePath(dst, &r.path, &vector.StrokeOptions{Width: 2, LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}, draw)
	}
	// The latest value gets a marker with a ring of the surface colour.
	if last := o.History[len(o.History)-1]; last.Contrast.OK {
		x, y := float32(plot.x(last.Time)), float32(plot.y(last.Contrast.Value))
		vector.FillCircle(dst, x, y, 5.5, colPanel, true)
		vector.FillCircle(dst, x, y, 3.5, colChartLine, true)
	}
}

// drawAgeBars paints the histogram of blob ages of the selected gel into a
// cell of the readout panel: blobs that joined last on the left, blobs that
// have been in a gel since the start on the right.
func (r *Renderer) drawAgeBars(dst *ebiten.Image, rect image.Rectangle, bins [AgeBins]int, counted int) {
	face := r.fonts.face(r.fonts.mono, 10)
	base := float64(rect.Max.Y) - 14
	top := float64(rect.Min.Y) + 2
	left, right := float64(rect.Min.X)+2, float64(rect.Max.X)-2
	vector.StrokeLine(dst, float32(left), float32(base)+0.5, float32(right), float32(base)+0.5, 1, colChartZero, false)
	drawTextBaseline(dst, "joined now", face, left, float64(rect.Max.Y)-2, colTextSoft)
	end := "in a gel since the start"
	drawTextBaseline(dst, end, face, right-textWidth(end, face), float64(rect.Max.Y)-2, colTextSoft)
	if counted == 0 {
		drawTextBaseline(dst, Dash, face, (left+right)/2, base-8, colTextSoft)
		return
	}
	most := 1
	for _, n := range bins {
		most = max(most, n)
	}
	step := (right - left) / AgeBins
	for i, n := range bins {
		if n == 0 {
			continue
		}
		h := math.Max(2, (base-top)*float64(n)/float64(most))
		// Two pixels of the surface separate neighbouring bars.
		vector.FillRect(dst, float32(left+float64(i)*step+1), float32(base-h), float32(step-2), float32(h), colBar, false)
	}
}

// drawTitle draws a section heading with an optional note at the right edge.
func (r *Renderer) drawTitle(screen *ebiten.Image, rect image.Rectangle, title, note string) {
	drawTextMiddle(screen, title, r.fonts.face(r.fonts.medium, 15), float64(rect.Min.X)+2, rect, colText)
	if note != "" {
		face := r.fonts.face(r.fonts.mono, 12)
		drawTextMiddle(screen, note, face, float64(rect.Max.X)-2-textWidth(note, face), rect, colTextSoft)
	}
}

// drawCaption draws a soft text in up to two lines.
func (r *Renderer) drawCaption(screen *ebiten.Image, rect image.Rectangle, s string) {
	face := r.fonts.face(r.fonts.regular, 12)
	lines := WrapText(s, float64(rect.Dx())-4, func(t string) float64 { return textWidth(t, face) })
	for i, line := range lines {
		if i == 2 {
			break
		}
		drawText(screen, line, face, float64(rect.Min.X)+2, float64(rect.Min.Y)+1+float64(i)*16, colTextSoft)
	}
}
