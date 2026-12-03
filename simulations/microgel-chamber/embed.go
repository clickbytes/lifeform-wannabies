// Package microgel embeds the reference data and Python sources that the
// native chamber is checked against. The Python files stay the reference
// implementation. Embedding them lets a native export state exactly which
// reference revision the binary was built beside.
package microgel

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
)

// ChenSizeTSV is the digitised size table used by the camera scale.
//
//go:embed chen-size.tsv
var ChenSizeTSV []byte

// AccuracyJSON is the saved accuracy report. The export reads its held-out size error.
//
//go:embed accuracy.json
var AccuracyJSON []byte

//go:embed model.py
var modelPy []byte

//go:embed observation.py
var observationPy []byte

// SourceSHA256 returns the SHA-256 of each embedded reference file, keyed by
// file name. The keys match source_sha256 in the Python app's export.
func SourceSHA256() map[string]string {
	sum := func(b []byte) string {
		h := sha256.Sum256(b)
		return hex.EncodeToString(h[:])
	}
	return map[string]string{
		"model.py":       sum(modelPy),
		"observation.py": sum(observationPy),
		"chen-size.tsv":  sum(ChenSizeTSV),
		"accuracy.json":  sum(AccuracyJSON),
	}
}
