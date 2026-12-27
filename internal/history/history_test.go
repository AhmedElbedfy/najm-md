package history

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/appdata"
)

func setup(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	d, err := appdata.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	now := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	s := New(d)
	s.now = func() time.Time { return now }
	return s, &now
}

func add(t *testing.T, s *Store, p, text string) {
	t.Helper()
	if err := s.Add(p, []byte(text), false); err != nil {
		t.Fatal(err)
	}
}

func texts(t *testing.T, s *Store, p string) string {
	t.Helper()
	var out []string
	for _, v := range s.List(p) {
		b, _, err := s.Read(p, v.ID)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(b))
	}
	return strings.Join(out, " ")
}

func TestAddListRead(t *testing.T) {
	s, now := setup(t)
	add(t, s, "/n/a.md", "one")
	add(t, s, "/n/a.md", "one") // the same content is one version
	add(t, s, "/n/a.md", "two") // in the same millisecond
	*now = now.Add(-time.Hour)  // the clock went back
	add(t, s, "/n/a.md", "three")
	add(t, s, "/n/b.md", "other")
	if got := texts(t, s, "/n/a.md"); got != "three two one" {
		t.Fatal(got)
	}
	for _, id := range []string{"", "../state", "0000000000000-0000000000000000", "x/../../state.json"} {
		if _, _, err := s.Read("/n/a.md", id); err == nil {
			t.Errorf("read %q", id)
		}
	}
}

func TestAgeCountsFromReplacement(t *testing.T) {
	s, now := setup(t)
	add(t, s, "/a.md", "january")
	*now = now.Add(25 * 24 * time.Hour)
	add(t, s, "/a.md", "february")
	*now = now.Add(10 * 24 * time.Hour) // january is 35 days old, but was replaced 10 days ago
	s.Prune()
	if got := texts(t, s, "/a.md"); got != "february january" {
		t.Fatal(got)
	}
	add(t, s, "/a.md", "march")
	*now = now.Add(21 * 24 * time.Hour) // january was replaced 31 days ago, february 21
	s.Prune()
	if got := texts(t, s, "/a.md"); got != "march february" {
		t.Fatal(got)
	}
	*now = now.Add(15 * 24 * time.Hour)
	s.Prune()
	if len(s.dir.List("history")) != 0 {
		t.Error("an empty history folder is left")
	}
}

func TestLimits(t *testing.T) {
	s, now := setup(t)
	for i := 0; i < MaxVersions+5; i++ {
		*now = now.Add(time.Second)
		add(t, s, "/a.md", fmt.Sprint(i))
	}
	vs := s.List("/a.md")
	if len(vs) != MaxVersions {
		t.Fatalf("%d versions", len(vs))
	}
	if b, _, _ := s.Read("/a.md", vs[0].ID); string(b) != fmt.Sprint(MaxVersions+4) {
		t.Error("the newest version was removed")
	}
	big := strings.Repeat("x", 5<<20)
	for i := 0; i < 14; i++ {
		*now = now.Add(time.Second)
		add(t, s, "/b.md", fmt.Sprint(i)+big)
	}
	if n := len(s.List("/b.md")); n != 12 {
		t.Errorf("%d large versions", n)
	}
}

func TestMoveMergeClear(t *testing.T) {
	s, now := setup(t)
	add(t, s, "/a.md", "a1")
	*now = now.Add(time.Second)
	add(t, s, "/b.md", "b1")
	if err := s.Move("/a.md", "/c.md"); err != nil || texts(t, s, "/c.md") != "a1" || texts(t, s, "/a.md") != "" {
		t.Fatal(err)
	}
	if err := s.Move("/c.md", "/b.md"); err != nil || texts(t, s, "/b.md") != "b1 a1" {
		t.Fatal(err, texts(t, s, "/b.md"))
	}
	if err := s.Clear("/b.md"); err != nil || len(s.dir.List("history")) != 0 {
		t.Fatal(err)
	}
}

func TestDamagedVersionIsNotRestored(t *testing.T) {
	s, _ := setup(t)
	add(t, s, "/a.md", "good")
	v := s.List("/a.md")[0]
	if err := s.dir.Write(folder("/a.md")+"/"+v.ID+".md", []byte("bad!")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Read("/a.md", v.ID); err == nil {
		t.Error("damaged text came back as if it were good")
	}
}
