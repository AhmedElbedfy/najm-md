package shell

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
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

// DarkMode says whether this user has apps in dark mode in Windows. The window
// starts in that color, so it doesn't flash before the page is drawn.
func DarkMode() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `SOFTWARE\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	light, _, err := k.GetIntegerValue("AppsUseLightTheme")
	return err == nil && light == 0
}
