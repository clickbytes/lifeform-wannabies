// Package observe is the native port of observation.py: the alternative
// old-core readout and a resolution-limited observation of a simulated chamber.
//
// This file is part of the frozen contract. JSON names equal the Python keys.
// Request changes through the coordinator instead of editing this file.
package observe

// FieldUM is the camera field, width by height, in micrometres.
var FieldUM = [2]float64{80.0, 50.0}

// Instrument holds the camera and readout settings. Temperature and PH select
// the size reference and must lie inside the published table. DiameterFloor is
// 0.1–10 µm, Cadence 1–40 steps per exposure, CoreWeight 1–100.
type Instrument struct {
	Temperature   float64 `json:"temperature"`
	PH            float64 `json:"ph"`
	DiameterFloor float64 `json:"diameter_floor"`
	Cadence       int     `json:"cadence"`
	CoreWeight    float64 `json:"core_weight"`
}

// DefaultInstrument returns observation.py's DEFAULTS.
func DefaultInstrument() Instrument {
	return Instrument{Temperature: 30.0, PH: 8.0, DiameterFloor: 1.0, Cadence: 4, CoreWeight: 100.0}
}

// Detection is a resolved disk with its true particle ID. The ID scores
// opportunities and never reaches a blind reader.
type Detection struct {
	ID         int
	XUM        float64
	YUM        float64
	DiameterUM float64
}

// Spot is an anonymous detection as exported.
type Spot struct {
	XUM        float64 `json:"x_um"`
	YUM        float64 `json:"y_um"`
	DiameterUM float64 `json:"diameter_um"`
}

// Readout compares the same eligible descendants under both tracer histories.
// A nil field is Python None.
type Readout struct {
	Counts      [2]int   `json:"counts"`
	Bulk        *float64 `json:"bulk"`
	Ordinary    *float64 `json:"ordinary"`
	Core        *float64 `json:"core"`
	Fresh       *float64 `json:"fresh"`
	FreshWater  *float64 `json:"fresh_water"`
	FreshExcess *float64 `json:"fresh_excess"`
	OverCore    *float64 `json:"over_core"`
}

// Frame is the observation of one step. Spots is nil between exposures (JSON
// null) and a non-nil, possibly empty slice at an exposure (JSON []).
type Frame struct {
	Spots   []Spot  `json:"spots"`
	Readout Readout `json:"readout"`
}

// SizeRow is one held-out row of the size interpolation check in accuracy.json.
type SizeRow struct {
	Temp        float64 `json:"temp"`
	PH          float64 `json:"ph"`
	Measured    float64 `json:"measured"`
	Predicted   float64 `json:"predicted"`
	Error       float64 `json:"error"`
	PooledError float64 `json:"pooled_error"`
}

// SizeCheck is the held-out size error that app.py attaches to an observation.
type SizeCheck struct {
	MAEUM float64 `json:"mae_um"`
	Worst SizeRow `json:"worst"`
}

// Observation is the result of observing a recorded run. SizeCheck is attached
// by the export, as in app.py, and is nil straight out of Observe.
type Observation struct {
	ReferenceUM float64    `json:"reference_um"`
	FieldUM     [2]float64 `json:"field_um"`
	Frames      []Frame    `json:"frames"`
	Possible    int        `json:"possible"`
	Resolved    int        `json:"resolved"`
	Exposures   int        `json:"exposures"`
	Splits      int        `json:"splits"`
	Bracketed   int        `json:"bracketed"`
	Conditions  Instrument `json:"conditions"`
	SizeCheck   *SizeCheck `json:"size_check,omitempty"`
}
