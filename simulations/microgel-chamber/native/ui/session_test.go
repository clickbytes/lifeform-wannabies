package ui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/export"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

func recorded(t *testing.T, name string) *Session {
	t.Helper()
	rec, err := LoadRecording(name)
	if err != nil {
		t.Fatal(err)
	}
	s := NewSession()
	if err := s.LoadRecording(rec); err != nil {
		t.Fatal(err)
	}
	return s
}

func liveSession(t *testing.T, steps int) *Session {
	t.Helper()
	s := NewSession()
	if err := s.StartLive(chamber.DefaultParams(), observe.DefaultInstrument()); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < steps; i++ {
		if moved, err := s.Advance(); err != nil || !moved {
			t.Fatalf("Advance at step %d: moved %v, err %v", i, moved, err)
		}
	}
	return s
}

func TestEmptySession(t *testing.T) {
	s := NewSession()
	if s.Loaded() || s.Mode() != ModeNone || s.CanAdvance() {
		t.Error("a new session claims to hold a run")
	}
	if moved, err := s.Advance(); moved || err != nil {
		t.Errorf("Advance on an empty session: %v, %v", moved, err)
	}
	s.SetStep(50)
	s.SelectAt(10, 10, 100, 100)
	if s.Step() != 0 || s.Select(1) || s.Detail() != NoSelection || s.Readouts() != Waiting() {
		t.Error("an empty session reacts to input")
	}
	if _, ok := s.CameraFrame(); ok {
		t.Error("an empty session has a camera frame")
	}
	if _, err := s.ExportRun(t.TempDir()); err == nil {
		t.Error("an empty session exports a run")
	}
	if _, err := s.ExportCamera(t.TempDir()); err == nil {
		t.Error("an empty session exports detections")
	}
	if err := s.ApplyConditions(chamber.Conditions{}); !errors.Is(err, ErrNotLive) {
		t.Errorf("ApplyConditions on an empty session: %v", err)
	}
}

func TestRecordedSession(t *testing.T) {
	s := recorded(t, "default-seed7")
	if s.Mode() != ModeRecorded || s.Head() != chamber.Steps || s.Source() != "default-seed7" {
		t.Fatalf("mode %v, head %d, source %q", s.Mode(), s.Head(), s.Source())
	}
	s.SetStep(80)
	if !s.Select(35) {
		t.Fatal("gel #35 exists at step 80")
	}
	if got, want := s.Detail(), "#1 → #3 → #7 → #11 → #35 · founder material 0.0% · packing 0.08"; got != want {
		t.Errorf("Detail = %q, want %q", got, want)
	}
	// Gel #35 was born at step 70. Before that it cannot stay selected.
	s.SetStep(60)
	if _, ok := s.Selected(); ok || s.Detail() != NoSelection {
		t.Error("the selection survived a step at which the gel does not exist")
	}
	if s.Select(35) {
		t.Error("selected a gel that does not exist at step 60")
	}
	s.SetStep(-5)
	if s.Step() != 0 {
		t.Errorf("step %d after SetStep(-5)", s.Step())
	}
	s.SetStep(999)
	if s.Step() != chamber.Steps || s.CanAdvance() {
		t.Errorf("step %d after SetStep(999)", s.Step())
	}
	if moved, _ := s.Advance(); moved {
		t.Error("a recorded run advanced past its last frame")
	}

	s.SetStep(80)
	camera, ok := s.CameraFrame()
	if !ok || len(camera.Spots) != 2 {
		t.Errorf("camera frame at step 80: %v, %v", camera.Spots, ok)
	}
	s.SetStep(81)
	if camera, _ := s.CameraFrame(); camera.Spots != nil {
		t.Error("step 81 lies between exposures")
	}

	if err := s.ApplyConditions(chamber.Conditions{Ions: 0.1}); !errors.Is(err, ErrNotLive) {
		t.Errorf("ApplyConditions on a recorded run: %v", err)
	}
	if _, err := s.ExportRun(t.TempDir()); !errors.Is(err, ErrRecordedExport) {
		t.Errorf("ExportRun on a recorded run: %v", err)
	}
}

func TestSelectAt(t *testing.T) {
	s := recorded(t, "default-seed7")
	s.SetStep(80)
	p, _ := FindParticle(s.Frame().Particles, 35)
	const w, h = 900.0, 520.0
	s.SelectAt(p.X*w, p.Y*h, w, h)
	if got, ok := s.Selected(); !ok || got.ID != 35 {
		// Another gel may overlap the centre exactly only if it is nearer, which it cannot be.
		t.Errorf("clicking the centre of #35 selected %v, %v", got.ID, ok)
	}
	s.SelectAt(5, 5, w, h)
	if _, ok := s.Selected(); ok {
		t.Error("clicking empty water kept a selection")
	}
}

