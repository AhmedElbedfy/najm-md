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
		if v.Password == "" {
			continue
		}
		// A Keyring must give exactly the same answers.
		t.Run(v.File+"/keyring/"+v.Expect, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, v.File))
			if err != nil {
				t.Fatal(err)
			}
			k := format.NewKeyring([]byte(v.Password))
			defer k.Close()
			for range 2 { // the second time with the key it remembers
				pt, _, err := k.Decrypt(data, v.Options())
				sum := sha256.Sum256(pt)
				switch {
				case v.Expect == "ok" && (err != nil || hex.EncodeToString(sum[:]) != v.PlaintextSHA256):
					t.Fatalf("want ok, got %v", err)
				case v.Expect != "ok" && (!errors.Is(err, Errors[v.Expect]) || pt != nil):
					t.Fatalf("want %s, got %v", v.Expect, err)
				}
			}
		})
	}
}
