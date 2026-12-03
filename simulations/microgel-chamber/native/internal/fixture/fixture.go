// Package fixture loads the Python reference runs written by
// `python parity.py --write-golden`. Tests that use it must live in an external
// test package (for example chamber_test), because this package imports both
// chamber and observe.
package fixture

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/chamber"
	"github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber/native/observe"
)

// Case is one recorded Python run with the observation Python computed for it.
type Case struct {
	Inputs      chamber.Params      `json:"inputs"`
	Instrument  observe.Instrument  `json:"instrument"`
	Run         chamber.Result      `json:"run"`
	Observation observe.Observation `json:"observation"`
}

// Manifest records which reference files the fixtures were generated from.
type Manifest struct {
	ReferenceSHA256 map[string]string `json:"reference_sha256"`
	Python          string            `json:"python"`
	FullCases       []string          `json:"full_cases"`
}

// RNGVector is a sequence drawn from one random.Random(seed) in this order:
// eight random(), four uniform(0.40, 0.60), four uniform(-0.006, 0.006).
type RNGVector struct {
	Seed       uint64    `json:"seed"`
	Random     []float64 `json:"random"`
	Uniform46  []float64 `json:"uniform_040_060"`
	UniformPos []float64 `json:"uniform_m0006_0006"`
}

// Dir is native/testdata, located from this source file.
func Dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata")
}

// LoadManifest reads manifest.json.
func LoadManifest() (Manifest, error) {
	var m Manifest
	raw, err := os.ReadFile(filepath.Join(Dir(), "manifest.json"))
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(raw, &m)
}

// Load reads one full case by name, for example "default-seed7".
func Load(name string) (Case, error) {
	var c Case
	f, err := os.Open(filepath.Join(Dir(), "full", name+".json.gz"))
	if err != nil {
		return c, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return c, fmt.Errorf("%s: %w", name, err)
	}
	defer zr.Close()
	if err := json.NewDecoder(zr).Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}

// LoadRNG reads the generator vectors.
func LoadRNG() ([]RNGVector, error) {
	var rows []RNGVector
	raw, err := os.ReadFile(filepath.Join(Dir(), "pyrand.json"))
	if err != nil {
		return nil, err
	}
	return rows, json.Unmarshal(raw, &rows)
}
