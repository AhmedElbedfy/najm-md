package winsetup

import (
	"strings"
	"testing"
)

func TestSamePath(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{`C:\Program Files\Najm\najm.exe`, `c:\program files\najm\NAJM.EXE`, true},
		{`C:\Program Files\Najm\najm.exe`, `C:/Program Files/Najm/najm.exe`, true},
		{`C:\Program Files\Najm\najm.exe`, `C:\Users\sam\Najm\najm.exe`, false},
		{`C:\Program Files\Najm\najm.exe`, `C:\Program Files\Najm\najm.exe.old`, false},
		{`C:\Program Files\Najm\najm.exe`, "", false}, // not installed by the MSI
		{"", "", false},
	} {
		if got := samePath(c.a, c.b); got != c.want {
			t.Errorf("samePath(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestNoWebView2SaysWhatToDo(t *testing.T) {
	for _, want := range []string{"WebView2 Runtime", "IT team", "Microsoft's website", "never downloads"} {
		if !strings.Contains(NoWebView2, want) {
			t.Errorf("message is missing %q", want)
		}
	}
}
