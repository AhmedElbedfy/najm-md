package format

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"

	mc "github.com/AhmedElbedfy/majarra-core/crypto"
)

func TestKeyringRoundTrip(t *testing.T) {
	for _, pw := range []string{"correct horse", "كلمة-سر-تجريبية", strings.Repeat("long ", 200), " spaces "} {
		k := NewKeyring([]byte(pw))
		a, err := k.Encrypt([]byte("first"), nil)
		if err != nil {
			t.Fatal(err)
		}
		b, err := k.Encrypt([]byte("first"), nil)
		if err != nil {
			t.Fatal(err)
		}
		ha, _ := ParseHeader(a)
		hb, _ := ParseHeader(b)
		if !bytes.Equal(ha.Salt, hb.Salt) || ha.Argon2 != mc.DefaultArgon2 {
			t.Error("one keyring should derive one key for its files, with the default settings")
		}
		if bytes.Equal(ha.WrapNonce, hb.WrapNonce) || bytes.Equal(ha.ContentNonce, hb.ContentNonce) || bytes.Equal(a[ha.Size():], b[hb.Size():]) {
			t.Error("two files share a nonce or a file key")
		}
		// What it writes is an ordinary file: the plain functions open it.
		if pt, _, err := Decrypt(a, Unlock{Password: []byte(pw)}, nil); err != nil || string(pt) != "first" {
			t.Fatalf("%q %v", pt, err)
		}
		k.Close()
	}
}

func TestKeyringOpensOtherFiles(t *testing.T) {
	k := NewKeyring([]byte("pw"))
	defer k.Close()
	weak, _ := Encrypt([]byte("weak"), pwLock("pw"), nil)
	strong, _ := Encrypt([]byte("strong"), Lock{Password: []byte("pw")}, nil)
	other, _ := Encrypt([]byte("other"), pwLock("not pw"), nil)
	app, _ := Encrypt([]byte("app"), Lock{AppKeyID: "a", AppKey: appKey(t)}, nil)

	if pt, _, err := k.Decrypt(weak, nil); err != nil || string(pt) != "weak" {
		t.Fatal(err)
	}
	// Weak settings are never carried over to a new file.
	enc, _ := k.Encrypt([]byte("x"), nil)
	if h, _ := ParseHeader(enc); h.Argon2 != mc.DefaultArgon2 {
		t.Errorf("new file uses %+v", h.Argon2)
	}
	if pt, _, err := k.Decrypt(strong, nil); err != nil || string(pt) != "strong" {
		t.Fatal(err)
	}
	enc, _ = k.Encrypt([]byte("x"), nil)
	he, _ := ParseHeader(enc)
	if hs, _ := ParseHeader(strong); !bytes.Equal(he.Salt, hs.Salt) {
		t.Error("a new file should reuse the opened file's salt")
	}
	if _, _, err := k.Decrypt(other, nil); !errors.Is(err, ErrWrongKey) {
		t.Errorf("wrong password: %v", err)
	}
	if _, _, err := k.Decrypt(app, nil); !errors.Is(err, ErrNoKey) {
		t.Errorf("app key file: %v", err)
	}
	strong[len(strong)-1] ^= 1
	if pt, _, err := k.Decrypt(strong, nil); !errors.Is(err, ErrTampered) || pt != nil {
		t.Errorf("damaged: %q %v", pt, err)
	}
	if _, _, err := k.Decrypt(weak, &Options{MaxSize: 10}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("size: %v", err)
	}
}

func TestKeyringCloseAndClone(t *testing.T) {
	k := NewKeyring([]byte("pw"))
	enc, _ := k.Encrypt([]byte("x"), nil)
	c, err := k.Clone()
	if err != nil {
		t.Fatal(err)
	}
	pw, key := k.password, k.keys[k.current]
	if !k.Same([]byte("pw")) || k.Same([]byte("pW")) {
		t.Error("Same is wrong")
	}
	k.Close()
	k.Close()
	if !bytes.Equal(pw, make([]byte, len(pw))) || !bytes.Equal(key, make([]byte, len(key))) {
		t.Error("Close left the password or a key in memory")
	}
	if _, err := k.Encrypt(nil, nil); !errors.Is(err, ErrClosed) {
		t.Error(err)
	}
	if _, _, err := k.Decrypt(enc, nil); !errors.Is(err, ErrClosed) {
		t.Error(err)
	}
	if _, err := k.Clone(); !errors.Is(err, ErrClosed) {
		t.Error(err)
	}
	if k.Same(nil) {
		t.Error("a closed keyring matches no password")
	}
	if pt, _, err := c.Decrypt(enc, nil); err != nil || string(pt) != "x" {
		t.Errorf("the clone must outlive the original: %v", err)
	}
	c.Close()
	if _, err := NewKeyring(nil).Encrypt([]byte("x"), nil); err == nil {
		t.Error("an empty password was accepted")
	}
	(*Keyring)(nil).Close()
}

func TestKeyringCacheIsBounded(t *testing.T) {
	k := NewKeyring([]byte("pw"))
	defer k.Close()
	first, _ := k.Encrypt([]byte("mine"), nil)
	for i := 0; i < maxCachedKeys+5; i++ {
		f, _ := Encrypt([]byte("x"), pwLock("pw"), nil)
		if _, _, err := k.Decrypt(f, nil); err != nil {
			t.Fatal(err)
		}
	}
	if len(k.keys) > maxCachedKeys || len(k.order) != len(k.keys) {
		t.Fatalf("%d keys, %d in order", len(k.keys), len(k.order))
	}
	enc, err := k.Encrypt([]byte("y"), nil)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := ParseHeader(first)
	if b, _ := ParseHeader(enc); !bytes.Equal(a.Salt, b.Salt) {
		t.Error("the key for new files was pushed out")
	}
}

func TestKeyringConcurrent(t *testing.T) {
	k := NewKeyring([]byte("pw"))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if e, err := k.Encrypt([]byte("x"), nil); err == nil {
					_, _, _ = k.Decrypt(e, nil)
				}
			}
		}()
	}
	k.Close()
	wg.Wait()
}
