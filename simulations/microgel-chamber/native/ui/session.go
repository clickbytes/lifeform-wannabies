package ui

import (
	"errors"
	"fmt"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/export"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// Mode says where the run on display came from.
type Mode int

const (
	// ModeNone means that no run is loaded.
	ModeNone Mode = iota
	// ModeReference is a complete run computed at once from the inputs.
	ModeReference
	// ModeLive is a run that advances step by step and accepts changes.
	ModeLive
	// ModeRecorded is a run read from a file.
	ModeRecorded
)

// Session is the model state behind the window: the run on display, its
// observation, the current step and the selected gel. It does not draw.
type Session struct {
	mode       Mode
	params     chamber.Params
	instrument observe.Instrument
	source     string

	run      chamber.Result
	obs      *observe.Observation
	live     *chamber.Chamber
	schedule []chamber.ScheduleEntry
	parents  map[int]int
	size     *observe.SizeCheck

	step     int
	selected int
	hasSel   bool
}

// NewSession returns an empty session. The held-out size error is read once
// from the embedded accuracy report, and left out when that fails.
func NewSession() *Session {
	s := &Session{}
	if size, err := export.SizeCheck(); err == nil {
		s.size = size
	}
	return s
}

// Mode returns the origin of the run on display.
func (s *Session) Mode() Mode { return s.mode }

// Loaded reports whether a run is on display.
func (s *Session) Loaded() bool { return s.mode != ModeNone && len(s.run.Frames) > 0 }

// Params returns the inputs of the run on display.
func (s *Session) Params() chamber.Params { return s.params }

// Instrument returns the camera settings of the run on display.
func (s *Session) Instrument() observe.Instrument { return s.instrument }

// Source names the file of a recorded run.
func (s *Session) Source() string { return s.source }

// Head is the last recorded step.
func (s *Session) Head() int { return len(s.run.Frames) - 1 }

// Step is the step on display.
func (s *Session) Step() int { return s.step }

// Frames returns the recorded frames. The caller must not modify them.
func (s *Session) Frames() []chamber.Frame { return s.run.Frames }

// Frame returns the frame on display.
func (s *Session) Frame() chamber.Frame {
	if !s.Loaded() {
		return chamber.Frame{}
	}
	return s.run.Frames[s.step]
}

// Observation returns the observation of the run, or nil when there is none.
func (s *Session) Observation() *observe.Observation { return s.obs }

// CameraFrame returns the observation of the step on display.
func (s *Session) CameraFrame() (observe.Frame, bool) {
	if s.obs == nil || s.step < 0 || s.step >= len(s.obs.Frames) {
		return observe.Frame{}, false
	}
	return s.obs.Frames[s.step], true
}

// Schedule returns the live changes of the run on display.
func (s *Session) Schedule() []chamber.ScheduleEntry { return s.schedule }

// Exploratory reports whether the run carries live changes, which the seven
// model inputs alone do not reproduce.
func (s *Session) Exploratory() bool { return len(s.schedule) > 0 }

// install replaces the run on display.
func (s *Session) install(mode Mode, p chamber.Params, in observe.Instrument, run chamber.Result, obs observe.Observation) {
	s.mode, s.params, s.instrument, s.run = mode, p, in, run
	s.obs = &obs
	s.parents = Parents(run.Events)
	s.live, s.schedule, s.source = nil, nil, ""
	s.hasSel = false
	s.SetStep(s.step)
}

// RunReference computes a complete run. On an error the previous run stays.
func (s *Session) RunReference(p chamber.Params, in observe.Instrument) error {
	run, err := chamber.Run(p)
	if err != nil {
		return err
	}
	if len(run.Frames) == 0 {
		return errors.New("the model returned no frames")
	}
	obs, err := observe.Observe(run, in)
	if err != nil {
		return err
	}
	s.install(ModeReference, p, in, run, obs)
	return nil
}

// StartLive begins a live run at step 0. On an error the previous run stays.
func (s *Session) StartLive(p chamber.Params, in observe.Instrument) error {
	return s.ReplayLive(p, in, nil, 0)
}

// ReplayLive begins a live run and brings it to the given step with a
// schedule of earlier changes. On an error the previous run stays.
func (s *Session) ReplayLive(p chamber.Params, in observe.Instrument, schedule []chamber.ScheduleEntry, step int) error {
	step = min(chamber.Steps, max(0, step))
	c, err := chamber.Replay(p, ScheduleBefore(schedule, step), step)
	if err != nil {
		return err
	}
	// A change made at the final step is applied here, so that it does not
	// depend on whether Replay applies an entry at the step where it stops.
	for _, e := range schedule {
		if e.Step == step {
			if err := c.SetConditions(e.Conditions); err != nil {
				return err
			}
		}
	}
	return s.adopt(c, p, in, step)
}

// adopt puts a live chamber on display at the given step.
func (s *Session) adopt(c *chamber.Chamber, p chamber.Params, in observe.Instrument, step int) error {
	run := c.Result()
	if len(run.Frames) == 0 {
		return errors.New("the model returned no frames")
	}
	obs, err := observe.Observe(run, in)
	if err != nil {
		return err
	}
	selected, hasSel := s.selected, s.hasSel && s.mode == ModeLive
	s.install(ModeLive, p, in, run, obs)
	s.live = c
	s.schedule = append([]chamber.ScheduleEntry(nil), c.Schedule()...)
	s.selected, s.hasSel = selected, hasSel
	s.SetStep(step)
	return nil
}

// LoadRecording puts a recorded run on display.
func (s *Session) LoadRecording(r Recording) error {
	if len(r.Run.Frames) == 0 {
		return errors.New("the recording holds no frames")
	}
	if len(r.Observation.Frames) != len(r.Run.Frames) {
		return fmt.Errorf("the recording holds %d frames but %d observed frames", len(r.Run.Frames), len(r.Observation.Frames))
	}
	s.install(ModeRecorded, r.Params, r.Instrument, r.Run, r.Observation)
	s.schedule, s.source = r.Schedule, r.Name
	return nil
}

// SetStep moves the display to a recorded step. A selected gel that does not
// exist at that step is deselected, as in the browser view.
func (s *Session) SetStep(step int) {
	if !s.Loaded() {
		s.step = 0
		return
	}
	s.step = min(s.Head(), max(0, step))
	if s.hasSel {
		if _, ok := FindParticle(s.run.Frames[s.step].Particles, s.selected); !ok {
			s.hasSel = false
		}
	}
}

// CanAdvance reports whether Advance can move one step forward.
func (s *Session) CanAdvance() bool {
	if !s.Loaded() {
		return false
	}
	return s.step < s.Head() || (s.live != nil && s.Head() < chamber.Steps)
}

// Advance moves one step forward. At the head of a live run it computes the
// next step first. It returns false at the end of the run.
func (s *Session) Advance() (bool, error) {
	if !s.CanAdvance() {
		return false, nil
	}
	if s.step < s.Head() {
		s.SetStep(s.step + 1)
		return true, nil
	}
	if !s.live.Step() {
		return false, nil
	}
	if err := s.adopt(s.live, s.params, s.instrument, s.step+1); err != nil {
		return false, err
	}
	return true, nil
}

// ConditionsAt returns the conditions in force after the given step under a
// schedule: those of the last entry at or before it, or the run's inputs.
func ConditionsAt(p chamber.Params, schedule []chamber.ScheduleEntry, step int) chamber.Conditions {
	c := chamber.Conditions{Ions: p.Ions, Shear: p.Shear, Exchange: p.Exchange, Feedback: p.Feedback}
	for _, e := range schedule {
		if e.Step <= step {
			c = e.Conditions
		}
	}
	return c
}

// ScheduleBefore returns the entries that take effect before the given step.
func ScheduleBefore(schedule []chamber.ScheduleEntry, step int) []chamber.ScheduleEntry {
	var kept []chamber.ScheduleEntry
	for _, e := range schedule {
		if e.Step < step {
			kept = append(kept, e)
		}
	}
	return kept
}

// Conditions returns the conditions in force after the step on display.
func (s *Session) Conditions() chamber.Conditions {
	return ConditionsAt(s.params, s.schedule, s.step)
}

// ErrNotLive is returned when a live change is asked of another kind of run.
var ErrNotLive = errors.New("conditions can change only during a live run")

// ApplyConditions changes ions, shear, exchange and feedback from the step on
// display onward. At the head of the run the change is recorded there. From an
// earlier step, or when that step already carries a change, the run is rebuilt
// up to that step first, which discards the later steps and keeps one schedule
// entry per step. On an error the run is left as it was.
func (s *Session) ApplyConditions(next chamber.Conditions) error {
	if s.mode != ModeLive || s.live == nil {
		return ErrNotLive
	}
	if next == s.Conditions() {
		return nil
	}
	c := s.live
	if n := len(s.schedule); s.step < s.Head() || (n > 0 && s.schedule[n-1].Step >= s.step) {
		kept := ScheduleBefore(s.schedule, s.step)
		rebuilt, err := chamber.Replay(s.params, kept, s.step)
		if err != nil {
			return err
		}
		c = rebuilt
		if next == ConditionsAt(s.params, kept, s.step) {
			return s.adopt(c, s.params, s.instrument, s.step)
		}
	}
	if err := c.SetConditions(next); err != nil {
		return err
	}
	return s.adopt(c, s.params, s.instrument, s.step)
}

// Select marks a gel of the frame on display. It reports whether the gel exists there.
func (s *Session) Select(id int) bool {
	if !s.Loaded() {
		return false
	}
	if _, ok := FindParticle(s.Frame().Particles, id); !ok {
		return false
	}
	s.selected, s.hasSel = id, true
	return true
}

// ClearSelection deselects the gel.
func (s *Session) ClearSelection() { s.hasSel = false }

// SelectAt selects the gel under a pixel of a field of w by h pixels, or
// clears the selection when there is none.
func (s *Session) SelectAt(x, y, w, h float64) {
	s.hasSel = false
	if !s.Loaded() {
		return
	}
	if id, ok := HitTest(s.Frame().Particles, x, y, w, h); ok {
		s.selected, s.hasSel = id, true
	}
}

// Selected returns the selected gel as it is at the step on display.
func (s *Session) Selected() (chamber.Particle, bool) {
	if !s.hasSel || !s.Loaded() {
		return chamber.Particle{}, false
	}
	return FindParticle(s.Frame().Particles, s.selected)
}

// Detail describes the selected gel, or asks for a selection.
func (s *Session) Detail() string {
	if p, ok := s.Selected(); ok {
		return Detail(p, s.parents)
	}
	return NoSelection
}

// Summary returns the model outputs at the head of the run.
func (s *Session) Summary() chamber.Summary {
	if s.live != nil {
		return s.live.Summary()
	}
	return s.run.Summary
}

// Readouts returns the texts of the results panel.
func (s *Session) Readouts() Readouts {
	if !s.Loaded() {
		return Waiting()
	}
	return BuildReadouts(s.Summary(), s.run.FounderPacking, s.Head(), s.obs, s.size)
}
