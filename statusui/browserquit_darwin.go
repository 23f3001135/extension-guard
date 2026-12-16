//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

#include "browserquit.h"
*/
import "C"

const browserQuitAvailable = true

func watchBrowserQuit(on bool) bool {
	if on {
		return C.watchBrowserQuit(1) != 0
	}
	return C.watchBrowserQuit(0) != 0
}
