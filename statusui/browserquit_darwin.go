//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

// The observer belongs to the signed-in user's status app. AppKit delivers
// launches on the main queue and lets browsers handle unsaved work normally.
extern int guardShouldQuit(char *path, char *identifier);
static id browserObserver;

static void requestBrowserQuit(NSRunningApplication *app) {
    if (app.activationPolicy == NSApplicationActivationPolicyRegular &&
        app.bundleURL && app.bundleIdentifier &&
        guardShouldQuit((char *)app.bundleURL.fileSystemRepresentation, (char *)app.bundleIdentifier.UTF8String)) {
        [app terminate];
    }
}

static int watchBrowserQuit(int enabled) {
    void (^update)(void) = ^{
        NSNotificationCenter *center = NSWorkspace.sharedWorkspace.notificationCenter;
        if (!enabled) {
            if (browserObserver) [center removeObserver:browserObserver];
            browserObserver = nil;
        } else if (!browserObserver) {
            browserObserver = [center addObserverForName:NSWorkspaceDidLaunchApplicationNotification
                object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *event) {
                    if (browserObserver) requestBrowserQuit(event.userInfo[NSWorkspaceApplicationKey]);
                }];
            if (browserObserver) {
                for (NSRunningApplication *app in NSWorkspace.sharedWorkspace.runningApplications) {
                    requestBrowserQuit(app);
                }
            }
        }
    };
    if (NSThread.isMainThread) update();
    else dispatch_sync(dispatch_get_main_queue(), update);
    return browserObserver != nil;
}
*/
import "C"

const browserQuitAvailable = true

func watchBrowserQuit(on bool) bool {
	if on {
		return C.watchBrowserQuit(1) != 0
	}
	return C.watchBrowserQuit(0) != 0
}