func TestLoadRecordingErrors(t *testing.T) {
	if _, err := LoadRecording("no-such-case"); err == nil {
		t.Error("an unknown case name loaded")
	}
	if _, err := LoadRecording(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("a missing file loaded")
	}
	if _, err := DecodeRecording([]byte(`{"hello": 1}`)); err == nil {
		t.Error("an unrelated JSON document decoded")
	}
	if _, err := DecodeRecording([]byte(`not json`)); err == nil {
		t.Error("a non-JSON file decoded")
	}
	if _, err := DecodeRecording([]byte(`{"run": {"frames": []}, "observation": {"frames": []}}`)); err == nil {
		t.Error("a recording without frames decoded")
	}
}

func TestReferenceRunMatchesRecording(t *testing.T) {
	rec, err := LoadRecording("default-seed7")
	if err != nil {
		t.Fatal(err)
	}
	s := NewSession()
	if err := s.RunReference(rec.Params, rec.Instrument); err != nil {
		t.Fatal(err)
	}
	if s.Mode() != ModeReference || s.Head() != chamber.Steps || s.Exploratory() {
		t.Fatalf("mode %v, head %d", s.Mode(), s.Head())
	}
	if !reflect.DeepEqual(s.Summary(), rec.Run.Summary) {
		t.Errorf("summary %+v, recorded %+v", s.Summary(), rec.Run.Summary)
	}
	want := BuildReadouts(rec.Run.Summary, rec.Run.FounderPacking, 160, &rec.Observation, s.size)
	if got := s.Readouts(); got != want {
		t.Errorf("readouts differ from the recorded run:\n got %+v\nwant %+v", got, want)
	}

	// A rejected run leaves the previous one on display.
	bad := rec.Params
	bad.Ions = 2
	if err := s.RunReference(bad, rec.Instrument); err == nil || err.Error() != "ions must be a number from 0 to 1" {
		t.Errorf("RunReference with ions 2: %v", err)
	}
	offTable := rec.Instrument
	offTable.Temperature = 99
	if err := s.RunReference(rec.Params, offTable); err == nil {
		t.Error("a temperature outside the size table was accepted")
	}
	if s.Params() != rec.Params || s.Head() != chamber.Steps {
		t.Error("a rejected run replaced the run on display")
	}
}

func TestLiveRunFollowsTheReferenceUntilChanged(t *testing.T) {
	p, in := chamber.DefaultParams(), observe.DefaultInstrument()
	reference, err := chamber.Run(p)
	if err != nil {
		t.Fatal(err)
	}
	s := liveSession(t, 12)
	if s.Mode() != ModeLive || s.Head() != 12 || s.Step() != 12 || s.Exploratory() {
		t.Fatalf("mode %v, head %d, step %d", s.Mode(), s.Head(), s.Step())
	}
	if !reflect.DeepEqual(s.Frames(), reference.Frames[:13]) {
		t.Error("an unchanged live run differs from the reference run")
	}
	if obs := s.Observation(); obs == nil || len(obs.Frames) != 13 || obs.Conditions != in {
		t.Errorf("observation of the partial run: %+v", obs)
	}
	if got := s.Readouts().Sample; !strings.Contains(got, "At step 12:") {
		t.Errorf("sample line of a partial run = %q", got)
	}

	// Scrubbing back and playing forward again replays recorded frames.
	s.SetStep(5)
	if moved, _ := s.Advance(); !moved || s.Step() != 6 || s.Head() != 12 {
		t.Errorf("after scrubbing back: step %d, head %d", s.Step(), s.Head())
	}
}

