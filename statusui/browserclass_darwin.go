//go:build darwin && cgo

package main

import "C"

import "github.com/codepurse/extension-guard/internal/policy"

//export guardShouldQuit
func guardShouldQuit(path, identifier *C.char) C.int {
	if policy.ShouldQuitBrowser(C.GoString(path), C.GoString(identifier)) {
		return 1
	}
	return 0
}
