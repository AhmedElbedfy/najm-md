package winsetup

import (
	"path/filepath"
	"testing"
)

func TestHome(t *testing.T) {
	roaming, local := filepath.Join("u", "Roaming"), filepath.Join("u", "Local")
	// The folder and ID of 1.0.0. Changing either would hide people's
	// history, favorites and unsaved text from them.
	usual := Home{filepath.Join(roaming, "Najm"), "io.github.ahmedelbedfy.najm"}
	if got := home("", roaming, local); got != usual {
		t.Errorf("installed or portable copy: %+v", got)
	}
	if got := home("Example.Najm_abc", roaming, ""); got != usual {
		t.Errorf("without a local folder: %+v", got)
	}
	store := home("Example.Najm_abc", roaming, local)
	want := Home{filepath.Join(local, "Packages", "Example.Najm_abc", "LocalCache", "Najm"), "io.github.ahmedelbedfy.najm.Example.Najm_abc"}
	if store != want {
		t.Errorf("Store copy: %+v", store)
	}
}

// The tests don't run from a Store package.
func TestNoPackage(t *testing.T) {
	if f := packageFamily(); f != "" {
		t.Errorf("package family %q", f)
	}
}