func TestLiveChanges(t *testing.T) {
	s := liveSession(t, 10)
	base := s.Conditions()
	if base != (chamber.Conditions{Ions: 0.75, Shear: 0.65, Exchange: 0.65, Feedback: 0.85}) {
		t.Fatalf("base conditions %+v", base)
	}

	// A change at the head is recorded at that step and applies from the next.
	first := base
	first.Shear = 1
	if err := s.ApplyConditions(first); err != nil {
		t.Fatal(err)
	}
	if got, want := s.Schedule(), []chamber.ScheduleEntry{{Step: 10, Conditions: first}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("schedule %+v, want %+v", got, want)
	}
	if !s.Exploratory() || s.Head() != 10 || s.Frame().Shear != 0.65 {
		t.Errorf("after a change at the head: head %d, shear at step 10 %v", s.Head(), s.Frame().Shear)
	}
	s.Advance()
	if s.Frame().Shear != 1 {
		t.Errorf("shear at step 11 = %v, want 1", s.Frame().Shear)
	}

	// Several changes at one step leave one entry with the last values.
	second := first
	second.Ions = 0.5
	third := second
	third.Ions = 0.3
	for _, c := range []chamber.Conditions{second, third} {
		if err := s.ApplyConditions(c); err != nil {
			t.Fatal(err)
		}
	}
	want := []chamber.ScheduleEntry{{Step: 10, Conditions: first}, {Step: 11, Conditions: third}}
	if got := s.Schedule(); !reflect.DeepEqual(got, want) {
		t.Fatalf("schedule %+v, want %+v", got, want)
	}
	// Putting the control back before the next step removes the entry.
	if err := s.ApplyConditions(first); err != nil {
		t.Fatal(err)
	}
	if got := s.Schedule(); !reflect.DeepEqual(got, want[:1]) {
		t.Fatalf("schedule after reverting %+v, want %+v", got, want[:1])
	}
	// The same conditions again change nothing.
	if err := s.ApplyConditions(first); err != nil || len(s.Schedule()) != 1 {
		t.Errorf("a repeated change: %v, schedule %+v", err, s.Schedule())
	}

	// An invalid change is refused with the model's message and leaves the run alone.
	invalid := first
	invalid.Ions = 2
	if err := s.ApplyConditions(invalid); err == nil || err.Error() != "ions must be a number from 0 to 1" {
		t.Errorf("ApplyConditions with ions 2: %v", err)
	}
	if s.Head() != 11 || len(s.Schedule()) != 1 || s.Conditions() != first {
		t.Error("a refused change altered the run")
	}
}

func TestLiveChangeFromAnEarlierStep(t *testing.T) {
	s := liveSession(t, 10)
	early := s.Conditions()
	early.Shear = 1
	if err := s.ApplyConditions(early); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		s.Advance()
	}
	late := early
	late.Exchange = 0.2
	if err := s.ApplyConditions(late); err != nil { // at step 30
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		s.Advance()
	}
	if s.Head() != 40 || len(s.Schedule()) != 2 {
		t.Fatalf("head %d, schedule %+v", s.Head(), s.Schedule())
	}
	before := append([]chamber.Frame(nil), s.Frames()[:21]...)

	// The controls show what was in force at the step on display.
	s.SetStep(5)
	if got := s.Conditions(); got.Shear != 0.65 {
		t.Errorf("conditions at step 5: %+v", got)
	}
	s.SetStep(20)
	if got := s.Conditions(); got != early {
		t.Errorf("conditions at step 20: %+v, want %+v", got, early)
	}

	// A change from step 20 rebuilds the run up to there and drops what came after.
	changed := early
	changed.Ions = 0.2
	if err := s.ApplyConditions(changed); err != nil {
		t.Fatal(err)
	}
	if s.Head() != 20 || s.Step() != 20 {
		t.Fatalf("head %d, step %d after a change from step 20", s.Head(), s.Step())
	}
	want := []chamber.ScheduleEntry{{Step: 10, Conditions: early}, {Step: 20, Conditions: changed}}
	if got := s.Schedule(); !reflect.DeepEqual(got, want) {
		t.Fatalf("schedule %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(s.Frames(), before) {
		t.Error("the rebuilt run differs from the original up to step 20")
	}
	s.Advance()
	if s.Head() != 21 || s.Frame().Ions != 0.2 || s.Frame().Shear != 1 {
		t.Errorf("step 21 after the change: head %d, ions %v, shear %v", s.Head(), s.Frame().Ions, s.Frame().Shear)
	}

	// The same run comes back from its inputs and schedule.
	replay := NewSession()
	if err := replay.ReplayLive(s.Params(), s.Instrument(), s.Schedule(), 21); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replay.Frames(), s.Frames()) || !reflect.DeepEqual(replay.Schedule(), s.Schedule()) {
		t.Error("replaying the schedule does not reproduce the live run")
	}
}

func TestLiveRunReachesTheEnd(t *testing.T) {
	s := liveSession(t, chamber.Steps)
	if s.Head() != chamber.Steps || s.CanAdvance() {
		t.Fatalf("head %d, can advance %v", s.Head(), s.CanAdvance())
	}
	if moved, err := s.Advance(); moved || err != nil {
		t.Errorf("Advance past the end: %v, %v", moved, err)
	}
	reference, _ := chamber.Run(chamber.DefaultParams())
	if !reflect.DeepEqual(s.Summary(), reference.Summary) {
		t.Errorf("summary of a full unchanged live run %+v, reference %+v", s.Summary(), reference.Summary)
	}
}

