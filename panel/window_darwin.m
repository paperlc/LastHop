//go:build darwin && cgo

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

static NSString *gURL = nil;
static NSString *gTitle = nil;
static int gWidth = 1180;
static int gHeight = 760;
static NSWindow *gWindow = nil;
static WKWebView *gWeb = nil;
static BOOL gAllowClose = NO;
static BOOL gCloseCheckRunning = NO;
static NSApplication *gApp = nil;
static id gDelegate = nil;
static BOOL gPendingFocus = NO;

@interface LastHopDelegate : NSObject <NSApplicationDelegate, NSWindowDelegate, WKNavigationDelegate>
@end

@implementation LastHopDelegate

- (void)buildMenu {
    NSString *name = [[NSBundle mainBundle] objectForInfoDictionaryKey:@"CFBundleName"];
    if (name.length == 0) {
        name = [[NSProcessInfo processInfo] processName];
    }

    NSMenu *menubar = [[NSMenu alloc] init];

    NSMenuItem *appItem = [[NSMenuItem alloc] init];
    [menubar addItem:appItem];
    NSMenu *appMenu = [[NSMenu alloc] initWithTitle:name];
    [appMenu addItemWithTitle:[@"关于 " stringByAppendingString:name] action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""];
    [appMenu addItem:[NSMenuItem separatorItem]];
    [appMenu addItemWithTitle:[@"隐藏 " stringByAppendingString:name] action:@selector(hide:) keyEquivalent:@"h"];
    NSMenuItem *hideOthers = [appMenu addItemWithTitle:@"隐藏其他" action:@selector(hideOtherApplications:) keyEquivalent:@"h"];
    [hideOthers setKeyEquivalentModifierMask:NSEventModifierFlagCommand | NSEventModifierFlagOption];
    [appMenu addItemWithTitle:@"全部显示" action:@selector(unhideAllApplications:) keyEquivalent:@""];
    [appMenu addItem:[NSMenuItem separatorItem]];
    [appMenu addItemWithTitle:[@"退出 " stringByAppendingString:name] action:@selector(terminate:) keyEquivalent:@"q"];
    [appItem setSubmenu:appMenu];

    NSMenuItem *editItem = [[NSMenuItem alloc] init];
    [menubar addItem:editItem];
    NSMenu *editMenu = [[NSMenu alloc] initWithTitle:@"编辑"];
    [editMenu addItemWithTitle:@"撤销" action:@selector(undo:) keyEquivalent:@"z"];
    NSMenuItem *redo = [editMenu addItemWithTitle:@"重做" action:@selector(redo:) keyEquivalent:@"z"];
    [redo setKeyEquivalentModifierMask:NSEventModifierFlagCommand | NSEventModifierFlagShift];
    [editMenu addItem:[NSMenuItem separatorItem]];
    [editMenu addItemWithTitle:@"剪切" action:@selector(cut:) keyEquivalent:@"x"];
    [editMenu addItemWithTitle:@"复制" action:@selector(copy:) keyEquivalent:@"c"];
    [editMenu addItemWithTitle:@"粘贴" action:@selector(paste:) keyEquivalent:@"v"];
    [editMenu addItemWithTitle:@"全选" action:@selector(selectAll:) keyEquivalent:@"a"];
    [editItem setSubmenu:editMenu];

    NSMenuItem *windowItem = [[NSMenuItem alloc] init];
    [menubar addItem:windowItem];
    NSMenu *windowMenu = [[NSMenu alloc] initWithTitle:@"窗口"];
    [windowMenu addItemWithTitle:@"最小化" action:@selector(performMiniaturize:) keyEquivalent:@"m"];
    [windowMenu addItemWithTitle:@"缩放" action:@selector(performZoom:) keyEquivalent:@""];
    [windowMenu addItem:[NSMenuItem separatorItem]];
    [windowMenu addItemWithTitle:@"关闭窗口" action:@selector(performClose:) keyEquivalent:@"w"];
    [windowItem setSubmenu:windowMenu];

    [NSApp setMainMenu:menubar];
    [NSApp setWindowsMenu:windowMenu];
}

- (void)applicationDidFinishLaunching:(NSNotification *)notification {
    [self buildMenu];

    NSRect frame = NSMakeRect(0, 0, gWidth, gHeight);
    NSWindowStyleMask style = NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                              NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable;
    gWindow = [[NSWindow alloc] initWithContentRect:frame styleMask:style backing:NSBackingStoreBuffered defer:NO];
    [gWindow setTitle:gTitle];
    [gWindow setMinSize:NSMakeSize(940, 600)];
    [gWindow setFrameAutosaveName:@"LastHopPanel"];
    if (![gWindow setFrameUsingName:@"LastHopPanel"]) {
        [gWindow center];
    }
    [gWindow setDelegate:self];
    [gWindow setReleasedWhenClosed:NO];

    WKWebViewConfiguration *config = [[WKWebViewConfiguration alloc] init];
    WKWebView *web = [[WKWebView alloc] initWithFrame:[[gWindow contentView] bounds] configuration:config];
    [web setAutoresizingMask:NSViewWidthSizable | NSViewHeightSizable];
    [web setNavigationDelegate:self];
    [gWindow setContentView:web];
    gWeb = web;
    [gWindow makeKeyAndOrderFront:nil];
    [NSApp activateIgnoringOtherApps:YES];
    gPendingFocus = NO;

    NSURL *url = [NSURL URLWithString:gURL];
    if (url != nil) {
        [web loadRequest:[NSURLRequest requestWithURL:url]];
    }
}

