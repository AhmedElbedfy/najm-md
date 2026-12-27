package lock

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AhmedElbedfy/majarra-core/format"
	"github.com/AhmedElbedfy/majarra-core/vectors"

	"github.com/AhmedElbedfy/najm-md/internal/open"
)

// Every sample file that majarra-core ships must open in Najm exactly as in
// Majarra, or fail for the same reason. This goes through the code Najm uses
// for real files, from the disk to the text.
func TestMajarraVectors(t *testing.T) {
	dir := filepath.Join("..", "..", "third_party", "majarra-core", "testdata", "vectors")
	vs, err := vectors.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[error]error{
		format.ErrNotMajarra: open.ErrNotLocked, format.ErrBadHeader: open.ErrNotLocked, format.ErrParamsOutOfBounds: open.ErrNotLocked,
		format.ErrTruncated: open.ErrNotLocked, format.ErrUnsupportedVersion: open.ErrNewer, format.ErrWrongKey: open.ErrWrongPassword,
		format.ErrTampered: open.ErrDamaged, format.ErrNoKey: open.ErrServerKey,
	}
	n := 0
	for i, v := range vs {
		data, err := os.ReadFile(filepath.Join(dir, v.File))
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(t.TempDir(), "v.md.enc")
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := open.Load(p)
		if err != nil {
			t.Fatalf("%d %s: %v", i, v.File, err)
		}
		if !f.Doc().Locked || f.Doc().HTML != "" {
			t.Errorf("%s shows something before it is unlocked", v.File)
		}
		pw := v.Password
		if pw == "" {
			pw = "no password: this file has a server key"
		}
		keys := format.NewKeyring([]byte(pw))
		err = f.Unlock(keys)
		switch {
		case v.AppKeyHex != "" || v.KeyID != "":
			if err == nil {
				t.Errorf("%s: a server's file opened with a password", v.File)
			}
		case v.Expect == "ok":
			if err != nil {
				t.Errorf("%s (%s): %v", v.File, v.Note, err)
				break
			}
			text, err := f.Source()
			sum := sha256.Sum256(text)
			if err != nil || hex.EncodeToString(sum[:]) != v.PlaintextSHA256 {
				t.Errorf("%s: other text, %v", v.File, err)
			}
			n++
		default:
			if e := want[vectors.Errors[v.Expect]]; e == nil || !errors.Is(err, e) || !f.Doc().Locked {
				t.Errorf("%s (%s): %v, want %v", v.File, v.Note, err, e)
			}
			n++
		}
		f.Close()
	}
	if len(vs) < 21 || n < 15 {
		t.Errorf("only %d of %d vectors were checked with a password", n, len(vs))
	}
}

func TestThrottle(t *testing.T) {
	var th Throttle
	now := time.Now()
	for i, want := range []int{1, 2, 4, 8, 16, 30, 30} {
		if d := th.Wrong("a", now); d != time.Duration(want)*time.Second {
			t.Errorf("try %d waits %v", i+1, d)
		}
	}
	if th.Wait("a", now) != 30*time.Second || th.Wait("a", now.Add(time.Minute)) != 0 || th.Wait("b", now) != 0 {
		t.Error("wrong wait")
	}
	th.Right("a")
	if th.Wait("a", now) != 0 {
		t.Error("the right password must end the wait")
	}
}

func TestIdle(t *testing.T) {
	var i Idle
	now := time.Now()
	i.Touch(now)
	if i.Over(time.Minute, now.Add(59*time.Second)) || !i.Over(time.Minute, now.Add(time.Minute)) || i.Over(0, now.Add(24*time.Hour)) {
		t.Error("wrong")
	}
	// The PC slept: only the wall clock moved. And a clock set back doesn't lock.
	if !i.Over(time.Minute, now.Round(0).Add(time.Hour)) || i.Over(time.Minute, now.Round(0).Add(-time.Hour)) {
		t.Error("sleep or a changed clock")
	}
}

func TestNames(t *testing.T) {
	for plain, locked := range map[string]string{"a.md": "a.md.enc", "A.MD": "A.md.enc", "ملاحظات.md": "ملاحظات.md.enc"} {
		if LockedName(plain) != locked {
			t.Errorf("%s: %s", plain, LockedName(plain))
		}
	}
	if LockedName("a.markdown") != "a.md.enc" || LockedName("a.md.enc") != "a.md.enc" || PlainName("a.md.enc") != "a.md" || PlainName("a.md") != "a.md" {
		t.Error("names")
	}
	p := filepath.Join("x.md", "b.md")
	if LockedName(p) != p+".enc" {
		t.Error(LockedName(p))
	}
}
