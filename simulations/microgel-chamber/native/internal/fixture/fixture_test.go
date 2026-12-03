package fixture

import "testing"

func TestFixturesDecode(t *testing.T) {
	m, err := LoadManifest()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range m.FullCases {
		c, err := Load(name)
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Run.Frames) != 161 || len(c.Observation.Frames) != 161 {
			t.Fatalf("%s: %d run frames, %d observation frames", name, len(c.Run.Frames), len(c.Observation.Frames))
		}
	}
	rows, err := LoadRNG()
	if err != nil || len(rows) == 0 {
		t.Fatalf("rng vectors: %v", err)
	}
}
