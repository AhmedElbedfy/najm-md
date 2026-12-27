package viewer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/trash"
	"github.com/AhmedElbedfy/najm-md/internal/workspace"
)

// withSpace opens a workspace with a few files.
func withSpace(t *testing.T) (string, *Core, *API, *fakeHost) {
	t.Helper()
	_, c, a, h := setup(t)
	ws := filepath.Join(t.TempDir(), "Notes")
	put(t, filepath.Join(ws, "README.md"), "# Notes\n\n[VPN](network/vpn.md)\n")
	put(t, filepath.Join(ws, "network", "vpn.md"), "# VPN\n\nPeer 198.51.100.7 [up](../README.md) [out](../../outside.md)\n")
	put(t, filepath.Join(ws, "network", "deep", "a.md"), "# Deep\n")
	put(t, filepath.Join(ws, "picture.png"), "not shown")
	put(t, filepath.Join(ws, "..", "outside.md"), "# Outside\n")
	h.folder = ws
	if picked, err := a.PickWorkspace(); !picked || err != nil {
		t.Fatal(picked, err)
	}
	a.Ready()
	c.rescan()
	return ws, c, a, h
}

func node(t *testing.T, a *API, path string) string {
	t.Helper()
	nodes := a.Workspace().Nodes
	parent := ""
	for _, part := range strings.Split(path, "/") {
		found := false
		for _, n := range nodes {
			if n.Name == part && n.Parent == parent {
				parent, found = n.ID, true
				break
			}
		}
		if !found {
			t.Fatalf("%s is not in the tree", path)
		}
	}
	return parent
}

