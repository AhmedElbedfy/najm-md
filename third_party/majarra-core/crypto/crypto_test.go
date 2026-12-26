package crypto

import (
	"bytes"
	"errors"
	"testing"
)

var fast = Argon2Params{MemoryKiB: MinMemoryKiB, Iterations: 1, Parallelism: 1}

func TestSealOpenRoundTrip(t *testing.T) {
	key, _ := NewKey()
	for _, pt := range [][]byte{nil, []byte("x"), bytes.Repeat([]byte("ab"), 50000)} {
		n, ct, err := Seal(key, pt, []byte("aad"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := Open(key, n, ct, []byte("aad"))
		if err != nil || !bytes.Equal(got, pt) {
			t.Fatalf("round trip failed: %v", err)
		}
	}
}

func TestOpenRejectsChanges(t *testing.T) {
	key, _ := NewKey()
	other, _ := NewKey()
	n, ct, _ := Seal(key, []byte("secret"), []byte("aad"))
	cases := map[string]func() error{
		"wrong key":  func() error { _, err := Open(other, n, ct, []byte("aad")); return err },
		"wrong aad":  func() error { _, err := Open(key, n, ct, []byte("aaX")); return err },
		"flipped ct": func() error { c := bytes.Clone(ct); c[0] ^= 1; _, err := Open(key, n, c, []byte("aad")); return err },
		"flipped tag": func() error {
			c := bytes.Clone(ct)
			c[len(c)-1] ^= 1
			_, err := Open(key, n, c, []byte("aad"))
			return err
		},
		"bad nonce": func() error { _, err := Open(key, n[:5], ct, []byte("aad")); return err },
		"truncated": func() error { _, err := Open(key, n, ct[:len(ct)-1], []byte("aad")); return err },
	}
	for name, f := range cases {
		if err := f(); !errors.Is(err, ErrAuth) {
			t.Errorf("%s: got %v, want ErrAuth", name, err)
		}
	}
}

func TestNoncesAreUnique(t *testing.T) {
	key, _ := NewKey()
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		n, _, _ := Seal(key, []byte("p"), nil)
		if seen[string(n)] {
			t.Fatal("repeated nonce")
		}
		seen[string(n)] = true
	}
}

func TestWrapUnwrap(t *testing.T) {
	kek, _ := NewKey()
	key, _ := NewKey()
	n, w, err := Wrap(kek, key, []byte("h"))
	if err != nil || len(w) != KeySize+TagSize {
		t.Fatalf("wrap: %v len=%d", err, len(w))
	}
	got, err := Unwrap(kek, n, w, []byte("h"))
	if err != nil || !bytes.Equal(got, key) {
		t.Fatalf("unwrap: %v", err)
	}
	if _, err := Unwrap(kek, n, w, []byte("x")); !errors.Is(err, ErrAuth) {
		t.Fatalf("aad change not detected: %v", err)
	}
	if _, _, err := Wrap(kek, key[:10], nil); err == nil {
		t.Fatal("short key accepted")
	}
}

func TestParamsBounds(t *testing.T) {
	bad := []Argon2Params{
		{MinMemoryKiB - 1, 1, 1}, {MaxMemoryKiB + 1, 1, 1},
		{MinMemoryKiB, 0, 1}, {MinMemoryKiB, MaxIterations + 1, 1},
		{MinMemoryKiB, 1, 0}, {MinMemoryKiB, 1, MaxParallelism + 1},
	}
	for _, p := range bad {
		if !errors.Is(p.Validate(), ErrParams) {
			t.Errorf("%+v accepted", p)
		}
		if _, err := DeriveKey([]byte("pw"), make([]byte, SaltSize), p); !errors.Is(err, ErrParams) {
			t.Errorf("DeriveKey ran with %+v", p)
		}
	}
	if err := DefaultArgon2.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestDeriveKey(t *testing.T) {
	salt := bytes.Repeat([]byte{7}, SaltSize)
	a, err := DeriveKey([]byte("pw"), salt, fast)
	if err != nil || len(a) != KeySize {
		t.Fatalf("%v %d", err, len(a))
	}
	b, _ := DeriveKey([]byte("pw"), salt, fast)
	c, _ := DeriveKey([]byte("pW"), salt, fast)
	if !bytes.Equal(a, b) || bytes.Equal(a, c) {
		t.Fatal("derive not deterministic or not password-sensitive")
	}
	if _, err := DeriveKey(nil, salt, fast); err == nil {
		t.Fatal("empty password accepted")
	}
	if _, err := DeriveKey([]byte("pw"), salt[:8], fast); err == nil {
		t.Fatal("short salt accepted")
	}
}

func TestZero(t *testing.T) {
	b := []byte{1, 2, 3}
	Zero(b)
	if !bytes.Equal(b, []byte{0, 0, 0}) {
		t.Fatal("not zeroed")
	}
}

func TestBadSizes(t *testing.T) {
	key, _ := NewKey()
	if _, _, err := Seal(key[:16], []byte("x"), nil); err == nil {
		t.Fatal("16-byte key accepted")
	}
	if _, err := Open(key[:5], make([]byte, NonceSize), []byte("x"), nil); err == nil {
		t.Fatal("short key accepted by Open")
	}
	if _, err := SealWithNonce(key, []byte("short"), []byte("x"), nil); err == nil {
		t.Fatal("short nonce accepted")
	}
	if _, err := SealWithNonce(key[:3], make([]byte, NonceSize), []byte("x"), nil); err == nil {
		t.Fatal("short key accepted by SealWithNonce")
	}
	n := make([]byte, NonceSize)
	ct, err := SealWithNonce(key, n, []byte("x"), []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Open(key, n, ct, []byte("a")); err != nil || string(got) != "x" {
		t.Fatalf("SealWithNonce round trip: %v", err)
	}
	if _, err := Unwrap(key, n, []byte("short"), nil); !errors.Is(err, ErrAuth) {
		t.Fatal("short wrapped key accepted")
	}
	// A wrapped value of the right length that decrypts to the wrong length.
	n2, w, _ := Seal(key, make([]byte, KeySize+TagSize-TagSize-1), nil)
	w = append(w, 0)
	if _, err := Unwrap(key, n2, w, nil); !errors.Is(err, ErrAuth) {
		t.Fatal("bad wrapped value accepted")
	}
}
