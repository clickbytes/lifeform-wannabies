package observe_test

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/internal/fixture"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

const tolerance = 1e-9

// tally collects how far the Go floats are from the Python ones.
type tally struct {
	t         *testing.T
	values    int
	different int
	worst     float64
	where     string
}

func (c *tally) float(where string, got, want float64) {
	c.values++
	if math.Float64bits(got) == math.Float64bits(want) {
		return
	}
	c.different++
	deviation := math.Abs(got - want)
	if deviation > c.worst || math.IsNaN(deviation) {
		c.worst, c.where = deviation, where
	}
	if !(deviation <= tolerance) {
		c.t.Errorf("%s: got %v, Python %v", where, got, want)
	}
}

func (c *tally) pointer(where string, got, want *float64) {
	if (got == nil) != (want == nil) {
		c.t.Errorf("%s: got nil %t, Python None %t", where, got == nil, want == nil)
		return
	}
	if got != nil {
		c.float(where, *got, *want)
	}
}

func (c *tally) readout(where string, got, want observe.Readout) {
	if got.Counts != want.Counts {
		c.t.Errorf("%s counts: got %v, Python %v", where, got.Counts, want.Counts)
	}
	c.pointer(where+" bulk", got.Bulk, want.Bulk)
	c.pointer(where+" ordinary", got.Ordinary, want.Ordinary)
	c.pointer(where+" core", got.Core, want.Core)
	c.pointer(where+" fresh", got.Fresh, want.Fresh)
	c.pointer(where+" fresh_water", got.FreshWater, want.FreshWater)
	c.pointer(where+" fresh_excess", got.FreshExcess, want.FreshExcess)
	c.pointer(where+" over_core", got.OverCore, want.OverCore)
}

func (c *tally) observation(name string, got, want observe.Observation) {
	t := c.t
	c.float(name+" reference_um", got.ReferenceUM, want.ReferenceUM)
	for i := range got.FieldUM {
		c.float(name+" field_um", got.FieldUM[i], want.FieldUM[i])
	}
	ints := []struct {
		field     string
		got, want int
	}{
		{"possible", got.Possible, want.Possible},
		{"resolved", got.Resolved, want.Resolved},
		{"exposures", got.Exposures, want.Exposures},
		{"splits", got.Splits, want.Splits},
		{"bracketed", got.Bracketed, want.Bracketed},
		{"cadence", got.Conditions.Cadence, want.Conditions.Cadence},
		{"frames", len(got.Frames), len(want.Frames)},
	}
	for _, v := range ints {
		if v.got != v.want {
			t.Errorf("%s %s: got %d, Python %d", name, v.field, v.got, v.want)
		}
	}
	c.float(name+" temperature", got.Conditions.Temperature, want.Conditions.Temperature)
	c.float(name+" ph", got.Conditions.PH, want.Conditions.PH)
	c.float(name+" diameter_floor", got.Conditions.DiameterFloor, want.Conditions.DiameterFloor)
	c.float(name+" core_weight", got.Conditions.CoreWeight, want.Conditions.CoreWeight)
	if got.SizeCheck != nil {
		t.Errorf("%s: Observe attached a size check", name)
	}
	if len(got.Frames) != len(want.Frames) {
		return
	}
	for i := range got.Frames {
		g, w := got.Frames[i], want.Frames[i]
		where := fmt.Sprintf("%s frame %d", name, i)
		c.readout(where, g.Readout, w.Readout)
		if (g.Spots == nil) != (w.Spots == nil) {
			t.Errorf("%s spots: got nil %t, Python None %t", where, g.Spots == nil, w.Spots == nil)
			continue
		}
		if len(g.Spots) != len(w.Spots) {
			t.Errorf("%s spots: got %d, Python %d", where, len(g.Spots), len(w.Spots))
			continue
		}
		for j := range g.Spots {
			spot := fmt.Sprintf("%s spot %d", where, j)
			c.float(spot+" x_um", g.Spots[j].XUM, w.Spots[j].XUM)
			c.float(spot+" y_um", g.Spots[j].YUM, w.Spots[j].YUM)
			c.float(spot+" diameter_um", g.Spots[j].DiameterUM, w.Spots[j].DiameterUM)
		}
	}
}

func load(t *testing.T, name string) fixture.Case {
	t.Helper()
	c, err := fixture.Load(name)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestObserveMatchesPythonFixtures(t *testing.T) {
	manifest, err := fixture.LoadManifest()
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.FullCases) == 0 {
		t.Fatal("manifest lists no full cases")
	}
	total := tally{t: t}
	for _, name := range manifest.FullCases {
		c := load(t, name)
		got, err := observe.Observe(c.Run, c.Instrument)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		one := tally{t: t}
		one.observation(name, got, c.Observation)
		t.Logf("%s: %d floats, %d not bit-identical, largest deviation %g %s",
			name, one.values, one.different, one.worst, one.where)
		total.values += one.values
		total.different += one.different
		if one.worst > total.worst {
			total.worst, total.where = one.worst, one.where
		}
	}
	t.Logf("all cases: %d floats, %d not bit-identical, largest deviation %g %s",
		total.values, total.different, total.worst, total.where)
}