func TestTreeHasNoPathsAndNoOtherFiles(t *testing.T) {
	_, _, a, _ := withSpace(t)
	s := a.Workspace()
	if s.Name != "Notes" || len(s.Nodes) != 5 {
		t.Fatalf("%+v", s.Nodes)
	}
	for _, n := range s.Nodes {
		if strings.ContainsAny(n.Name, `/\`) || n.Name == "picture.png" {
			t.Errorf("%+v", n)
		}
	}
}

func TestLinksUpWorkOnlyInsideTheWorkspace(t *testing.T) {
	ws, _, a, _ := withSpace(t)
	tab := ok[Tab](t)(a.OpenNode(node(t, a, "network/vpn.md")))
	r := ok[LinkResult](t)(a.Link(tab.ID, "../README.md"))
	if r.Kind != "doc" || r.Tab == nil || r.Tab.Path != filepath.Join(ws, "README.md") {
		t.Fatalf("%+v", r)
	}
	for _, bad := range []string{"../../outside.md", "../../Notes/../outside.md", "../..", "/README.md", "..\\README.md", "%2e%2e/%2e%2e/outside.md"} {
		if r, _ := a.Link(tab.ID, bad); r.Kind != "blocked" {
			t.Errorf("%s: %+v", bad, r)
		}
	}
	// Without the workspace the same link is refused again.
	if err := a.CloseWorkspace(); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.Link(tab.ID, "../README.md"); r.Kind != "blocked" || !strings.Contains(r.Reason, "workspace") {
		t.Errorf("%+v", r)
	}
}

func TestMadeUpIDsAndNamesAreRefused(t *testing.T) {
	ws, _, a, _ := withSpace(t)
	n := node(t, a, "README.md")
	for _, id := range []string{"", "x", "../outside.md", `C:\Windows`, "network/vpn.md", ws} {
		if _, err := a.OpenNode(id); err == nil {
			t.Errorf("OpenNode(%q)", id)
		}
		if a.Rename(id, "x") == nil || a.Delete(id) == nil || a.Move(id, "") == nil {
			t.Errorf("%q changed something", id)
		}
		if id != "" {
			if a.Move(n, id) == nil || a.NewFolder(id, "x") == nil {
				t.Errorf("%q used as a folder", id)
			}
			if _, err := a.NewFile(id, "x", "blank"); err == nil {
				t.Errorf("%q used as a folder", id)
			}
		}
		if _, err := a.TrashRestore(id); err == nil {
			t.Errorf("TrashRestore(%q)", id)
		}
		if a.TrashDelete(id) == nil {
			t.Errorf("TrashDelete(%q)", id)
		}
		if _, err := a.OpenPlace(id); err == nil {
			t.Errorf("OpenPlace(%q)", id)
		}
	}
	for _, name := range []string{"", " ", ".", "..", "../x", `..\x`, "a/b", `a\b`, "CON", "nul.md", "x:y", "a?", ".hidden", "x.md.", "C:x", "x\u202egpj"} {
		if a.Rename(n, name) == nil {
			t.Errorf("renamed to %q", name)
		}
		if a.NewFolder("", name) == nil {
			t.Errorf("folder %q", name)
		}
		if _, err := a.NewFile("", name, "blank"); err == nil {
			t.Errorf("file %q", name)
		}
	}
	if s := a.Workspace(); len(s.Nodes) != 5 {
		t.Fatalf("something was made: %+v", s.Nodes)
	}
}

func TestNewRenameMoveTakeEverythingAlong(t *testing.T) {
	ws, c, a, h := withSpace(t)
	tab := ok[Tab](t)(a.NewFile(node(t, a, "network"), "Switch notes", "note"))
	if tab.Name != "Switch notes.md" || tab.Title != "Switch notes" || !tab.InWorkspace {
		t.Fatalf("%+v", tab)
	}
	if _, err := a.NewFile(node(t, a, "network"), "Switch notes.md", "blank"); err != workspace.ErrExists {
		t.Fatalf("replaced a file: %v", err)
	}
	ok[Text](t)(a.Edit(tab.ID))
	save(t, a, tab.ID, "# v2\n", SaveOptions{}, "saved") // no question inside the workspace
	ok[Tab](t)(a.Star(tab.ID, true))
	ok[Text](t)(a.Edit(tab.ID))
	a.Draft(tab.ID, "# not saved\n", 1)

	if err := a.Rename(node(t, a, "network/Switch notes.md"), "Switches"); err != nil {
		t.Fatal(err)
	}
	if err := a.Rename(node(t, a, "network"), "Net"); err != nil {
		t.Fatal(err)
	}
	if err := a.Move(node(t, a, "Net/Switches.md"), node(t, a, "Net/deep")); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(ws, "Net", "deep", "Switches.md")
	v := ok[Tab](t)(c.view(tab.ID))
	if v.Path != want || !v.Starred || !v.Unsaved || h.count(EventTab) < 3 {
		t.Fatalf("%+v", v)
	}
	if vs, _ := a.History(tab.ID); len(vs) != 2 {
		t.Fatalf("history was lost: %d", len(vs))
	}
	save(t, a, tab.ID, "# v3\n", SaveOptions{}, "saved")
	if get(t, want) != "# v3\n" {
		t.Fatal("saved somewhere else")
	}
	s := a.Workspace()
	if s.Recent[0].Name != "Switches.md" || s.Recent[0].Dir != filepath.Dir(want) || !s.Recent[0].Starred {
		t.Fatalf("%+v", s.Recent)
	}
	if err := a.Move(node(t, a, "Net"), node(t, a, "Net/deep")); err != workspace.ErrInside {
		t.Fatalf("a folder moved into itself: %v", err)
	}
	put(t, filepath.Join(ws, "Switches.md"), "other")
	c.rescan()
	if err := a.Move(node(t, a, "Switches.md"), node(t, a, "Net/deep")); err != workspace.ErrExists || get(t, want) != "# v3\n" {
		t.Fatalf("a move replaced a file: %v", err)
	}
	if err := a.Rename(node(t, a, "README.md"), "readme.md"); err != nil {
		t.Fatalf("change of case: %v", err)
	}
}

func TestDeleteAndRestore(t *testing.T) {
	ws, c, a, h := withSpace(t)
	p := filepath.Join(ws, "network", "vpn.md")
	text := get(t, p)
	tab := ok[Tab](t)(a.OpenNode(node(t, a, "network/vpn.md")))
	ok[Text](t)(a.Edit(tab.ID))
	a.Draft(tab.ID, "typed", 1)
	if a.Delete(node(t, a, "network/vpn.md")) == nil {
		t.Fatal("deleted a file with unsaved text")
	}
	a.Discard(tab.ID)
	if err := a.Delete(node(t, a, "network")); err != workspace.ErrNotEmpty {
		t.Fatalf("a full folder: %v", err)
	}
	if err := a.Delete(node(t, a, "network/vpn.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err == nil || h.count(EventGone) != 1 {
		t.Fatal("still there")
	}
	for _, r := range a.Workspace().Recent {
		if r.Name == "vpn.md" {
			t.Error("a deleted file is in the recent list")
		}
	}
	items := a.Trash()
	if len(items) != 1 || items[0].Name != "vpn.md" {
		t.Fatalf("%+v", items)
	}
	// Someone made a new file in its place: both must survive.
	put(t, p, "new\n")
	back := ok[Tab](t)(a.TrashRestore(items[0].ID))
	if get(t, p) != "new\n" || back.Path != filepath.Join(ws, "vpn.md") || get(t, back.Path) != text {
		t.Fatalf("restored to %s", back.Path)
	}
	if len(a.Trash()) != 0 {
		t.Error("still in the trash")
	}
	// Back to where it was, folder included.
	a.Close(back.ID)
	put(t, filepath.Join(ws, "old", "x.md"), "x\n")
	c.rescan()
	if err := a.Delete(node(t, a, "old/x.md")); err != nil {
		t.Fatal(err)
	}
	if err := a.Delete(node(t, a, "old")); err != nil {
		t.Fatalf("an empty folder: %v", err)
	}
	back = ok[Tab](t)(a.TrashRestore(a.Trash()[0].ID))
	if back.Path != filepath.Join(ws, "old", "x.md") {
		t.Fatalf("restored to %s", back.Path)
	}
	// Najm's folder can't be written: nothing is deleted.
	good := c.trash
	c.trash = trash.New(nil) // what a folder that can't be used looks like
	defer func() { c.trash = good }()
	if err := a.Delete(node(t, a, "old/x.md")); err == nil {
		t.Error("deleted without a trash to put it in")
	}
	if get(t, back.Path) != "x\n" {
		t.Fatal("deleted without a copy")
	}
}

func TestSaveToWorkspaceLeavesTheOriginal(t *testing.T) {
	dir, _, _, _ := setup(t)
	ws, c, a, _ := withSpace(t)
	p := put(t, filepath.Join(dir, "README.md"), "# Downloaded\n")
	tab := openTab(t, c, p)
	r, err := a.SaveToWorkspace(tab.ID, "", false, false)
	if err != nil || r.Tab.Path != filepath.Join(ws, "README (2).md") || get(t, r.Tab.Path) != "# Downloaded\n" {
		t.Fatalf("%+v %v", r, err)
	}
	ok[Text](t)(a.Edit(tab.ID))
	a.Draft(tab.ID, "# Mine\n", 1)
	r, err = a.SaveToWorkspace(tab.ID, "# Mine\n", true, false)
	if err != nil || get(t, r.Tab.Path) != "# Mine\n" || get(t, p) != "# Downloaded\n" {
		t.Fatalf("%+v %v", r, err)
	}
	if v, _ := c.view(tab.ID); v.Unsaved {
		t.Error("the original still has unsaved text")
	}
	r, err = a.SaveToWorkspace(tab.ID, "set psksecret Example-One-1\n", true, false)
	if err != nil || r.Kind != "secrets" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestChangesFromOutsideAreNoticed(t *testing.T) {
	ws, _, a, h := withSpace(t)
	tab := ok[Tab](t)(a.OpenNode(node(t, a, "network/vpn.md")))
	time.Sleep(50 * time.Millisecond)
	trees := h.count(EventTree)
	put(t, filepath.Join(ws, "network", "vpn.md"), "# Changed with another program, needle\n")
	put(t, filepath.Join(ws, "new.md"), "# New\n")
	until := time.Now().Add(15 * time.Second)
	for h.count(EventDisk) == 0 || h.count(EventTree) == trees {
		if time.Now().After(until) {
			t.Fatalf("not noticed: %v", h.events)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if v := ok[Tab](t)(a.Reload(tab.ID)); !strings.Contains(v.HTML, "needle") {
		t.Error("old text")
	}
	hits, err := a.Search("NEEDLE")
	if err != nil || len(hits) != 1 || hits[0].ID != node(t, a, "network/vpn.md") {
		t.Errorf("%+v %v", hits, err)
	}
}

func TestWorkspaceIsRemembered(t *testing.T) {
	ws, c, _, _ := withSpace(t)
	c2, a2, _ := restart(t, c)
	if s := a2.Workspace(); s.Dir != ws {
		t.Fatalf("%+v", s)
	}
	os.WriteFile(filepath.Join(c2.data.Path(), "state.json"), []byte("{damaged"), 0o600)
	c3, a3, _ := restart(t, c2)
	if s := a3.Workspace(); s.Dir != "" {
		t.Fatalf("%+v", s)
	}
	if !c3.data.Exists("state-damaged.json") {
		t.Error("the damaged file was not set aside")
	}
}
