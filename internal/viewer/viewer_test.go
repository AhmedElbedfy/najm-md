package viewer

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/activity"
	"github.com/AhmedElbedfy/najm-md/internal/appdata"
)

type fakeHost struct {
	mu     sync.Mutex
	events []string
	urls   []string
	pick   []string
	folder string
	quit   int
}

func (h *fakeHost) Emit(name string, data any) {
	h.mu.Lock()
	h.events = append(h.events, name)
	h.mu.Unlock()
}
func (h *fakeHost) OpenURL(u string) error       { h.urls = append(h.urls, u); return nil }
func (h *fakeHost) PickFiles() ([]string, error) { return h.pick, nil }
func (h *fakeHost) Focus()                       {}
func (h *fakeHost) PickFolder(string) (string, error) {
	return h.folder, nil
}
func (h *fakeHost) Quit() { h.quit++ }
func (h *fakeHost) count(name string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, e := range h.events {
		if e == name {
			n++
		}
	}
	return n
}

func setup(t *testing.T) (string, *Core, *API, *fakeHost) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"README.md": "# Readme\n\n[other](other.md) [web](https://example.com) [bad](javascript:alert(1))",
		"other.md":  "# Other",
		"x.txt":     "nope",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	log, err := activity.New(filepath.Join(dir, "logs"))
	if err != nil {
		t.Fatal(err)
	}
	h := &fakeHost{}
	data, err := appdata.Open(filepath.Join(t.TempDir(), "Najm"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(data.Close)
	c := New(h, log, time.Now(), data)
	t.Cleanup(c.CloseAll) // open tabs hold their folder, so Windows could not delete it
	return dir, c, NewAPI(c), h
}

func TestStartupFilesAndProblemsQueuedUntilReady(t *testing.T) {
	dir, c, api, h := setup(t)
	c.OpenPaths([]string{filepath.Join(dir, "README.md"), filepath.Join(dir, "x.txt")}, "argument")
	if len(h.events) != 0 {
		t.Fatalf("events before ready: %v", h.events)
	}
	st := api.Ready()
	if len(st.Tabs) != 1 || st.Tabs[0].Name != "README.md" || len(st.Problems) != 1 || st.Problems[0].Name != "x.txt" {
		t.Fatalf("start = %+v", st)
	}
	// After Ready, new opens and problems become events.
	c.OpenPaths([]string{filepath.Join(dir, "other.md"), filepath.Join(dir, "nope.md")}, "second-launch")
	if len(h.events) != 2 || h.events[0] != EventOpened || h.events[1] != EventError {
		t.Fatalf("events = %v", h.events)
	}
}

func TestSameFileFocusesExistingTab(t *testing.T) {
	dir, c, api, h := setup(t)
	api.Ready()
	a := c.OpenPaths([]string{filepath.Join(dir, "README.md")}, "drop")
	b := c.OpenPaths([]string{filepath.Join(dir, ".", "README.md")}, "drop")
	if len(a) != 1 || len(b) != 1 || a[0].ID != b[0].ID {
		t.Fatalf("a=%v b=%v", a, b)
	}
	if h.events[len(h.events)-1] != EventFocus {
		t.Errorf("events %v", h.events)
	}
}

func TestLinksAndExternal(t *testing.T) {
	dir, c, api, h := setup(t)
	api.Ready()
	tab := c.OpenPaths([]string{filepath.Join(dir, "README.md")}, "argument")[0]

	r, err := api.Link(tab.ID, "other.md")
	if err != nil || r.Kind != "doc" || r.Tab == nil || r.Tab.Name != "other.md" || r.Target != "" {
		t.Fatalf("doc link: %+v %v", r, err)
	}
	r, _ = api.Link(tab.ID, "https://example.com")
	if r.Kind != "external" {
		t.Fatalf("external: %+v", r)
	}
	if len(h.urls) != 0 {
		t.Fatal("Link must not open a browser by itself")
	}
	if err := api.OpenExternal(tab.ID, r.Target); err != nil || len(h.urls) != 1 {
		t.Fatalf("OpenExternal: %v %v", err, h.urls)
	}
	for _, bad := range []string{"javascript:alert(1)", "file:///C:/x", "ms-settings:", "C:\\Windows\\notepad.exe", ""} {
		if err := api.OpenExternal(tab.ID, bad); err == nil {
			t.Errorf("OpenExternal(%q) allowed", bad)
		}
	}
	if r, _ := api.Link(tab.ID, "javascript:alert(1)"); r.Kind != "blocked" {
		t.Errorf("js link: %+v", r)
	}
	if _, err := api.Link("nope", "other.md"); err == nil {
		t.Error("unknown tab accepted")
	}
}

func TestCloseAndTabLimit(t *testing.T) {
	dir, c, api, _ := setup(t)
	api.Ready()
	tab := c.OpenPaths([]string{filepath.Join(dir, "README.md")}, "argument")[0]
	api.Close(tab.ID)
	if _, err := api.Image(tab.ID, "a.png"); err == nil {
		t.Error("closed tab still usable")
	}
	var paths []string
	for i := 0; i < MaxTabs+5; i++ {
		p := filepath.Join(dir, "n"+string(rune('a'+i%26))+string(rune('a'+i/26))+".md")
		os.WriteFile(p, []byte("# n"), 0o644)
		paths = append(paths, p)
	}
	if got := c.OpenPaths(paths, "drop"); len(got) != MaxTabs {
		t.Errorf("opened %d tabs, want %d", len(got), MaxTabs)
	}
}

func TestOpenDialogAndInfo(t *testing.T) {
	dir, _, api, h := setup(t)
	api.Ready()
	h.pick = []string{filepath.Join(dir, "other.md")}
	tabs, err := api.OpenDialog()
	if err != nil || len(tabs) != 1 {
		t.Fatalf("dialog: %v %v", tabs, err)
	}
	if info := api.Info(); info.Version != Version || info.LogDir == "" {
		t.Errorf("info %+v", info)
	}
}