func TestConditionsAt(t *testing.T) {
	p := chamber.DefaultParams()
	base := chamber.Conditions{Ions: 0.75, Shear: 0.65, Exchange: 0.65, Feedback: 0.85}
	a := chamber.Conditions{Ions: 0.1, Shear: 0.2, Exchange: 0.3, Feedback: 0.4}
	b := chamber.Conditions{Ions: 0.9, Shear: 0.8, Exchange: 0.7, Feedback: 0.6}
	schedule := []chamber.ScheduleEntry{{Step: 10, Conditions: a}, {Step: 40, Conditions: b}}
	for step, want := range map[int]chamber.Conditions{0: base, 9: base, 10: a, 39: a, 40: b, 160: b} {
		if got := ConditionsAt(p, schedule, step); got != want {
			t.Errorf("ConditionsAt(%d) = %+v, want %+v", step, got, want)
		}
	}
	if got := ScheduleBefore(schedule, 40); len(got) != 1 || got[0].Step != 10 {
		t.Errorf("ScheduleBefore(40) = %+v", got)
	}
	if got := ScheduleBefore(schedule, 10); got != nil {
		t.Errorf("ScheduleBefore(10) = %+v", got)
	}
}

func TestExports(t *testing.T) {
	dir := t.TempDir()
	s := liveSession(t, 20)
	changed := s.Conditions()
	changed.Shear = 1
	if err := s.ApplyConditions(changed); err != nil {
		t.Fatal(err)
	}
	s.Advance()

	path, err := s.ExportRun(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "microgel-chamber-seed-7.json" || filepath.Dir(path) != dir {
		t.Errorf("run exported to %q", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(string(raw), "\n\t") {
		t.Error("the run export is not compact JSON")
	}
	var doc export.Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Frames) != 22 || doc.Inputs != s.Params() || !reflect.DeepEqual(doc.Schedule, s.Schedule()) || len(doc.Schedule) != 1 {
		t.Errorf("run export: %d frames, inputs %+v, schedule %+v", len(doc.Frames), doc.Inputs, doc.Schedule)
	}

	// The export loads again as a recorded run, with its schedule and marker.
	again := recorded(t, path)
	if again.Head() != 21 || !again.Exploratory() || again.Instrument() != s.Instrument() {
		t.Errorf("reloaded export: head %d, exploratory %v", again.Head(), again.Exploratory())
	}
	if !reflect.DeepEqual(again.Frames(), s.Frames()) {
		t.Error("the reloaded export differs from the run")
	}

	path, err = s.ExportCamera(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "camera-detections.json" {
		t.Errorf("detections exported to %q", path)
	}
	raw, _ = os.ReadFile(path)
	if !strings.HasPrefix(string(raw), `{"field_um":[80,50],"cadence":4,"diameter_floor_um":1,"frames":[{"step":0,"spots":[]}`) {
		t.Errorf("camera export starts with %.120s", raw)
	}

	// A reference run has no schedule key at all.
	ref := NewSession()
	if err := ref.RunReference(chamber.DefaultParams(), observe.DefaultInstrument()); err != nil {
		t.Fatal(err)
	}
	path, err = ref.ExportRun(filepath.Join(dir, "nested", "folder"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(path)
	if strings.Contains(string(raw), `"schedule"`) {
		t.Error("a reference run exports a schedule")
	}
}

func TestCameraDetections(t *testing.T) {
	rec, err := LoadRecording("default-seed7")
	if err != nil {
		t.Fatal(err)
	}
	out := CameraDetections(rec.Observation)
	if len(out.Frames) != rec.Observation.Exposures || out.Cadence != 4 || out.DiameterFloorUM != 1 || out.FieldUM != [2]float64{80, 50} {
		t.Fatalf("%d frames for %d exposures, %+v", len(out.Frames), rec.Observation.Exposures, out)
	}
	total := 0
	for i, f := range out.Frames {
		if f.Step != 4*i || f.Spots == nil {
			t.Fatalf("frame %d: step %d, spots %v", i, f.Step, f.Spots)
		}
		total += len(f.Spots)
	}
	if total != rec.Observation.Resolved {
		t.Errorf("%d spots exported, %d resolved", total, rec.Observation.Resolved)
	}
	// An observation without exposures still has a frames list, not null.
	raw, _ := json.Marshal(CameraDetections(observe.Observation{}))
	if !strings.Contains(string(raw), `"frames":[]`) {
		t.Errorf("empty detections marshal as %s", raw)
	}
}