- (void)stopApp {
    [gApp stop:nil];
    NSEvent *event = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
                                        location:NSZeroPoint
                                   modifierFlags:0
                                       timestamp:0
                                    windowNumber:0
                                         context:nil
                                         subtype:0
                                           data1:0
                                           data2:0];
    [gApp postEvent:event atStart:YES];
}

- (void)windowWillClose:(NSNotification *)notification {
    [self stopApp];
}

// The UI derives its dirty flag and stores it on window.__lasthopDirty. Close
// requests run asynchronously because evaluateJavaScript cannot block the UI
// thread without deadlocking it; confirmed closes set gAllowClose.
- (void)closeWithConfirmation:(void (^)(void))closeAction {
    if (gAllowClose) {
        closeAction();
        return;
    }
    if (gCloseCheckRunning) {
        return;
    }
    gCloseCheckRunning = YES;
    void (^handleDirty)(BOOL) = ^(BOOL dirty) {
        gCloseCheckRunning = NO;
        if (!dirty) {
            gAllowClose = YES;
            closeAction();
            return;
        }
        NSAlert *alert = [[NSAlert alloc] init];
        [alert setMessageText:@"有未保存的更改"];
        [alert setInformativeText:@"现在关闭将丢失尚未保存的出口配置修改。"];
        [alert addButtonWithTitle:@"仍然关闭"];
        [alert addButtonWithTitle:@"继续编辑"];
        [alert beginSheetModalForWindow:gWindow completionHandler:^(NSModalResponse response) {
            if (response == NSAlertFirstButtonReturn) {
                gAllowClose = YES;
                closeAction();
            }
        }];
    };
    if (gWeb == nil) {
        handleDirty(NO);
        return;
    }
    [gWeb evaluateJavaScript:@"window.__lasthopDirty === true" completionHandler:^(id result, NSError *error) {
        dispatch_async(dispatch_get_main_queue(), ^{
            BOOL dirty = error == nil && [result isKindOfClass:[NSNumber class]] && [result boolValue];
            handleDirty(dirty);
        });
    }];
}

- (BOOL)windowShouldClose:(NSWindow *)sender {
    if (gAllowClose) {
        return YES;
    }
    [self closeWithConfirmation:^{
        [gWindow close];
    }];
    return NO;
}

- (NSApplicationTerminateReply)applicationShouldTerminate:(NSApplication *)sender {
    if (gAllowClose) {
        [self stopApp];
        return NSTerminateCancel;
    }
    [self closeWithConfirmation:^{
        [self stopApp];
    }];
    return NSTerminateCancel;
}

- (BOOL)applicationSupportsSecureRestorableState:(NSApplication *)app {
    return YES;
}

- (void)webView:(WKWebView *)webView
    decidePolicyForNavigationAction:(WKNavigationAction *)navigationAction
                    decisionHandler:(void (^)(WKNavigationActionPolicy))decisionHandler {
    NSURL *url = [[navigationAction request] URL];
    BOOL local = [[url scheme] isEqualToString:@"http"] && [[url host] isEqualToString:@"127.0.0.1"];
    decisionHandler(local ? WKNavigationActionPolicyAllow : WKNavigationActionPolicyCancel);
}

@end

int lasthop_darwin_run(const char *url, const char *title, int width, int height) {
    @autoreleasepool {
        gURL = [NSString stringWithUTF8String:url];
        gTitle = [NSString stringWithUTF8String:title];
        gWidth = width;
        gHeight = height;

        gApp = [NSApplication sharedApplication];
        [gApp setActivationPolicy:NSApplicationActivationPolicyRegular];
        LastHopDelegate *delegate = [[LastHopDelegate alloc] init];
        gDelegate = delegate;
        [gApp setDelegate:delegate];
        [gApp run];
        return 0;
    }
}

void lasthop_darwin_focus(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (gWindow == nil) {
            gPendingFocus = YES;
            return;
        }
        if ([gWindow isMiniaturized]) {
            [gWindow deminiaturize:nil];
        }
        [gApp activateIgnoringOtherApps:YES];
        [gWindow makeKeyAndOrderFront:nil];
    });
}
