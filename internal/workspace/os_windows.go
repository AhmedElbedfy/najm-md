package workspace

import (
	"errors"
	"io/fs"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

// Suggested is Documents\Najm, wherever Windows keeps this user's Documents.
func Suggested() string {
	d, err := windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_DEFAULT)
	if err != nil || d == "" {
		return ""
	}
	return filepath.Join(d, "Najm")
}

func inUse(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}

// cloudOnly reports a file that OneDrive or a similar tool keeps online.
func cloudOnly(info fs.FileInfo) bool {
	const recallOnDataAccess = 0x00400000
	d, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && d.FileAttributes&(recallOnDataAccess|windows.FILE_ATTRIBUTE_OFFLINE) != 0
}
