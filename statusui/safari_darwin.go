//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

// The observer belongs to the signed-in user's status app. AppKit delivers
// launches on the main queue and lets Safari handle unsaved work normally.
static id safariObserver;

static void requestSafariQuit(NSRunningApplication *app) {
    if ([app.bundleIdentifier isEqualToString:@"com.apple.Safari"]) {
        [app terminate];
    }
}

static int watchSafari(int enabled) {
    void (^update)(void) = ^{
        NSNotificationCenter *center = NSWorkspace.sharedWorkspace.notificationCenter;
        if (!enabled) {
            if (safariObserver) [center removeObserver:safariObserver];
            safariObserver = nil;
        } else if (!safariObserver) {
            safariObserver = [center addObserverForName:NSWorkspaceDidLaunchApplicationNotification
                object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *event) {
                    if (safariObserver) requestSafariQuit(event.userInfo[NSWorkspaceApplicationKey]);
                }];
            if (safariObserver) {
                for (NSRunningApplication *app in [NSRunningApplication runningApplicationsWithBundleIdentifier:@"com.apple.Safari"]) {
                    requestSafariQuit(app);
                }
            }
        }
    };
    if (NSThread.isMainThread) update();
    else dispatch_sync(dispatch_get_main_queue(), update);
    return safariObserver != nil;
}
*/
import "C"

const safariAvailable = true

func watchSafari(on bool) bool {
	if on {
		return C.watchSafari(1) != 0
	}
	return C.watchSafari(0) != 0
}
