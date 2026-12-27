package crash

import "testing"

type store struct{ pad [64]byte; f func() int }

//go:noinline
func (s *store) call() int { return s.f() }

// A nil access that is recovered, on many small stacks. No Najm code.
func TestNilAccess(t *testing.T) {
	for i := 0; i < 20000; i++ {
		done := make(chan bool)
		go func() {
			defer close(done)
			defer func() { _ = recover() }()
			var s *store
			s.call()
		}()
		<-done
	}
}
