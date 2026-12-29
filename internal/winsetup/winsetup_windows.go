package winsetup

import (
	"errors"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	progID = "Najm.Markdown" // the same in register-open-with.ps1 and installer/najm.wxs
	appKey = `Applications\najm.exe`

	installKey   = `SOFTWARE\Najm` // written by the MSI
	installValue = "Program"
)

// Where the WebView2 Runtime, then Edge Beta, Dev and Canary, say they are
// installed. The same places, in the same order, as the WebView2 loader in
// Wails (internal/webview2/webviewloader): Najm must never refuse to start
// where Wails would have worked.
var webView2Keys = []string{
	`Software\Microsoft\EdgeUpdate\ClientState\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`,
	`Software\Microsoft\EdgeUpdate\ClientState\{2CD8A007-E189-409D-A2C8-9AF4EF3C72AA}`,
	`Software\Microsoft\EdgeUpdate\ClientState\{0D50BFEC-CD6A-4F9A-964C-C7416E3ACB10}`,
	`Software\Microsoft\EdgeUpdate\ClientState\{65C35B14-6C1D-4122-AC46-7148CC9D6497}`,
}

// HasWebView2 reports whether a WebView2 Runtime is installed, for the PC or
// for this user.
func HasWebView2() bool {
	for _, key := range webView2Keys {
		for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
			if v := readString(root, key, "EBWebView", registry.WOW64_32KEY); v != "" {
				return true
			}
		}
	}
	return false
}

// packageFamily is the name Windows gives the package this program runs from,
// or "" for a copy that didn't come from the Microsoft Store.
func packageFamily() string {
	ask := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCurrentPackageFamilyName")
	if ask.Find() != nil {
		return ""
	}
	const size = 256 // PACKAGE_FAMILY_NAME_MAX_LENGTH is 64
	var buf [size]uint16
	n := uint32(size)
	if r, _, _ := ask.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0]))); r != 0 {
		return "" // usually APPMODEL_ERROR_NO_PACKAGE
	}
	return windows.UTF16ToString(buf[:])
}

// Warn shows text in a plain Windows message box.
func Warn(text string) {
	t, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	title, _ := windows.UTF16PtrFromString("Najm")
	_, _ = windows.MessageBox(0, t, title, windows.MB_OK|windows.MB_ICONWARNING|windows.MB_SETFOREGROUND)
}

// DropPortableOpenWith removes the per-user "Open with" entries that
// register-open-with.ps1 made for a portable copy, when this Najm is the
// installed one. Windows prefers per-user entries, so they would keep opening
// files in the old copy, or in nothing once that copy is deleted. It returns
// the program they pointed to, or "" if there was nothing to do.
//
// The MSI does the same for the person who runs it. This covers everyone else
// on the PC, and a company push, where no user is signed in.
func DropPortableOpenWith() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if !samePath(exe, readString(registry.LOCAL_MACHINE, installKey, installValue, registry.WOW64_64KEY)) {
		return "", nil // a portable copy: its entries are its own
	}
	return dropOpenWith(registry.CURRENT_USER, `Software\Classes`)
}

func dropOpenWith(root registry.Key, classes string) (string, error) {
	old := readString(root, classes+`\`+progID+`\shell\open\command`, "", 0)
	if old == "" {
		old = readString(root, classes+`\`+appKey+`\shell\open\command`, "", 0)
	}
	if old == "" {
		return "", nil
	}
	errs := []error{
		deleteTree(root, classes+`\`+progID),
		deleteTree(root, classes+`\`+appKey),
	}
	for _, ext := range []string{".md", ".markdown", ".enc"} {
		errs = append(errs, deleteValue(root, classes+`\`+ext+`\OpenWithProgids`, progID))
	}
	notifyShell()
	return old, errors.Join(errs...)
}

func readString(root registry.Key, path, name string, view uint32) string {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE|view)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return s
}

func deleteValue(root registry.Key, path, name string) error {
	k, err := registry.OpenKey(root, path, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// deleteTree deletes a key and everything under it. A registry link is
// removed as a key, never followed: DeleteKey works on the name.
func deleteTree(root registry.Key, path string) error {
	k, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	subs, err := k.ReadSubKeyNames(-1)
	k.Close()
	if err != nil {
		return err
	}
	for _, s := range subs {
		if err := deleteTree(root, path+`\`+s); err != nil {
			return err
		}
	}
	return registry.DeleteKey(root, path)
}

// notifyShell tells Explorer that file associations changed.
func notifyShell() {
	const assocChanged = 0x08000000
	syscall.NewLazyDLL("shell32.dll").NewProc("SHChangeNotify").Call(assocChanged, 0, uintptr(unsafe.Pointer(nil)), uintptr(unsafe.Pointer(nil)))
}
