package workspace

import "time"

// Watch calls changed after something in dir changed, a moment after the last
// change so one save is one call. The call is only a hint: the caller lists
// the folder again and compares. stop ends it.
func Watch(dir string, stop <-chan struct{}, changed func()) {
	hint := make(chan struct{}, 1)
	go notify(dir, stop, hint)
	go func() {
		var timer <-chan time.Time
		for {
			select {
			case <-stop:
				return
			case <-hint:
				timer = time.After(300 * time.Millisecond)
			case <-timer:
				timer = nil
				changed()
			}
		}
	}()
}

// poll hints every so often, where Windows can't tell Najm about changes
// (some network shares) and on other systems.
func poll(every time.Duration, stop <-chan struct{}, hint chan<- struct{}) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			send(hint)
		}
	}
}

func send(hint chan<- struct{}) {
	select {
	case hint <- struct{}{}:
	default:
	}
}
