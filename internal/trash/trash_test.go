package trash

import (
	"testing"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/appdata"
)

func TestPutReadPrune(t *testing.T) {
	d, err := appdata.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	now := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	s := New(d)
	s.now = func() time.Time { return now }
	a, err := s.Put("/n/a.md", "a.md", []byte("one"), false)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(20 * 24 * time.Hour)
	b, err := s.Put("/n/a.md", "a.md", []byte("two"), true) // same name, both kept
	if err != nil {
		t.Fatal(err)
	}
	if l := s.List(); len(l) != 2 || l[0].ID != b.ID || !l[0].Unsaved {
		t.Fatalf("%+v", l)
	}
	if it, data, err := s.Read(a.ID); err != nil || string(data) != "one" || it.Path != "/n/a.md" {
		t.Fatalf("%+v %q %v", it, data, err)
	}
	now = now.Add(11 * 24 * time.Hour)
	s.Prune()
	if l := s.List(); len(l) != 1 || l[0].ID != b.ID {
		t.Fatalf("%+v", l)
	}
	if err := s.Remove(b.ID); err != nil || len(d.List("trash")) != 0 {
		t.Fatal(err)
	}
	for _, id := range []string{"", "..", "../state", b.ID + "x"} {
		if s.Remove(id) == nil {
			t.Errorf("removed %q", id)
		}
	}
}

func TestNoFolderMeansNoCopy(t *testing.T) {
	if _, err := New(nil).Put("/a.md", "a.md", []byte("x"), false); err == nil {
		t.Error("said it kept a copy")
	}
}
