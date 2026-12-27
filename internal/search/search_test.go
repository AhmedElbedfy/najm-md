package search

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func ids(hs []Hit) string {
	var s []string
	for _, h := range hs {
		s = append(s, h.ID)
	}
	return strings.Join(s, " ")
}

func marked(h Hit) string {
	var s []string
	for _, r := range h.Rows {
		for _, p := range r.Parts {
			if p.Hit {
				s = append(s, fmt.Sprintf("%d:%s", r.Line, p.Text))
			}
		}
	}
	return strings.Join(s, " ")
}

func TestFind(t *testing.T) {
	x := New()
	x.Set("vpn", "vpn-runbook.md", "# VPN failover\n\nPeer is 198.51.100.7\nCheck the tunnel twice\n")
	x.Set("sw", "switches.md", "# Switches\n\nThe VPN is not here, only VLAN 20\n")
	x.Set("ar", "ملاحظات.md", "# مُلاحظات الأَجهزة\n\nمراجعة إعدادات الشبكة\n")
	x.Set("lock", "secrets.md.enc", "")

	if got := ids(x.Find("vpn")); got != "vpn sw" { // the name counts more
		t.Errorf("vpn: %s", got)
	}
	if got := ids(x.Find("VPN tunnel")); got != "vpn" { // every word
		t.Errorf("two words: %s", got)
	}
	if got := ids(x.Find(`"the tunnel"`)); got != "vpn" {
		t.Errorf("phrase: %s", got)
	}
	if got := ids(x.Find(`"tunnel the"`)); got != "" {
		t.Errorf("phrase in the wrong order: %s", got)
	}
	if h := x.Find("198.51.100"); len(h) != 1 || marked(h[0]) != "3:198.51.100" {
		t.Errorf("address: %+v", h)
	}
	if got := ids(x.Find("secrets")); got != "lock" {
		t.Errorf("a locked file is found by name: %s", got)
	}
	for _, q := range []string{"", "  ", `""`} {
		if h := x.Find(q); len(h) != 0 {
			t.Errorf("%q found %+v", q, h)
		}
	}
	x.Delete("vpn")
	if got := ids(x.Find("tunnel")); got != "" {
		t.Errorf("deleted file found: %s", got)
	}
}

func TestArabicSpelling(t *testing.T) {
	x := New()
	x.Set("ar", "a.md", "مُلاحظات الأَجهزة في الشركة\n")
	for _, q := range []string{"ملاحظات", "الاجهزه", "الأجهزة", "الشركه"} {
		if len(x.Find(q)) != 1 {
			t.Errorf("%q not found", q)
		}
	}
	// The marked text is the file's own spelling.
	if got := marked(x.Find("الاجهزه")[0]); got != "1:الأَجهزة" {
		t.Errorf("marked %q", got)
	}
}

func TestLongLineIsCutAroundTheMatch(t *testing.T) {
	x := New()
	x.Set("a", "a.md", strings.Repeat("filler ", 500)+"needle "+strings.Repeat("filler ", 500))
	r := x.Find("needle")[0].Rows[0]
	n, found := 0, false
	for _, p := range r.Parts {
		n += len([]rune(p.Text))
		found = found || (p.Hit && p.Text == "needle")
	}
	if !found || n > maxShown+2 {
		t.Errorf("%d characters, found %v", n, found)
	}
}

func TestSetReplacesAndCounts(t *testing.T) {
	x := New()
	x.Set("a", "a.md", "one")
	x.Set("a", "a.md", "twelve")
	if x.total != 6 || len(x.Find("one")) != 0 {
		t.Errorf("total %d", x.total)
	}
}

func TestQuickOnALargeWorkspace(t *testing.T) {
	x := New()
	text := strings.Repeat("Check the tunnel to 198.51.100.7 and note the state.\n", 400)
	for i := 0; i < 1000; i++ { // about 21 MB
		x.Set(fmt.Sprint(i), fmt.Sprintf("n%d.md", i), text)
	}
	start := time.Now()
	if n := len(x.Find("tunnel state")); n != MaxHits {
		t.Fatalf("%d hits", n)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}

func FuzzFind(f *testing.F) {
	f.Add("Hello\nWorld", "wor")
	f.Add("İstanbul ß ﷺ\xff", "ı")
	f.Fuzz(func(t *testing.T, text, q string) {
		x := New()
		x.Set("a", "n", text)
		for _, h := range x.Find(q) {
			for _, r := range h.Rows {
				if r.Line < 1 {
					t.Fatal("bad line")
				}
			}
		}
	})
}
