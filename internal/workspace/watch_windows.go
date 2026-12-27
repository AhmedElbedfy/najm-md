package workspace

import (
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// notify asks Windows for changes anywhere under dir. What changed is not
// read: the names Windows reports are never used as paths.
func notify(dir string, stop <-chan struct{}, hint chan<- struct{}) {
	if !watchTree(dir, stop, hint) {
		send(hint)
		poll(10*time.Second, stop, hint)
	}
}

// watchTree returns true when stop ended it, false when Windows can't watch.
func watchTree(dir string, stop <-chan struct{}, hint chan<- struct{}) bool {
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return false
	}
	// Sharing delete lets Explorer rename or delete what is inside.
	h, err := windows.CreateFile(p, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	done, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(done) }()
	quit, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return false
	}
	// quit is closed by the goroutine that signals it, or here if we leave first.
	left := make(chan struct{})
	go func() {
		select {
		case <-stop:
			_ = windows.SetEvent(quit)
			<-left
		case <-left:
		}
		_ = windows.CloseHandle(quit)
	}()
	defer close(left)

	const mask = windows.FILE_NOTIFY_CHANGE_FILE_NAME | windows.FILE_NOTIFY_CHANGE_DIR_NAME |
		windows.FILE_NOTIFY_CHANGE_SIZE | windows.FILE_NOTIFY_CHANGE_LAST_WRITE
	// Windows writes to both while this goroutine waits, so they must stay
	// where they are: pinned, which also keeps them off the stack. Go moves
	// stacks, and Windows would go on writing to the old place.
	req := &struct {
		ov  windows.Overlapped
		buf [16 << 10]uint32 // DWORD aligned; 64 KB is the most a share takes
	}{}
	var pin runtime.Pinner
	pin.Pin(req)
	defer pin.Unpin()
	ov := &req.ov
	for {
		*ov = windows.Overlapped{HEvent: done}
		if err := windows.ResetEvent(done); err != nil {
			return false
		}
		if err := windows.ReadDirectoryChanges(h, (*byte)(unsafe.Pointer(&req.buf[0])), uint32(len(req.buf)*4), true, mask, nil, ov, 0); err != nil {
			return false
		}
		which, err := windows.WaitForMultipleObjects([]windows.Handle{quit, done}, false, windows.INFINITE)
		var n uint32
		if err != nil || which == windows.WAIT_OBJECT_0 {
			// Windows may still write to req until the request is over.
			_ = windows.CancelIoEx(h, ov)
			_ = windows.GetOverlappedResult(h, ov, &n, true)
			return err == nil
		}
		if err := windows.GetOverlappedResult(h, ov, &n, true); err != nil {
			return false
		}
		send(hint) // n is 0 when there were too many changes to list: look anyway
	}
}