// A run recorded only up to some step is what live mode observes. Its frames
// must equal the same frames of the full observation, and a split whose later
// exposure is not recorded yet must not count as bracketed.
func TestObservePartialRun(t *testing.T) {
	c := load(t, "sampled-seed2")
	full, err := observe.Observe(c.Run, c.Instrument)
	if err != nil {
		t.Fatal(err)
	}
	cadence := c.Instrument.Cadence
	for _, last := range []int{0, 1, 3, 4, 57, 100, 159, 160} {
		partial := c.Run
		partial.Frames = c.Run.Frames[:last+1]
		partial.Events = nil
		splits, bracketed := 0, 0
		for _, event := range c.Run.Events {
			if event.Step > last {
				continue
			}
			partial.Events = append(partial.Events, event)
			if event.Kind != chamber.Split {
				continue
			}
			splits++
			before := (event.Step - 1) / cadence * cadence
			if before+cadence <= last && isBracketed(c.Run, full, event, before, cadence, c.Instrument) {
				bracketed++
			}
		}
		got, err := observe.Observe(partial, c.Instrument)
		if err != nil {
			t.Fatalf("up to step %d: %v", last, err)
		}
		want := full
		want.Frames = full.Frames[:last+1]
		want.Splits, want.Bracketed = splits, bracketed
		want.Exposures = last/cadence + 1
		want.Possible, want.Resolved = 0, 0
		for i := 0; i <= last; i += cadence {
			want.Possible += len(c.Run.Frames[i].Particles)
			want.Resolved += len(full.Frames[i].Spots)
		}
		exact := tally{t: t}
		exact.observation(fmt.Sprintf("up to step %d", last), got, want)
		if exact.different != 0 {
			t.Errorf("up to step %d: %d floats differ from the full observation", last, exact.different)
		}
	}
}

// isBracketed recomputes one split from the public pieces.
func isBracketed(run chamber.Result, full observe.Observation, event chamber.Event, before, cadence int, in observe.Instrument) bool {
	seen := func(step int) map[int]bool {
		ids := map[int]bool{}
		for _, d := range observe.ResolvedSpots(run.Frames[step].Particles, full.ReferenceUM, in.DiameterFloor) {
			ids[d.ID] = true
		}
		return ids
	}
	if !seen(before)[event.ID] {
		return false
	}
	later := seen(before + cadence)
	for _, child := range event.Children {
		if !later[child] {
			return false
		}
	}
	return true
}

func TestPublishedSizeRangeAndInterpolation(t *testing.T) {
	if n := len(observe.SizeTable()); n != 32 {
		t.Fatalf("size table has %d rows, want 32", n)
	}
	size := func(temperature, ph float64) float64 {
		t.Helper()
		v, err := observe.ReferenceSize(temperature, ph, nil)
		if err != nil {
			t.Fatalf("size(%v, %v): %v", temperature, ph, err)
		}
		return v
	}
	if v := size(30, 7.7); v != 2.8 {
		t.Errorf("size(30, 7.7) = %v, want 2.8", v)
	}
	if v := size(40, 7.3); v != 0.8 {
		t.Errorf("size(40, 7.3) = %v, want 0.8", v)
	}
	// assertAlmostEqual rounds the difference to seven places.
	if v, want := size(31, 7.85), (2.8+6.5+1.8+2.9)/4; !(math.Abs(v-want) < 5e-8) {
		t.Errorf("size(31, 7.85) = %v, want %v", v, want)
	}
	outside := []struct {
		temperature, ph float64
		text            string
	}{
		{21, 8, "value must lie inside [22.0, 40.0]"},
		{41, 8, "value must lie inside [22.0, 40.0]"},
		{30, 7.29, "value must lie inside [7.3, 8.0]"},
		{30, 8.01, "value must lie inside [7.3, 8.0]"},
		{math.NaN(), 8, "value must lie inside [22.0, 40.0]"},
		{30, math.NaN(), "value must lie inside [7.3, 8.0]"},
		{math.Inf(1), 8, "value must lie inside [22.0, 40.0]"},
		{30, math.Inf(-1), "value must lie inside [7.3, 8.0]"},
		// Temperature is bracketed first, so its message wins.
		{21, 9, "value must lie inside [22.0, 40.0]"},
	}
	for _, c := range outside {
		_, err := observe.ReferenceSize(c.temperature, c.ph, nil)
		if err == nil || err.Error() != c.text {
			t.Errorf("size(%v, %v): error %v, want %q", c.temperature, c.ph, err, c.text)
		}
	}
}

