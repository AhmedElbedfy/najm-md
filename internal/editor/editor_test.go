package editor

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoundTripKeepsTheFile(t *testing.T) {
	for name, in := range map[string]string{
		"unix":            "# A\n\ntext\n",
		"windows":         "# A\r\n\r\ntext\r\n",
		"no last newline": "# A\r\ntext",
		"bom":             "\xEF\xBB\xBF# A\r\n",
		"arabic":          "# ملاحظات\n\nنص\u200f عربي\n",
		"empty":           "",
		"tabs, spaces":    "a  \n\tb \n\n\n",
	} {
		s, f, err := Decode([]byte(in))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.Contains(s, "\r") || f.Mixed {
			t.Errorf("%s: text %q, format %+v", name, s, f)
		}
		if got := f.Encode(s); !bytes.Equal(got, []byte(in)) {
			t.Errorf("%s: %q became %q", name, in, got)
		}
	}
}

func TestMixedLineEndings(t *testing.T) {
	s, f, err := Decode([]byte("a\r\nb\r\nc\nd\re"))
	if err != nil || !f.Mixed || !f.CRLF || s != "a\nb\nc\nd\ne" {
		t.Fatalf("%q %+v %v", s, f, err)
	}
	if got := string(f.Encode(s)); got != "a\r\nb\r\nc\r\nd\r\ne" {
		t.Fatalf("%q", got)
	}
}

// Saving one of these as UTF-8 would destroy it.
func TestRefusesOtherEncodings(t *testing.T) {
	for name, in := range map[string][]byte{
		"windows-1256": {0xE3, 0xD1, 0xCD, 0xC8, 0xC7},
		"utf-16":       {0xFF, 0xFE, '#', 0, ' ', 0},
		"nul":          []byte("a\x00b"),
	} {
		if _, _, err := Decode(in); err != ErrNotText {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSecretsKeepIsPerSecret(t *testing.T) {
	text := "set psksecret Example-One-1\n"
	fs := Secrets(text, nil)
	if len(fs) != 1 || fs[0].Line != 1 || strings.Contains(fs[0].Masked, "Example-One") {
		t.Fatalf("%+v", fs)
	}
	keep := map[string]bool{fs[0].Print(): true}
	if got := Secrets("intro\n\n"+text, keep); len(got) != 0 {
		t.Errorf("asked again for a kept secret: %+v", got)
	}
	if got := Secrets(text+"set psksecret Example-Two-2\n", keep); len(got) != 1 || got[0].Line != 2 {
		t.Errorf("new secret: %+v", got)
	}
	red := Redact(text)
	if strings.Contains(red, "Example-One") || len(Secrets(red, nil)) != 0 {
		t.Errorf("redacted: %q", red)
	}
}
