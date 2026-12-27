// Package editor turns a Markdown file's bytes into text to edit and back,
// without changing anything the user didn't: line endings, a byte order mark
// and the last line stay as they were. It also finds secrets before a save.
package editor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/AhmedElbedfy/majarra-core/secrets"
)

// ErrNotText is returned for files Najm could damage by saving.
var ErrNotText = errors.New("this file isn't UTF-8 text, so Najm shows it but doesn't edit it")

var bom = []byte{0xEF, 0xBB, 0xBF}

// Format is how a file stores its text.
type Format struct {
	CRLF  bool // Windows line endings
	BOM   bool
	Mixed bool // more than one kind of line ending; a save makes them all the same
}

// Decode returns the text with "\n" line endings, and the file's format.
func Decode(b []byte) (string, Format, error) {
	var f Format
	if bytes.HasPrefix(b, bom) {
		f.BOM = true
		b = b[len(bom):]
	}
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return "", f, ErrNotText
	}
	s := string(b)
	crlf := strings.Count(s, "\r\n")
	lf := strings.Count(s, "\n") - crlf
	cr := strings.Count(s, "\r") - crlf
	f.CRLF = crlf > lf
	f.Mixed = cr > 0 || (crlf > 0 && lf > 0)
	return normal(s), f, nil
}

func normal(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// Encode returns the bytes to save for text in the file's own format.
func (f Format) Encode(text string) []byte {
	s := strings.ReplaceAll(normal(strings.ToValidUTF8(text, "\uFFFD")), "\x00", "\uFFFD")
	if f.CRLF {
		s = strings.ReplaceAll(s, "\n", "\r\n")
	}
	if f.BOM {
		return append(append([]byte{}, bom...), s...)
	}
	return []byte(s)
}

// Finding is one suspected secret, with the secret itself masked.
type Finding struct {
	Name   string `json:"name"`
	Line   int    `json:"line"`
	Masked string `json:"masked"`
	Likely bool   `json:"likely"`
	print  string
}

// Print identifies a secret without holding it, so "Keep" is remembered for
// that secret only.
func (f Finding) Print() string { return f.print }

// Secrets returns the suspected secrets in text that are not in keep.
func Secrets(text string, keep map[string]bool) []Finding {
	out := []Finding{}
	for _, s := range secrets.Scan(text) {
		sum := sha256.Sum256([]byte(s.RuleID + "\x00" + text[s.Start:s.End]))
		p := hex.EncodeToString(sum[:])
		if keep[p] {
			continue
		}
		out = append(out, Finding{Name: s.Name, Line: s.Line, Masked: s.Masked, Likely: s.Severity == secrets.Likely, print: p})
	}
	return out
}

// Redact replaces every suspected secret with a placeholder.
func Redact(text string) string { return secrets.Redact(text, true) }