func TestSizeTableIsACopyAndCustomTablesWork(t *testing.T) {
	table := observe.SizeTable()
	if v := table[observe.SizeKey{Temperature: 30, PH: 8.0}]; v != 6.5 {
		t.Errorf("table[30, 8.0] = %v, want 6.5", v)
	}
	delete(table, observe.SizeKey{Temperature: 30, PH: 8.0})
	if n := len(observe.SizeTable()); n != 32 {
		t.Errorf("changing the returned table changed the embedded one: %d rows", n)
	}
	// With a node removed, an interpolation that needs it fails and one that does not still works.
	if _, err := observe.ReferenceSize(30, 8.0, table); err == nil {
		t.Error("missing node gave no error")
	}
	if v, err := observe.ReferenceSize(30, 7.7, table); err != nil || v != 2.8 {
		t.Errorf("size(30, 7.7) on the reduced table = %v, %v", v, err)
	}
	small := map[observe.SizeKey]float64{{Temperature: 1, PH: 1}: 2, {Temperature: 3, PH: 1}: 4}
	if v, err := observe.ReferenceSize(2, 1, small); err != nil || v != 3 {
		t.Errorf("two-node table: %v, %v", v, err)
	}
	if _, err := observe.ReferenceSize(2, 1, map[observe.SizeKey]float64{}); err == nil {
		t.Error("empty table gave no error")
	}
}

// Values computed by observation.py's reference_size on Python 3.14.7, as
// IEEE 754 bit patterns: temperature, pH, size.
var pythonSizes = [][3]uint64{
	{0x403f000000000000, 0x401f666666666666, 0x400bfffffffffff8},
	{0x403e000000000000, 0x401ecccccccccccd, 0x4006666666666666},
	{0x4044000000000000, 0x401d333333333333, 0x3fe999999999999a},
	{0x4036000000000000, 0x4020000000000000, 0x4016000000000000},
	{0x4040c00000000000, 0x401d333333333333, 0x3ff599999999999a},
	{0x4038000000000000, 0x401e666666666666, 0x4019cccccccccccd},
	{0x403904449f9f6222, 0x401e11e190f43fb9, 0x401440c9066d7eb1},
	{0x4041924ec6dc7a16, 0x401d924b289dadf0, 0x3ff90df754c7f06a},
	{0x403f1d2b17c850c5, 0x401ebaf42061f815, 0x4001f1f429b071f0},
	{0x40362738bbadaf58, 0x401e871ce90b93a8, 0x40182295c58a9f6c},
	{0x4036a671ddac1738, 0x401e221b30d41734, 0x401823016ca69aad},
	{0x4038b8583fd98e90, 0x401d68dc7518c104, 0x40162dd7fdba1dde},
	{0x4037345d580b2e55, 0x401e2273371bd191, 0x4018c42a0bb65876},
	{0x4040fbc344c21589, 0x401e3d44863971f2, 0x3fffe9e9f4291181},
	{0x403d6b4af6c145a5, 0x401e7022a2562efb, 0x40096b561a1b901b},
	{0x403f9234ce26f935, 0x401e64bc0ce3be2a, 0x4000f4fe62c675d4},
	{0x403ce739e9ba8726, 0x401f1567a9dff4d5, 0x401439cbf77ebe64},
	{0x404020d92b93eb55, 0x401d94326f94f97a, 0x3ffb6ecf9103d6da},
	{0x403e86896a243dcf, 0x401e2d251fd1f489, 0x4002a78bf68f4636},
	{0x403b049b1e84bed8, 0x401e83e2a5772bad, 0x4014c4ae9a5c58c2},
	{0x4043802262ba426e, 0x401e65d6fd1d852f, 0x3ff5e61577b36e43},
	{0x4039f36c0ee2ae0f, 0x401d6b9a9ea2803a, 0x400ca07c586b9190},
	{0x4042b389c22e3d77, 0x401df96202cb41be, 0x3ff67dfc9003d3f4},
	{0x403dba86e64c36fd, 0x401e4577c72944e8, 0x400566fa7f043d98},
}

func TestReferenceSizeBitsMatchPython(t *testing.T) {
	for _, row := range pythonSizes {
		temperature, ph := math.Float64frombits(row[0]), math.Float64frombits(row[1])
		got, err := observe.ReferenceSize(temperature, ph, nil)
		if err != nil {
			t.Errorf("size(%v, %v): %v", temperature, ph, err)
			continue
		}
		if math.Float64bits(got) != row[2] {
			t.Errorf("size(%v, %v) = %v, Python %v", temperature, ph, got, math.Float64frombits(row[2]))
		}
	}
}

