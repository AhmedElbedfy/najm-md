package shell

// Windows messages that tell Najm to lock open files.
const (
	wmPowerBroadcast   = 0x0218
	wmWTSSessionChange = 0x02B1
)

// LockReason says whether a Windows message means that nobody should see the
// screen now: "windows" (Windows was locked, or another user or a remote
// session took over) or "sleep". It is "" for every other message.
func LockReason(msg uint32, wParam uintptr) string {
	switch msg {
	case wmWTSSessionChange:
		switch wParam {
		case 0x2, 0x4, 0x6, 0x7: // console disconnect, remote disconnect, sign-out, lock
			return "windows"
		}
	case wmPowerBroadcast:
		switch wParam {
		case 0x4, 0x7, 0x12: // going to sleep, and waking up in case there was no time before
			return "sleep"
		}
	}
	return ""
}
