package shell

import (
	"golang.org/x/sys/windows"
)

var wtsRegister = windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSRegisterSessionNotification")

// WatchSession asks Windows to tell a window when the session is locked.
// Messages about sleep come without asking.
func WatchSession(hwnd uintptr) error {
	if err := wtsRegister.Find(); err != nil {
		return err
	}
	const thisSession = 0
	if ok, _, err := wtsRegister.Call(hwnd, thisSession); ok == 0 {
		return err
	}
	return nil
}
