// Package vectors loads the shared test vectors in testdata/vectors.
// Najm and Majarra use it in CI to prove they open every sample file the
// same way: good files decrypt to the expected text, damaged ones fail with
// the expected error.
package vectors

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/AhmedElbedfy/majarra-core/format"
)

// Vector is one entry of vectors.json.
type Vector struct {
	File            string `json:"file"`
	Note            string `json:"note"`
	Password        string `json:"password,omitempty"`
	KeyID           string `json:"key_id,omitempty"`
	AppKeyHex       string `json:"app_key_hex,omitempty"`
	ExtraAAD        string `json:"extra_aad,omitempty"`
	Expect          string `json:"expect"` // "ok" or an error name, e.g. "ErrTampered"
	PlaintextSHA256 string `json:"plaintext_sha256,omitempty"`
}

// Errors maps the names used in vectors.json to the format package errors.
var Errors = map[string]error{
	"ErrNotMajarra":         format.ErrNotMajarra,
	"ErrUnsupportedVersion": format.ErrUnsupportedVersion,
	"ErrBadHeader":          format.ErrBadHeader,
	"ErrParamsOutOfBounds":  format.ErrParamsOutOfBounds,
	"ErrTruncated":          format.ErrTruncated,
	"ErrTooLarge":           format.ErrTooLarge,
	"ErrWrongKey":           format.ErrWrongKey,
	"ErrTampered":           format.ErrTampered,
	"ErrNoKey":              format.ErrNoKey,
}

// Load reads vectors.json from dir.
func Load(dir string) ([]Vector, error) {
	// #nosec G304 -- a test helper: dir is the caller's own testdata folder.
	b, err := os.ReadFile(filepath.Join(dir, "vectors.json"))
	if err != nil {
		return nil, err
	}
	var v []Vector
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	for _, x := range v {
		if x.Expect != "ok" && Errors[x.Expect] == nil {
			return nil, fmt.Errorf("vectors: %s: unknown expect %q", x.File, x.Expect)
		}
	}
	return v, nil
}

// Unlock builds the format.Unlock for a vector.
func (v Vector) Unlock() (format.Unlock, error) {
	u := format.Unlock{}
	if v.Password != "" {
		u.Password = []byte(v.Password)
	}
	if v.AppKeyHex != "" {
		k, err := hex.DecodeString(v.AppKeyHex)
		if err != nil {
			return u, err
		}
		id := v.KeyID
		u.AppKeys = func(got string) ([]byte, error) {
			if got != id {
				return nil, fmt.Errorf("unknown key %q", got)
			}
			return k, nil
		}
	}
	return u, nil
}

// Options builds the format.Options for a vector.
func (v Vector) Options() *format.Options {
	return &format.Options{ExtraAAD: []byte(v.ExtraAAD)}
}
