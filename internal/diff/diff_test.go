package diff

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func ops(r Result) string {
	var b strings.Builder
	for _, l := range r.Lines {
		b.WriteString(map[string]string{"same": "=", "add": "+", "del": "-", "gap": "~"}[l.Op])
	}
	return b.String()
}

func TestCompare(t *testing.T) {
	for _, c := range []struct{ a, b, want string }{
		{"", "", ""},
		{"a\n", "a\n", ""},
		{"a\r\nb\r\n", "a\nb\n", ""}, // line endings alone are not a change
		{"", "a\nb\n", "++"},
		{"a\nb\n", "", "--"},
		{"a\nb\nc\n", "a\nX\nc\n", "=-+="},
		{"1\n2\n3\n4\n5\n6\n7\n8\n9\n", "1\n2\n3\n4\nX\n5\n6\n7\n8\n9\n", "~===+===~"},
	} {
		if got := ops(Compare(c.a, c.b)); got != c.want {
			t.Errorf("%q -> %q: %s, want %s", c.a, c.b, got, c.want)
		}
	}
}

// Whatever the texts, the rows must rebuild both of them.
func TestRowsRebuildBothTexts(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	for i := 0; i < 3000; i++ {
		mk := func() []string {
			s := make([]string, rnd.Intn(14))
			for j := range s {
				s[j] = string(rune('a' + rnd.Intn(4)))
			}
			return s
		}
		a, b := mk(), mk()
		rows := middle(a, b, 0)
		var ra, rb []string
		for _, r := range rows {
			if r.Op != "add" {
				ra = append(ra, r.Text)
				if a[r.Old-1] != r.Text {
					t.Fatalf("old line number wrong: %+v", r)
				}
			}
			if r.Op != "del" {
				rb = append(rb, r.Text)
				if b[r.New-1] != r.Text {
					t.Fatalf("new line number wrong: %+v", r)
				}
			}
		}
		if fmt.Sprint(ra) != fmt.Sprint(a) || fmt.Sprint(rb) != fmt.Sprint(b) {
			t.Fatalf("a=%v b=%v rows=%+v", a, b, rows)
		}
	}
}

func TestLargeAndDifferentIsBounded(t *testing.T) {
	var a, b strings.Builder
	for i := 0; i < 60000; i++ {
		fmt.Fprintf(&a, "old %d\n", i)
		fmt.Fprintf(&b, "new %d\n", i)
	}
	r := Compare(a.String(), b.String())
	if !r.Truncated || len(r.Lines) > MaxLines+1 || r.Added != 60000 || r.Removed != 60000 {
		t.Fatalf("%d rows, truncated %v, +%d -%d", len(r.Lines), r.Truncated, r.Added, r.Removed)
	}
}
