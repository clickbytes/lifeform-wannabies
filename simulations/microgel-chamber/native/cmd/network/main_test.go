package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/netui/scene"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/network"
)

func TestDefaults(t *testing.T) {
	c, err := parse(nil, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	o := c.options
	if o.Params.Seed != 900 || o.Width != 1360 || o.Height != 860 || o.Speed != 1 || o.Mode != scene.ModeOrigin {
		t.Errorf("%+v", o)
	}
}

func TestFlags(t *testing.T) {
	c, err := parse(strings.Fields("--seed 901 --color age --select 4 --seconds 12 --tension --ions 0.2 --shear 3 --feedback 0.35 --cooperativity 8 --blobs 500 --valence 3 --svg out.svg --width 800"), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	o := c.options
	if o.Params.Seed != 901 || o.Mode != scene.ModeAge || !o.HasSelect || o.Select != 4 || o.Seconds != 12 || !o.ShowTension ||
		o.Params.Ions != 0.2 || o.Params.ShearRate != 3 || o.Params.Feedback != 0.35 || o.Params.Cooperativity != 8 ||
		o.Params.Blobs != 500 || o.Params.Valence != 3 || c.svg != "out.svg" || o.Width != 800 {
		t.Errorf("%+v", o)
	}
}

func TestBadFlags(t *testing.T) {
	for _, args := range []string{"--color red", "--speed 100", "--width 500", "--seconds -1", "--svg a.svg --screenshot b.png", "--synthetic --snapshot x.json", "stray", "--bench-frames -2", "--nonsense"} {
		if _, err := parse(strings.Fields(args), io.Discard); err == nil {
			t.Errorf("%q should be refused", args)
		}
	}
	if netui.MinWidth != 1100 {
		t.Error("minimum size")
	}
}

func TestReadSnapshot(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	os.WriteFile(good, []byte(`{"time_s":5,"width_um":80,"height_um":50,"blobs":[{"x":1,"y":2,"origin":-1,"joined":-1},{"x":2,"y":2,"origin":0,"joined":1}],"bonds":[{"a":0,"b":1,"tension_pn":0.1}]}`), 0o644)
	s, err := readSnapshot(good)
	if err != nil || len(s.Blobs) != 2 || s.Time != 5 {
		t.Fatalf("%+v %v", s, err)
	}
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte(`{"width_um":80,"height_um":50,"blobs":[],"bonds":[{"a":0,"b":3}]}`), 0o644)
	if _, err := readSnapshot(bad); err == nil {
		t.Error("a bond to a missing blob should be refused")
	}
	empty := filepath.Join(dir, "empty.json")
	os.WriteFile(empty, []byte(`{}`), 0o644)
	if _, err := readSnapshot(empty); err == nil {
		t.Error("a file without a field is not a snapshot")
	}
	if _, err := readSnapshot(filepath.Join(dir, "none.json")); err == nil {
		t.Error("missing file")
	}
}

func TestLiteralFamiliesFlag(t *testing.T) {
	c, err := parse(nil, io.Discard)
	if err != nil || c.options.LiteralFamilies {
		t.Errorf("default: %v %v", c.options.LiteralFamilies, err)
	}
	c, err = parse([]string{"--literal-families"}, io.Discard)
	if err != nil || !c.options.LiteralFamilies {
		t.Errorf("flag: %v %v", c.options.LiteralFamilies, err)
	}
	d := network.DefaultParams()
	if c.options.Params.Blobs != d.Blobs || c.options.Params.Dt != d.Dt {
		t.Error("the window must start from the engine defaults")
	}
}
