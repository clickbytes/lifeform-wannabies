package netui

import "time"

// Speeds are the choices of the speed control, as multiples of real time: at
// 1 the model advances one simulated second per second of wall-clock time.
var Speeds = []float64{0.25, 0.5, 1, 2, 4, 8, 16}

// SpeedLabels are the names of the speed choices.
var SpeedLabels = []string{"× 0.25", "× 0.5", "× 1", "× 2", "× 4", "× 8", "× 16"}

// DefaultSpeed is the index of real time in Speeds.
const DefaultSpeed = 2

// SpeedIndex returns the choice nearest to a multiple of real time.
func SpeedIndex(speed float64) int {
	best := 0
	for i, v := range Speeds {
		if abs(v-speed) < abs(Speeds[best]-speed) {
			best = i
		}
	}
	return best
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// Scheduler turns a requested speed into a number of time steps for each
// slice of work. It never asks for more steps than fit into the budget at the
// measured cost of a step, so a model that cannot keep up runs slower instead
// of holding the lock for longer. The zero value is not ready: set Dt and Budget.
type Scheduler struct {
	Dt     float64       // simulated seconds per time step
	Budget time.Duration // most wall-clock time one slice may take

	cost float64 // estimated wall-clock seconds per step, 0 before any measurement
	debt float64 // simulated seconds asked for and not yet computed
}

// maxLag is the longest stretch of wall-clock time whose steps are made up
// later. Time lost beyond it, to a pause of the process or a slow model, is
// dropped, which keeps a late start from turning into a burst.
const maxLag = 250 * time.Millisecond

// Plan returns the number of steps to compute now, given the speed as a
// multiple of real time and the wall-clock time since the previous call.
func (s *Scheduler) Plan(speed float64, elapsed time.Duration) int {
	if !(speed > 0) || !(s.Dt > 0) || elapsed <= 0 {
		return 0
	}
	s.debt += speed * min(elapsed, maxLag).Seconds()
	s.debt = min(s.debt, speed*maxLag.Seconds())
	want := int(s.debt / s.Dt)
	limit := s.Limit()
	if want <= limit {
		s.debt -= float64(want) * s.Dt
		return want
	}
	// The model cannot keep up. What does not fit into this slice is given up.
	s.debt = 0
	return limit
}

// Limit is the largest number of steps one slice may hold: what fits into
// the budget at the measured cost, and a single step before any measurement.
func (s *Scheduler) Limit() int {
	if !(s.cost > 0) {
		return 1
	}
	return max(1, int(s.Budget.Seconds()/s.cost))
}

// Record tells the scheduler how long a slice of steps took.
func (s *Scheduler) Record(steps int, took time.Duration) {
	if steps <= 0 || took <= 0 {
		return
	}
	per := took.Seconds() / float64(steps)
	if s.cost == 0 {
		s.cost = per
		return
	}
	s.cost += 0.25 * (per - s.cost)
}

// Cost is the measured wall-clock time of one step, and false before any measurement.
func (s *Scheduler) Cost() (time.Duration, bool) {
	return time.Duration(s.cost * float64(time.Second)), s.cost > 0
}

// Rest forgets the steps owed, as after a pause.
func (s *Scheduler) Rest() { s.debt = 0 }

// SpeedMeter measures the speed actually reached: simulated seconds per
// second of wall-clock time over about the last second.
type SpeedMeter struct {
	samples []speedSample
}

type speedSample struct {
	wall time.Time
	sim  float64
}

// meterWindow is the stretch of wall-clock time the meter looks back over.
const meterWindow = time.Second

// Add records the simulated time reached at a wall-clock time.
func (m *SpeedMeter) Add(wall time.Time, sim float64) {
	m.samples = append(m.samples, speedSample{wall, sim})
	first := 0
	for first < len(m.samples)-2 && wall.Sub(m.samples[first+1].wall) >= meterWindow {
		first++
	}
	if first > 0 {
		m.samples = append(m.samples[:0], m.samples[first:]...)
	}
}

// Reset forgets the samples, as after a pause.
func (m *SpeedMeter) Reset() { m.samples = m.samples[:0] }

// Speed returns the multiple of real time reached, and false until the
// samples span a fifth of a second.
func (m *SpeedMeter) Speed() (float64, bool) {
	if len(m.samples) < 2 {
		return 0, false
	}
	a, b := m.samples[0], m.samples[len(m.samples)-1]
	wall := b.wall.Sub(a.wall)
	if wall < meterWindow/5 {
		return 0, false
	}
	return (b.sim - a.sim) / wall.Seconds(), true
}
