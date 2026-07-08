//go:build darwin

package main

/*
#cgo darwin LDFLAGS: -framework Cocoa
void installposeidonixSystemQuitHook(void);
*/
import "C"

import "sync"

var installSystemQuitHookOnce sync.Once

func installSystemQuitHook() {
	installSystemQuitHookOnce.Do(func() {
		C.installposeidonixSystemQuitHook()
	})
}

//export poseidonixMarkSystemQuit
func poseidonixMarkSystemQuit() {
	markSystemQuitRequested()
}
