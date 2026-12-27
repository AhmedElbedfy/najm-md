//go:build !windows

package workspace

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Suggested is Documents/Najm in the home folder.
func Suggested() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(h, "Documents", "Najm")
}

func inUse(error) bool { return false }

func cloudOnly(fs.FileInfo) bool { return false }
