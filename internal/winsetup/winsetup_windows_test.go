package winsetup

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// scratch is a throwaway key, so the test never touches real associations.
func scratch(t *testing.T) string {
	t.Helper()
	path := fmt.Sprintf(`Software\NajmTest-%d-%s`, os.Getpid(), t.Name())
	t.Cleanup(func() {
		if err := deleteTree(registry.CURRENT_USER, path); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	})
	return path
}

func set(t *testing.T, path, name, value string) {
	t.Helper()
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	if err := k.SetStringValue(name, value); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	return true
}

func hasValue(t *testing.T, path, name string) bool {
	t.Helper()
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetValue(name, nil)
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

func TestDropOpenWithKeepsOtherApps(t *testing.T) {
	c := scratch(t)
	const old = `"C:\Users\sam\Najm\najm.exe" "%1"`
	set(t, c+`\Najm.Markdown`, "", "Markdown document")
	set(t, c+`\Najm.Markdown\shell\open\command`, "", old)
	set(t, c+`\Applications\najm.exe\shell\open\command`, "", old)
	set(t, c+`\Applications\najm.exe\SupportedTypes`, ".md", "")
	set(t, c+`\Applications\other.exe\shell\open\command`, "", "other")
	for _, ext := range []string{".md", ".markdown", ".enc"} {
		set(t, c+`\`+ext, "", "Other.Markdown")
		set(t, c+`\`+ext+`\OpenWithProgids`, "Najm.Markdown", "")
		set(t, c+`\`+ext+`\OpenWithProgids`, "Other.Markdown", "")
	}

	got, err := dropOpenWith(registry.CURRENT_USER, c)
	if err != nil || got != old {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, gone := range []string{`\Najm.Markdown`, `\Applications\najm.exe`} {
		if exists(c + gone) {
			t.Errorf("%s is still there", gone)
		}
	}
	if !exists(c + `\Applications\other.exe\shell\open\command`) {
		t.Error("another app's entry was removed")
	}
	for _, ext := range []string{".md", ".markdown", ".enc"} {
		p := c + `\` + ext + `\OpenWithProgids`
		if hasValue(t, p, "Najm.Markdown") {
			t.Errorf("%s still lists Najm", ext)
		}
		if !hasValue(t, p, "Other.Markdown") || readString(registry.CURRENT_USER, c+`\`+ext, "", 0) != "Other.Markdown" {
			t.Errorf("%s lost another app's entry", ext)
		}
	}

	// Nothing left: the next start does nothing.
	if got, err := dropOpenWith(registry.CURRENT_USER, c); got != "" || err != nil {
		t.Errorf("second run: %q, %v", got, err)
	}
}

func TestPortableCopyKeepsItsEntries(t *testing.T) {
	// The test binary is never the installed Najm, so nothing may change.
	if got, err := DropPortableOpenWith(); got != "" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
}
