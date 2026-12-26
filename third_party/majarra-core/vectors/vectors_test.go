package vectors

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/AhmedElbedfy/majarra-core/format"
)

const dir = "../testdata/vectors"

func TestAllVectors(t *testing.T) {
	vs, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) < 15 {
		t.Fatalf("only %d vectors", len(vs))
	}
	for _, v := range vs {
		t.Run(v.File+"/"+v.Expect, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, v.File))
			if err != nil {
				t.Fatal(err)
			}
			u, err := v.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			pt, _, err := format.Decrypt(data, u, v.Options())
			if v.Expect == "ok" {
				if err != nil {
					t.Fatalf("want ok, got %v", err)
				}
				sum := sha256.Sum256(pt)
				if hex.EncodeToString(sum[:]) != v.PlaintextSHA256 {
					t.Fatal("plaintext hash mismatch")
				}
				return
			}
			if !errors.Is(err, Errors[v.Expect]) {
				t.Fatalf("want %s, got %v", v.Expect, err)
			}
			if pt != nil {
				t.Fatal("plaintext returned with an error")
			}
		})
	}
}