// Values computed by observation.py's core_signal on Python 3.14.7: mass,
// core_mass, founder_q, fast_packing, weight, signal.
var pythonCoreSignals = [][6]uint64{
	{0x40301709facf9116, 0x4011e2e6e139e0b8, 0x3fd0cafe83a013ae, 0x3fc3698f9461a6d0, 0x4059000000000000, 0x3fd09d0cb70f5a15},
	{0x402fa281ccc00212, 0x401906250b0c0b9b, 0x3fddd49c62766bd2, 0x3fc77def7af468dc, 0x4059000000000000, 0x3fdd8eeb292ed873},
	{0x4025e68af3849d07, 0x4023788a0e9bcdae, 0x3fe76acbe47a9fae, 0x3fbc50309bb9d090, 0x3ff0000000000000, 0x3fe5363c525d5d46},
	{0x402644a02fb2c7fe, 0x3ffc88bd5a569073, 0x3fe1bcacec494cbd, 0x3fe7077d7fb4ef3c, 0x4059000000000000, 0x3fe2002c179484b9},
	{0x4027333c70cb5391, 0x400704b18c1d38cc, 0x3fe56220b59eadda, 0x3fd5004d58b69f6c, 0x4024000000000000, 0x3fe2da03b681eeca},
	{0x403199f256fccd35, 0x401df3b3403e961e, 0x3fdcf956b96dbfa8, 0x3fe0fa492f9af120, 0x4024000000000000, 0x3fdd91143acfa930},
	{0x40211c15634699a0, 0x3fe21e72ffc65b34, 0x3fe39c39db570e2c, 0x3fec532741aca977, 0x4059000000000000, 0x3fe4b010b15143ad},
	{0x4024d226e27d6e7c, 0x3ff36718edc9933e, 0x3fd227a90f344010, 0x3fd0e5c21138055e, 0x4024000000000000, 0x3fd19cd0ddfcbf85},
}

func TestCoreSignalBitsMatchPython(t *testing.T) {
	for i, row := range pythonCoreSignals {
		p := chamber.Particle{
			Mass:        math.Float64frombits(row[0]),
			CoreMass:    math.Float64frombits(row[1]),
			FounderQ:    math.Float64frombits(row[2]),
			FastPacking: math.Float64frombits(row[3]),
		}
		got := observe.CoreSignal(p, math.Float64frombits(row[4]))
		if math.Float64bits(got) != row[5] {
			t.Errorf("row %d: got %v, Python %v", i, got, math.Float64frombits(row[5]))
		}
	}
}

// Values of 0.5 * size * (mass / 8.0) ** (1 / 3) on Python 3.14.7: size, mass,
// radius. Go's math.Pow and the C library's pow are separate implementations,
// so this reports a last-place difference instead of failing on it.
var pythonRadii = [][3]uint64{
	{0x3ffcd2bb99e48465, 0x4031b0f7ddd28274, 0x3ff2c6a3bf029574},
	{0x3ff2dba81f66313e, 0x3ff08d20daefb358, 0x3fd3127a4d65442b},
	{0x400a28ceb216fb68, 0x403e75a40d66d07a, 0x40046c8fcc6f6497},
	{0x400f96b024b62064, 0x40391ef92d59aae1, 0x400720ecfd5037bc},
	{0x4014c874a86d2e79, 0x4019d5d4798aa9cd, 0x40035a2876c680f5},
	{0x401af473948dfeb7, 0x401efa03cbe803db, 0x400aaa17c5d795ed},
	{0x400e8b2b8182deea, 0x4031b47eac5ea0d4, 0x4003e6debb956499},
	{0x4015535ad79170b0, 0x402425b3bc371b61, 0x4007074fbfd5e719},
	{0x4001a5227baf247e, 0x4034d958a777cc35, 0x3ff8483ef2312079},
	{0x4011a817a41f9a09, 0x3ffb58b2f52717c1, 0x3ff51c5225cf4e5f},
	{0x400d6d106d0409be, 0x4025f888fa495eb2, 0x40005a7eb0907fcf},
	{0x4002fd90ffd8104e, 0x403c80a824b3aec5, 0x3ffd01308651bd9c},
}

func TestSpotRadiusMatchesPython(t *testing.T) {
	different := 0
	for i, row := range pythonRadii {
		size, mass, radius := math.Float64frombits(row[0]), math.Float64frombits(row[1]), math.Float64frombits(row[2])
		spots := observe.ResolvedSpots([]chamber.Particle{{ID: 1, X: 0.5, Y: 0.5, Mass: mass}}, size, 0)
		if len(spots) != 1 {
			t.Fatalf("row %d: %d spots", i, len(spots))
		}
		// Doubling is exact, so the diameter carries the radius unchanged.
		got := spots[0].DiameterUM / 2
		if got != radius {
			different++
			if !(math.Abs(got-radius) <= tolerance) {
				t.Errorf("row %d: radius %v, Python %v", i, got, radius)
			}
		}
	}
	t.Logf("%d of %d radii not bit-identical", different, len(pythonRadii))
}

