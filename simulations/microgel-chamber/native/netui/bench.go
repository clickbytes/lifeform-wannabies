package netui

import (
	"fmt"
	"time"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

// BenchResult is the cost of a frame, averaged over the measured frames.
// Every frame shows a slightly moved state, so each one rebuilds the scene.
type BenchResult struct {
	Frames int
	Blobs  int
	Bonds  int
	Gels   int
	Width  int
	Height int
	// BuildMs is the time to turn a snapshot into a scene. DrawMs is the time
	// the window spends issuing the drawing of one frame. FrameMs is the time
	// from one frame to the next with the display wait switched off, which
	// adds the widgets and the work of the graphics driver.
	BuildMs float64
	DrawMs  float64
	FrameMs float64
}

// String formats the measurement as one line.
func (b BenchResult) String() string {
	return fmt.Sprintf("%d blobs, %d bonds, %d gels at %d×%d over %d frames: scene %.2f ms, draw %.2f ms, whole frame %.2f ms (%.0f frames per second)",
		b.Blobs, b.Bonds, b.Gels, b.Width, b.Height, b.Frames, b.BuildMs, b.DrawMs, b.FrameMs, 1000/b.FrameMs)
}

// benchWarmup is the number of frames drawn before the measurement starts,
// while shaders compile and buffers grow.
const benchWarmup = 40

type benchRun struct {
	want  int
	base  network.Snapshot
	tick  int
	seen  int // frames drawn, warm-up included
	done  bool
	stats scene.Stats

	build  time.Duration
	builds int
	draw   time.Duration
	first  time.Time
	last   time.Time
}

func newBenchRun(frames int, state *network.Snapshot) *benchRun {
	b := &benchRun{want: frames}
	scene.Jiggle(&b.base, state, 0)
	b.base.Time = state.Time
	return b
}

// jiggle moves every blob a little, so that the frame is a new picture.
func (b *benchRun) jiggle(front *network.Snapshot) {
	b.tick++
	scene.Jiggle(front, &b.base, b.tick)
}

func (b *benchRun) measuring() bool { return b.seen >= benchWarmup && !b.done }

func (b *benchRun) built(took time.Duration) {
	if b.measuring() {
		b.build += took
		b.builds++
	}
}

func (b *benchRun) drawn(start time.Time, took time.Duration, stats scene.Stats) {
	b.seen++
	switch {
	case b.done || b.seen < benchWarmup:
	case b.seen == benchWarmup:
		b.first = start
	default:
		b.draw += took
		b.last = start
		b.stats = stats
		b.done = b.seen-benchWarmup >= b.want
	}
}

func (b *benchRun) result(width, height int) BenchResult {
	n := float64(max(b.seen-benchWarmup, 1))
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	return BenchResult{
		Frames: b.seen - benchWarmup, Blobs: b.stats.Blobs, Bonds: b.stats.Bonds, Gels: b.stats.Gels,
		Width: width, Height: height,
		BuildMs: ms(b.build) / float64(max(b.builds, 1)),
		DrawMs:  ms(b.draw) / n,
		FrameMs: ms(b.last.Sub(b.first)) / n,
	}
}
