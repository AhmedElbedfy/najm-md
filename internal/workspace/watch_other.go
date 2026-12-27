//go:build !windows

package workspace

import "time"

func notify(_ string, stop <-chan struct{}, hint chan<- struct{}) { poll(2*time.Second, stop, hint) }