func TestCameraFloorOverlapEdgesAndAnonymousExposures(t *testing.T) {
	particle := func(id int, x float64) chamber.Particle {
		return chamber.Particle{ID: id, X: x, Y: 0.5, Mass: 8.0}
	}
	one := observe.ResolvedSpots([]chamber.Particle{particle(1, 0.5)}, 2, 2)
	if len(one) != 1 || one[0] != (observe.Detection{ID: 1, XUM: 40, YUM: 25, DiameterUM: 2}) {
		t.Errorf("a 2 µm disk at the 2 µm floor: %+v", one)
	}
	empty := []struct {
		name      string
		particles []chamber.Particle
		floor     float64
	}{
		{"below the floor", []chamber.Particle{particle(1, 0.5)}, 2.1},
		{"cut by the edge", []chamber.Particle{particle(1, 0.001)}, 1},
		{"overlapping pair", []chamber.Particle{particle(1, 0.5), particle(2, 0.51)}, 1},
	}
	for _, c := range empty {
		if spots := observe.ResolvedSpots(c.particles, 2, c.floor); len(spots) != 0 {
			t.Errorf("%s: %+v", c.name, spots)
		}
	}
	// Detections keep particle order and true IDs.
	apart := observe.ResolvedSpots([]chamber.Particle{particle(7, 0.8), particle(3, 0.2)}, 2, 1)
	if len(apart) != 2 || apart[0].ID != 7 || apart[1].ID != 3 {
		t.Errorf("separate disks: %+v", apart)
	}

	c := load(t, "sampled-seed2")
	if c.Instrument.PH != 7.7 || c.Instrument.Cadence != 4 {
		t.Fatalf("fixture instrument changed: %+v", c.Instrument)
	}
	a, err := observe.Observe(c.Run, c.Instrument)
	if err != nil {
		t.Fatal(err)
	}
	every := c.Instrument
	every.Cadence = 1
	b, err := observe.Observe(c.Run, every)
	if err != nil {
		t.Fatal(err)
	}
	if a.Splits != 22 {
		t.Errorf("splits = %d, want 22", a.Splits)
	}
	if a.Bracketed != 1 || b.Bracketed != 3 {
		t.Errorf("bracketed = (%d, %d), want (1, 3)", a.Bracketed, b.Bracketed)
	}
	if a.Frames[1].Spots != nil {
		t.Errorf("frame 1 spots = %v, want nil", a.Frames[1].Spots)
	}
	if a.Frames[0].Spots == nil || len(a.Frames[0].Spots) != 0 {
		t.Errorf("frame 0 spots = %#v, want an empty non-nil slice", a.Frames[0].Spots)
	}
	if a.Exposures != 41 || b.Exposures != 161 {
		t.Errorf("exposures = (%d, %d), want (41, 161)", a.Exposures, b.Exposures)
	}
	same := tally{t: t}
	for i := 0; i <= 160; i++ {
		if i%4 != 0 {
			if a.Frames[i].Spots != nil {
				t.Errorf("frame %d: spots between exposures", i)
			}
			continue
		}
		where := fmt.Sprintf("frame %d", i)
		if a.Frames[i].Spots == nil || len(a.Frames[i].Spots) != len(b.Frames[i].Spots) {
			t.Errorf("%s: %d spots at cadence 4, %d at cadence 1", where, len(a.Frames[i].Spots), len(b.Frames[i].Spots))
			continue
		}
		for j, s := range a.Frames[i].Spots {
			same.float(where+" x_um", s.XUM, b.Frames[i].Spots[j].XUM)
			same.float(where+" y_um", s.YUM, b.Frames[i].Spots[j].YUM)
			same.float(where+" diameter_um", s.DiameterUM, b.Frames[i].Spots[j].DiameterUM)
			if j > 0 {
				prev := a.Frames[i].Spots[j-1]
				if prev.XUM > s.XUM || (prev.XUM == s.XUM && prev.YUM > s.YUM) {
					t.Errorf("%s: spots not sorted by (x_um, y_um)", where)
				}
			}
		}
		same.readout(where, a.Frames[i].Readout, b.Frames[i].Readout)
	}
	same.readout("final frame", a.Frames[160].Readout, b.Frames[160].Readout)
	if same.different != 0 {
		t.Errorf("%d floats differ between cadence 4 and cadence 1", same.different)
	}
}

