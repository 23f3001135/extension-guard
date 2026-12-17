// Exercise the real timer against a simulated workspace. No installed apps
// are enumerated or sent quit requests by this test.
#import <AppKit/AppKit.h>
#include <assert.h>

@interface TestBrowser : NSObject
@property(getter=isFinishedLaunching) BOOL finishedLaunching;
@property NSInteger requests;
@end

@implementation TestBrowser
- (NSInteger)activationPolicy { return NSApplicationActivationPolicyRegular; }
- (BOOL)isTerminated { return NO; }
- (NSURL *)bundleURL { return [NSURL fileURLWithPath:@"/Example.app"]; }
- (NSString *)bundleIdentifier { return @"org.example.browser"; }
- (BOOL)terminate { self.requests++; return YES; }
@end

static NSArray *running;
@interface TestWorkspace : NSObject
+ (instancetype)sharedWorkspace;
- (NSNotificationCenter *)notificationCenter;
- (NSArray *)runningApplications;
@end
@implementation TestWorkspace
+ (instancetype)sharedWorkspace {
    static TestWorkspace *workspace;
    if (!workspace) workspace = [TestWorkspace new];
    return workspace;
}
- (NSNotificationCenter *)notificationCenter { return NSNotificationCenter.defaultCenter; }
- (NSArray *)runningApplications { return running; }
@end

int guardShouldQuit(char *path, char *identifier) {
    return strcmp(identifier, "org.example.browser") == 0;
}

#define NSWorkspace TestWorkspace
#include "browserquit.h"

static void tick(void) {
    [NSRunLoop.mainRunLoop runUntilDate:[NSDate dateWithTimeIntervalSinceNow:1.3]];
}

int main(void) {
    @autoreleasepool {
        TestBrowser *first = [TestBrowser new];
        first.finishedLaunching = YES;
        running = @[first];
        assert(watchBrowserQuit(1));
        assert(first.requests == 1);
        tick();
        assert(first.requests == 1);
        TestBrowser *second = [TestBrowser new];
        running = @[second];
        tick();
        assert(second.requests == 0);
        second.finishedLaunching = YES;
        tick();
        assert(second.requests == 1);
        void (^activate)(void) = ^{
            [NSNotificationCenter.defaultCenter
                postNotificationName:NSWorkspaceDidActivateApplicationNotification
                object:nil userInfo:@{NSWorkspaceApplicationKey: second}];
        };
        activate();
        assert(second.requests == 2);
        assert(!watchBrowserQuit(0));
        activate();
        assert(second.requests == 2);
        assert(watchBrowserQuit(1));
        activate();
        assert(second.requests == 4);
        assert(!watchBrowserQuit(0));
        TestBrowser *third = [TestBrowser new];
        third.finishedLaunching = YES;
        running = @[third];
        tick();
        assert(third.requests == 0);
    }
    return 0;
}
