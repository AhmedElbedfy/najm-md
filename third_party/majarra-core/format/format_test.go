package format

import (
	"bytes"
	"errors"
	"testing"

	mc "github.com/AhmedElbedfy/majarra-core/crypto"
)

var fast = &mc.Argon2Params{MemoryKiB: mc.MinMemoryKiB, Iterations: 1, Parallelism: 1}

func pwLock(pw string) Lock { return Lock{Password: []byte(pw), Argon2: fast} }

func appKey(t *testing.T) []byte {
	k, err := mc.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestPasswordRoundTrip(t *testing.T) {
	for _, pt := range []string{"", "# hi", "ملاحظات الفريق", string(bytes.Repeat([]byte("line\n"), 40000))} {
		enc, err := Encrypt([]byte(pt), pwLock("correct horse"), nil)
		if err != nil {
			t.Fatal(err)
		}
		got, h, err := Decrypt(enc, Unlock{Password: []byte("correct horse")}, nil)
		if err != nil || string(got) != pt {
			t.Fatalf("round trip: %v", err)
		}
		if h.Source != SourcePassword || h.Argon2 != *fast {
			t.Fatalf("header: %+v", h)
		}
	}
}

func TestDefaultParamsUsed(t *testing.T) {
	enc, err := Encrypt([]byte("x"), Lock{Password: []byte("pw")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h, err := ParseHeader(enc)
	if err != nil || h.Argon2 != mc.DefaultArgon2 {
		t.Fatalf("%v %+v", err, h)
	}
}

func TestAppKeyRoundTripAndAAD(t *testing.T) {
	k := appKey(t)
	keys := func(id string) ([]byte, error) {
		if id == "space-ops-v1" {
			return k, nil
		}
		return nil, errors.New("unknown")
	}
	aad := &Options{ExtraAAD: []byte("space:ops|path:vpn.md")}
	enc, err := Encrypt([]byte("doc"), Lock{AppKeyID: "space-ops-v1", AppKey: k}, aad)
	if err != nil {
		t.Fatal(err)
	}
	if got, _, err := Decrypt(enc, Unlock{AppKeys: keys}, aad); err != nil || string(got) != "doc" {
		t.Fatalf("decrypt: %v", err)
	}
	if _, _, err := Decrypt(enc, Unlock{AppKeys: keys}, &Options{ExtraAAD: []byte("space:ops|path:other.md")}); !errors.Is(err, ErrTampered) {
		t.Fatalf("moved file not detected: %v", err)
	}
	if _, _, err := Decrypt(enc, Unlock{AppKeys: keys}, nil); !errors.Is(err, ErrTampered) {
		t.Fatalf("missing AAD not detected: %v", err)
	}
	if _, _, err := Decrypt(enc, Unlock{AppKeys: func(string) ([]byte, error) { return appKey(t), nil }}, aad); !errors.Is(err, ErrWrongKey) {
		t.Fatalf("wrong app key: %v", err)
	}
	if _, _, err := Decrypt(enc, Unlock{Password: []byte("x")}, aad); !errors.Is(err, ErrNoKey) {
		t.Fatalf("no app key: %v", err)
	}
}

func TestWrongPassword(t *testing.T) {
	enc, _ := Encrypt([]byte("x"), pwLock("right"), nil)
	if _, _, err := Decrypt(enc, Unlock{Password: []byte("wrong")}, nil); !errors.Is(err, ErrWrongKey) {
		t.Fatal(err)
	}
	if _, _, err := Decrypt(enc, Unlock{}, nil); !errors.Is(err, ErrNoKey) {
		t.Fatal(err)
	}
}

// Every single-byte flip anywhere in the file must be detected.
func TestEveryByteFlipDetected(t *testing.T) {
	enc, _ := Encrypt([]byte("short secret note"), pwLock("pw"), nil)
	for i := range enc {
		c := bytes.Clone(enc)
		c[i] ^= 0x01
		if _, _, err := Decrypt(c, Unlock{Password: []byte("pw")}, nil); err == nil {
			t.Fatalf("flip at byte %d not detected", i)
		}
	}
}

func TestTruncationDetected(t *testing.T) {
	enc, _ := Encrypt([]byte("hello"), pwLock("pw"), nil)
	for n := 0; n < len(enc); n++ {
		if _, _, err := Decrypt(enc[:n], Unlock{Password: []byte("pw")}, nil); err == nil {
			t.Fatalf("truncation to %d not detected", n)
		}
	}
}

func TestHeaderErrors(t *testing.T) {
	enc, _ := Encrypt([]byte("x"), pwLock("pw"), nil)
	set := func(i int, v byte) []byte { c := bytes.Clone(enc); c[i] = v; return c }
	cases := []struct {
		name string
		data []byte
		want error
	}{
		{"bad magic", set(0, 'X'), ErrNotMajarra},
		{"future version", set(7, 2), ErrUnsupportedVersion},
		{"zero version", set(7, 0), ErrUnsupportedVersion},
		{"unknown source", set(8, 9), ErrBadHeader},
		{"flags", set(9, 1), ErrBadHeader},
		{"huge memory", set(10, 0xFF), ErrParamsOutOfBounds},
		{"zero parallelism", set(18, 0), ErrParamsOutOfBounds},
		{"short", enc[:5], ErrTruncated},
		{"empty", nil, ErrTruncated},
		{"plain markdown", []byte("# Not encrypted\n"), ErrNotMajarra},
	}
	for _, c := range cases {
		if _, _, err := Decrypt(c.data, Unlock{Password: []byte("pw")}, nil); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}

func TestTooLarge(t *testing.T) {
	enc, _ := Encrypt(bytes.Repeat([]byte("a"), 2000), pwLock("pw"), nil)
	if _, _, err := Decrypt(enc, Unlock{Password: []byte("pw")}, &Options{MaxSize: 1000}); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}

func TestBadLocks(t *testing.T) {
	k := appKey(t)
	bad := []Lock{
		{},
		{Password: []byte("pw"), AppKeyID: "a", AppKey: k},
		{AppKeyID: "", AppKey: k},
		{AppKeyID: "bad id!", AppKey: k},
		{AppKeyID: string(bytes.Repeat([]byte("a"), 65)), AppKey: k},
		{AppKeyID: "ok", AppKey: k[:16]},
		{Password: []byte("pw"), Argon2: &mc.Argon2Params{MemoryKiB: 1, Iterations: 1, Parallelism: 1}},
	}
	for i, l := range bad {
		if _, err := Encrypt([]byte("x"), l, nil); err == nil {
			t.Errorf("lock %d accepted", i)
		}
	}
}

func TestNewFileKeyEverySave(t *testing.T) {
	a, _ := Encrypt([]byte("same"), pwLock("pw"), nil)
	b, _ := Encrypt([]byte("same"), pwLock("pw"), nil)
	if bytes.Equal(a, b) {
		t.Fatal("two encryptions of the same text are identical")
	}
}

func TestRewrapPasswordToAppKeyAndBack(t *testing.T) {
	k := appKey(t)
	keys := func(string) ([]byte, error) { return k, nil }
	orig, _ := Encrypt([]byte("from najm"), pwLock("pw"), nil)
	h0, _ := ParseHeader(orig)

	app, err := Rewrap(orig, Unlock{Password: []byte("pw")}, Lock{AppKeyID: "space-ops-v1", AppKey: k}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h1, _ := ParseHeader(app)
	if !bytes.Equal(orig[h0.Size():], app[h1.Size():]) || !bytes.Equal(h0.ContentNonce, h1.ContentNonce) {
		t.Fatal("rewrap changed the content")
	}
	if got, _, err := Decrypt(app, Unlock{AppKeys: keys}, nil); err != nil || string(got) != "from najm" {
		t.Fatalf("after rewrap: %v", err)
	}
	if _, _, err := Decrypt(app, Unlock{Password: []byte("pw")}, nil); !errors.Is(err, ErrNoKey) {
		t.Fatalf("old password still works on app-key file: %v", err)
	}

	back, err := Rewrap(app, Unlock{AppKeys: keys}, pwLock("new password"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, _, err := Decrypt(back, Unlock{Password: []byte("new password")}, nil); err != nil || string(got) != "from najm" {
		t.Fatalf("back to password: %v", err)
	}
	if _, err := Rewrap(orig, Unlock{Password: []byte("wrong")}, pwLock("x"), nil); !errors.Is(err, ErrWrongKey) {
		t.Fatalf("rewrap with wrong password: %v", err)
	}
}

// A key section copied from another file must not open this file's content.
func TestSwappedKeySectionFails(t *testing.T) {
	a, _ := Encrypt([]byte("file A"), pwLock("pw"), nil)
	b, _ := Encrypt([]byte("file B"), pwLock("pw"), nil)
	ha, _ := ParseHeader(a)
	keySectionEnd := ha.Size() - len(ha.ContentNonce)
	mixed := append(bytes.Clone(b[:keySectionEnd]), a[keySectionEnd:]...)
	if _, _, err := Decrypt(mixed, Unlock{Password: []byte("pw")}, nil); !errors.Is(err, ErrTampered) {
		t.Fatalf("swapped key section: %v", err)
	}
}