func TestOldCoreSeparatesKnownPassiveCounterexample(t *testing.T) {
	c := load(t, "sampled-seed26-passive")
	particles := c.Run.Frames[len(c.Run.Frames)-1].Particles
	heavy := observe.CompareWorlds(particles, c.Run.FounderPacking, 100)
	if heavy.Core == nil || heavy.Ordinary == nil || heavy.FreshExcess == nil {
		t.Fatalf("weight 100 readout is incomplete: %+v", heavy)
	}
	if d := *heavy.Core - *heavy.Ordinary; !(d > 0.20) {
		t.Errorf("core - ordinary = %v, want above 0.20", d)
	}
	if !(math.Abs(*heavy.FreshExcess) < 5e-8) {
		t.Errorf("fresh_excess = %v, want 0", *heavy.FreshExcess)
	}
	light := observe.CompareWorlds(particles, c.Run.FounderPacking, 10)
	if light.Core == nil || !(*light.Core < 0.2) {
		t.Errorf("weight 10 core = %v, want below 0.2", light.Core)
	}
}

func TestCompareWorldsEligibilityAndMissingValues(t *testing.T) {
	founder := func(v float64) *float64 { return &v }
	descendant := func(family int, packing float64) chamber.Particle {
		return chamber.Particle{
			Family: family, Generation: 2, Mass: 10, Tracer: 1, CoreMass: 0.25, FastFounder: 0.75,
			Packing: packing, Passive: packing / 2, FastPacking: 0.5, FounderQ: 0.5,
			Incoming: packing, Water: packing, FreshMass: 1,
		}
	}
	young := descendant(0, 0.9)
	young.Generation = 1
	traced := descendant(1, 0.9)
	traced.Tracer = 1.0000001
	old := descendant(1, 0.9)
	old.CoreMass = 0.2500001
	other := descendant(2, 0.9)
	particles := []chamber.Particle{descendant(0, 0.7), descendant(0, 0.5), descendant(1, 0.2), young, traced, old, other}
	founders := [2]*float64{founder(0.8), founder(0.2)}

	full := observe.CompareWorlds(particles, founders, 10)
	if full.Counts != [2]int{2, 1} {
		t.Fatalf("counts = %v, want [2 1]", full.Counts)
	}
	for name, v := range map[string]*float64{
		"bulk": full.Bulk, "ordinary": full.Ordinary, "core": full.Core, "over_core": full.OverCore,
		"fresh": full.Fresh, "fresh_water": full.FreshWater, "fresh_excess": full.FreshExcess,
	} {
		if v == nil {
			t.Errorf("%s is nil", name)
		}
	}
	if full.Bulk != nil && !(math.Abs(*full.Bulk-0.4) < 1e-12) {
		t.Errorf("bulk = %v, want 0.4", *full.Bulk)
	}
	// Signs follow founder order.
	reversed := observe.CompareWorlds(particles, [2]*float64{founder(0.2), founder(0.8)}, 10)
	if reversed.Bulk == nil || *reversed.Bulk != -*full.Bulk {
		t.Errorf("reversed founders: bulk %v, want %v", reversed.Bulk, -*full.Bulk)
	}

	countsOnly := map[string]observe.Readout{
		"equal founders":   observe.CompareWorlds(particles, [2]*float64{founder(0.5), founder(0.5)}, 10),
		"missing founders": observe.CompareWorlds(particles, [2]*float64{}, 10),
		"one founder":      observe.CompareWorlds(particles, [2]*float64{founder(0.8), nil}, 10),
		"one empty family": observe.CompareWorlds(particles[:2], founders, 10),
	}
	for name, r := range countsOnly {
		if r.Bulk != nil || r.Ordinary != nil || r.Core != nil || r.OverCore != nil ||
			r.Fresh != nil || r.FreshWater != nil || r.FreshExcess != nil {
			t.Errorf("%s: values filled: %+v", name, r)
		}
	}
	if r := countsOnly["equal founders"]; r.Counts != [2]int{2, 1} {
		t.Errorf("equal founders: counts %v", r.Counts)
	}
	if r := countsOnly["one empty family"]; r.Counts != [2]int{2, 0} {
		t.Errorf("one empty family: counts %v", r.Counts)
	}

	// One eligible particle without fresh material withholds only the fresh fields.
	particles[1].FreshMass = 0
	stale := observe.CompareWorlds(particles, founders, 10)
	if stale.Bulk == nil || stale.Core == nil || stale.OverCore == nil {
		t.Errorf("without fresh material: %+v", stale)
	}
	if stale.Fresh != nil || stale.FreshWater != nil || stale.FreshExcess != nil {
		t.Errorf("fresh fields filled without fresh material: %+v", stale)
	}
}

