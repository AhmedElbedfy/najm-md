package winsetup

import (
	"os"
	"path/filepath"
)

// instanceID is what the running Najm and a second launch agree on.
const instanceID = "io.github.ahmedelbedfy.najm"

// Home says where this copy of Najm keeps its own folder, and which ID its
// launches share, so that a second launch reaches the right window.
type Home struct {
	Dir string
	ID  string
}

// FindHome works out the Home of the running copy.
func FindHome() (Home, error) {
	roaming, err := os.UserConfigDir()
	if err != nil {
		return Home{}, err
	}
	return home(packageFamily(), roaming, os.Getenv("LOCALAPPDATA")), nil
}

// home: the installed and the portable copy share %APPDATA%\Najm and one ID.
//
// A copy from the Microsoft Store has both to itself. Windows would quietly
// give it a private copy of %APPDATA%\Najm anyway, so the key of the shared ID
// could differ from the other copy's, and opening a file would fail while both
// are installed. LocalCache is the part of a package's folder that Windows
// leaves out of its backups: history can hold readable text.
func home(family, roaming, local string) Home {
	if family == "" || local == "" {
		return Home{Dir: filepath.Join(roaming, "Najm"), ID: instanceID}
	}
	return Home{
		Dir: filepath.Join(local, "Packages", family, "LocalCache", "Najm"),
		ID:  instanceID + "." + family,
	}
}
