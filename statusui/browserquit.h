#pragma once
#import <AppKit/AppKit.h>

extern int guardShouldQuit(char *path, char *identifier);

// Run on the main queue so AppKit refreshes the list between checks. A
// launch notification alone can arrive before the app is ready to quit.
static NSTimer *browserTimer;
static id activationObserver;
static NSMapTable *lastQuit;
static NSHashTable *excludedApps;

static void checkBrowsers(void) {
    for (NSRunningApplication *app in NSWorkspace.sharedWorkspace.runningApplications) {
        if (app.activationPolicy != NSApplicationActivationPolicyRegular ||
            !app.finishedLaunching || app.terminated || !app.bundleURL || !app.bundleIdentifier ||
            [excludedApps containsObject:app]) {
            continue;
        }
        // Key by running application, not bundle ID. A relaunched browser
        // must be checked immediately, even during the previous one's cooldown.
        NSDate *previous = [lastQuit objectForKey:app];
        if (previous && previous.timeIntervalSinceNow > -10) continue;
        if (guardShouldQuit((char *)app.bundleURL.fileSystemRepresentation,
                            (char *)app.bundleIdentifier.UTF8String)) {
            [lastQuit setObject:[NSDate date] forKey:app];
            [app terminate];
        } else {
            [excludedApps addObject:app];
        }
    }
}

static int watchBrowserQuit(int enabled) {
    __block int active = 0;
    void (^update)(void) = ^{
        if (!enabled) {
            if (activationObserver) {
                [NSWorkspace.sharedWorkspace.notificationCenter removeObserver:activationObserver];
                activationObserver = nil;
            }
            [browserTimer invalidate];
            browserTimer = nil;
            [lastQuit release];
            lastQuit = nil;
            [excludedApps release];
            excludedApps = nil;
        } else if (!browserTimer) {
            excludedApps = [[NSHashTable weakObjectsHashTable] retain];
            lastQuit = [[NSMapTable weakToStrongObjectsMapTable] retain];
            browserTimer = [NSTimer timerWithTimeInterval:1.0 repeats:YES block:^(NSTimer *timer) {
                if (timer == browserTimer) checkBrowsers();
            }];
            [NSRunLoop.mainRunLoop addTimer:browserTimer forMode:NSRunLoopCommonModes];
            // A new window can activate an existing process without a launch.
            activationObserver = [NSWorkspace.sharedWorkspace.notificationCenter
                addObserverForName:NSWorkspaceDidActivateApplicationNotification
                object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
                    if (!browserTimer) return;
                    NSRunningApplication *app = note.userInfo[NSWorkspaceApplicationKey];
                    if (app) {
                        [excludedApps removeObject:app];
                        [lastQuit removeObjectForKey:app];
                    }
                    checkBrowsers();
                }];
            checkBrowsers();
        }
        active = browserTimer.valid;
    };
    if (NSThread.isMainThread) update();
    else dispatch_sync(dispatch_get_main_queue(), update);
    return active;
}