func TestObserveRejectsInvalidSettings(t *testing.T) {
	const settings = "diameter floor must be 0.1–10 µm and core weight must be 1–100"
	const cadence = "camera cadence must be an integer from 1 to 40"
	change := func(edit func(*observe.Instrument)) observe.Instrument {
		in := observe.DefaultInstrument()
		edit(&in)
		return in
	}
	run := chamber.Result{Frames: []chamber.Frame{}, Events: []chamber.Event{}}
	cases := []struct {
		name string
		in   observe.Instrument
		text string
	}{
		{"floor below", change(func(in *observe.Instrument) { in.DiameterFloor = 0.09 }), settings},
		{"floor above", change(func(in *observe.Instrument) { in.DiameterFloor = 10.01 }), settings},
		{"floor NaN", change(func(in *observe.Instrument) { in.DiameterFloor = math.NaN() }), settings},
		{"floor +Inf", change(func(in *observe.Instrument) { in.DiameterFloor = math.Inf(1) }), settings},
		{"floor -Inf", change(func(in *observe.Instrument) { in.DiameterFloor = math.Inf(-1) }), settings},
		{"weight below", change(func(in *observe.Instrument) { in.CoreWeight = 0.99 }), settings},
		{"weight above", change(func(in *observe.Instrument) { in.CoreWeight = 100.5 }), settings},
		{"weight NaN", change(func(in *observe.Instrument) { in.CoreWeight = math.NaN() }), settings},
		{"weight +Inf", change(func(in *observe.Instrument) { in.CoreWeight = math.Inf(1) }), settings},
		{"weight -Inf", change(func(in *observe.Instrument) { in.CoreWeight = math.Inf(-1) }), settings},
		{"cadence 0", change(func(in *observe.Instrument) { in.Cadence = 0 }), cadence},
		{"cadence negative", change(func(in *observe.Instrument) { in.Cadence = -4 }), cadence},
		{"cadence 41", change(func(in *observe.Instrument) { in.Cadence = 41 }), cadence},
		// The optical settings are checked before the cadence, and both before the size table.
		{"weight and cadence", change(func(in *observe.Instrument) { in.CoreWeight, in.Cadence = 0, 0 }), settings},
		{"cadence and temperature", change(func(in *observe.Instrument) { in.Cadence, in.Temperature = 0, 21 }), cadence},
		{"temperature", change(func(in *observe.Instrument) { in.Temperature = 21 }), "value must lie inside [22.0, 40.0]"},
		{"temperature NaN", change(func(in *observe.Instrument) { in.Temperature = math.NaN() }), "value must lie inside [22.0, 40.0]"},
		{"ph", change(func(in *observe.Instrument) { in.PH = 8.01 }), "value must lie inside [7.3, 8.0]"},
		{"ph Inf", change(func(in *observe.Instrument) { in.PH = math.Inf(1) }), "value must lie inside [7.3, 8.0]"},
	}
	for _, c := range cases {
		_, err := observe.Observe(run, c.in)
		if err == nil || err.Error() != c.text {
			t.Errorf("%s: error %v, want %q", c.name, err, c.text)
		}
	}
	for _, in := range []observe.Instrument{
		change(func(in *observe.Instrument) { in.DiameterFloor, in.CoreWeight, in.Cadence = 0.1, 1, 1 }),
		change(func(in *observe.Instrument) { in.DiameterFloor, in.CoreWeight, in.Cadence = 10, 100, 40 }),
	} {
		if _, err := observe.Observe(run, in); err != nil {
			t.Errorf("limits %+v rejected: %v", in, err)
		}
	}
}

