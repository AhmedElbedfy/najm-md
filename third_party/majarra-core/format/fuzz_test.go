package format

import (
	"bytes"
	"testing"

	mc "github.com/AhmedElbedfy/majarra-core/crypto"
)

// FuzzParseHeader checks that any input is rejected or parsed without panics
// and that a parsed header is internally consistent.
func FuzzParseHeader(f *testing.F) {
	k := bytes.Repeat([]byte{1}, mc.KeySize)
	pw, _ := Encrypt([]byte("seed"), Lock{Password: []byte("pw"), Argon2: fast}, nil)
	app, _ := Encrypt([]byte("seed"), Lock{AppKeyID: "seed-key", AppKey: k}, nil)
	f.Add(pw)
	f.Add(app)
	f.Add([]byte("MAJARRA"))
	f.Add([]byte("# plain markdown"))
	f.Fuzz(func(t *testing.T, data []byte) {
		h, err := ParseHeader(data)
		if err != nil {
			return
		}
		if h.Size() > len(data) || len(h.WrapNonce) != mc.NonceSize || len(h.ContentNonce) != mc.NonceSize || len(h.WrappedKey) != mc.KeySize+mc.TagSize {
			t.Fatalf("inconsistent header %+v for %d bytes", h, len(data))
		}
		if h.Source == SourcePassword && h.Argon2.Validate() != nil {
			t.Fatal("out-of-bounds params accepted")
		}
	})
}

// FuzzDecryptAppKey checks Decrypt never panics on arbitrary input.
func FuzzDecryptAppKey(f *testing.F) {
	k := bytes.Repeat([]byte{2}, mc.KeySize)
	seed, _ := Encrypt([]byte("fuzz seed text"), Lock{AppKeyID: "fz", AppKey: k}, nil)
	f.Add(seed)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _, _ = Decrypt(data, Unlock{AppKeys: func(string) ([]byte, error) { return k, nil }}, nil)
	})
}

// FuzzTamper changes a valid file (flip bits at a position, then optionally
// cut or extend it) and checks the result never decrypts.
func FuzzTamper(f *testing.F) {
	k := bytes.Repeat([]byte{3}, mc.KeySize)
	f.Add(uint32(0), byte(1), uint16(0), false)
	f.Add(uint32(40), byte(0x80), uint16(3), true)
	f.Fuzz(func(t *testing.T, pos uint32, mask byte, cut uint16, extend bool) {
		valid, err := Encrypt([]byte("tamper target"), Lock{AppKeyID: "tz", AppKey: k}, nil)
		if err != nil {
			t.Fatal(err)
		}
		c := bytes.Clone(valid)
		changed := false
		if mask != 0 {
			c[int(pos)%len(c)] ^= mask
			changed = true
		}
		if n := int(cut) % len(c); n > 0 {
			if extend {
				c = append(c, make([]byte, n)...)
			} else {
				c = c[:len(c)-n]
			}
			changed = true
		}
		if !changed {
			return
		}
		if _, _, err := Decrypt(c, Unlock{AppKeys: func(string) ([]byte, error) { return k, nil }}, nil); err == nil {
			t.Fatalf("tampered file decrypted (pos=%d mask=%x cut=%d extend=%v)", pos, mask, cut, extend)
		}
	})
}