func TestObservationJSONSpotsNullOrList(t *testing.T) {
	particle := func(id int, x float64) chamber.Particle {
		return chamber.Particle{ID: id, X: x, Y: 0.5, Mass: 8.0}
	}
	run := chamber.Result{
		Frames: []chamber.Frame{
			{Step: 0, Particles: []chamber.Particle{}},
			{Step: 1, Particles: []chamber.Particle{particle(1, 0.5)}},
			{Step: 2, Particles: []chamber.Particle{particle(1, 0.75), particle(2, 0.25)}},
		},
		Events: []chamber.Event{},
	}
	in := observe.DefaultInstrument()
	in.Cadence = 2
	got, err := observe.Observe(run, in)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		ReferenceUM float64                      `json:"reference_um"`
		FieldUM     []float64                    `json:"field_um"`
		Frames      []map[string]json.RawMessage `json:"frames"`
		Possible    int                          `json:"possible"`
		Resolved    int                          `json:"resolved"`
		Exposures   int                          `json:"exposures"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Frames) != 3 {
		t.Fatalf("%d frames in %s", len(doc.Frames), raw)
	}
	if s := string(doc.Frames[0]["spots"]); s != "[]" {
		t.Errorf("empty exposure: spots = %s, want []", s)
	}
	if s := string(doc.Frames[1]["spots"]); s != "null" {
		t.Errorf("between exposures: spots = %s, want null", s)
	}
	// Sorted by x_um, without the particle ID. The reference size at 30 °C and pH 8.0 is 6.5 µm.
	const spots = `[{"x_um":20,"y_um":25,"diameter_um":6.5},{"x_um":60,"y_um":25,"diameter_um":6.5}]`
	if s := string(doc.Frames[2]["spots"]); s != spots {
		t.Errorf("exposure: spots = %s, want %s", s, spots)
	}
	const readout = `{"counts":[0,0],"bulk":null,"ordinary":null,"core":null,"fresh":null,"fresh_water":null,"fresh_excess":null,"over_core":null}`
	if s := string(doc.Frames[0]["readout"]); s != readout {
		t.Errorf("readout = %s, want %s", s, readout)
	}
	if doc.ReferenceUM != 6.5 || len(doc.FieldUM) != 2 || doc.FieldUM[0] != 80 || doc.FieldUM[1] != 50 {
		t.Errorf("reference %v, field %v", doc.ReferenceUM, doc.FieldUM)
	}
	if doc.Possible != 2 || doc.Resolved != 2 || doc.Exposures != 2 {
		t.Errorf("possible %d, resolved %d, exposures %d", doc.Possible, doc.Resolved, doc.Exposures)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatal(err)
	}
	if _, ok := keys["size_check"]; ok {
		t.Error("size_check exported before the export package attached it")
	}

	// A fixture exposure with no resolved spot and a frame between exposures.
	c := load(t, "sampled-seed2")
	observed, err := observe.Observe(c.Run, c.Instrument)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range map[int]string{0: "[]", 1: "null"} {
		frame, err := json.Marshal(observed.Frames[i])
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(frame, &fields); err != nil {
			t.Fatal(err)
		}
		if s := string(fields["spots"]); s != want {
			t.Errorf("fixture frame %d: spots = %s, want %s", i, s, want)
		}
	}

	// A run with no frames still exports a list.
	none, err := observe.Observe(chamber.Result{}, observe.DefaultInstrument())
	if err != nil {
		t.Fatal(err)
	}
	if none.Frames == nil {
		t.Error("frames is nil for an empty run")
	}
}

func TestBracketedSplitsOnHandBuiltRun(t *testing.T) {
	particle := func(id int, x float64) chamber.Particle {
		return chamber.Particle{ID: id, X: x, Y: 0.5, Mass: 8.0}
	}
	frame := func(step int, particles ...chamber.Particle) chamber.Frame {
		if particles == nil {
			particles = []chamber.Particle{}
		}
		return chamber.Frame{Step: step, Particles: particles}
	}
	split := chamber.Event{Step: 3, Kind: chamber.Split, ID: 1, Family: 0, Children: []int{2, 3}}
	in := observe.DefaultInstrument()
	in.Cadence = 2
	frames := []chamber.Frame{
		frame(0, particle(1, 0.5)), frame(1, particle(1, 0.5)), frame(2, particle(1, 0.5)),
		frame(3, particle(2, 0.25), particle(3, 0.75)), frame(4, particle(2, 0.25), particle(3, 0.75)),
	}
	events := []chamber.Event{{Step: 0, Kind: chamber.Assembly, ID: 1}, split, {Step: 4, Kind: chamber.Dissolution, ID: 9}}

	got, err := observe.Observe(chamber.Result{Frames: frames, Events: events}, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Splits != 1 || got.Bracketed != 1 {
		t.Errorf("complete run: splits %d, bracketed %d, want 1 and 1", got.Splits, got.Bracketed)
	}
	// Recorded up to the split step: the exposure after the split is still missing.
	got, err = observe.Observe(chamber.Result{Frames: frames[:4], Events: events[:2]}, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Splits != 1 || got.Bracketed != 0 {
		t.Errorf("partial run: splits %d, bracketed %d, want 1 and 0", got.Splits, got.Bracketed)
	}
	// A split at an exposure step is bracketed by the exposure before it and its own.
	onExposure := split
	onExposure.Step = 4
	late := []chamber.Frame{frames[0], frames[1], frames[2], frame(3, particle(1, 0.5)), frames[4]}
	got, err = observe.Observe(chamber.Result{Frames: late, Events: []chamber.Event{onExposure}}, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bracketed != 1 {
		t.Errorf("split at an exposure step: bracketed %d, want 1", got.Bracketed)
	}
	// One child hidden by the image edge at the later exposure.
	hidden := []chamber.Frame{frames[0], frames[1], frames[2], frames[3], frame(4, particle(2, 0.001), particle(3, 0.75))}
	got, err = observe.Observe(chamber.Result{Frames: hidden, Events: events}, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bracketed != 0 || got.Possible != 4 || got.Resolved != 3 {
		t.Errorf("hidden child: bracketed %d, possible %d, resolved %d", got.Bracketed, got.Possible, got.Resolved)
	}
	// Python raises KeyError when the exposure before a split was never recorded.
	if _, err := observe.Observe(chamber.Result{Frames: frames[3:], Events: events[:2]}, in); err == nil {
		t.Error("a split with no earlier exposure gave no error")
	}
}
