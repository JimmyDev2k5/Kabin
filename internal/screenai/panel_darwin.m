#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import "guide_darwin.h"

// A non-activating panel keeps the source application in front of the workspace.
@interface KabinScreenWindow : NSPanel
@end
@implementation KabinScreenWindow
- (BOOL)canBecomeKeyWindow { return YES; }
- (BOOL)canBecomeMainWindow { return NO; }
- (void)sendEvent:(NSEvent *)event {
    NSPoint p = event.locationInWindow;
    if (event.type == NSEventTypeLeftMouseDown && self.frame.size.width == 56) {
        // Distinguish a click to expand from dragging the small Kabin icon.
        NSEvent *next = [self nextEventMatchingMask:NSEventMaskLeftMouseDragged|NSEventMaskLeftMouseUp
            untilDate:[NSDate dateWithTimeIntervalSinceNow:0.35] inMode:NSEventTrackingRunLoopMode dequeue:NO];
        if (next.type == NSEventTypeLeftMouseDragged) {
            [self performWindowDragWithEvent:event];
            return;
        }
    }
    if (event.type == NSEventTypeLeftMouseDown && self.frame.size.width > 100 &&
        p.y > self.frame.size.height - 46 && p.x > self.frame.size.width - 370 && p.x < self.frame.size.width - 90) {
        [self performWindowDragWithEvent:event];
        return;
    }
    [super sendEvent:event];
}
@end

static WKWebView *workspaceView(NSView *view) {
    if ([view isKindOfClass:WKWebView.class]) return (WKWebView *)view;
    for (NSView *child in view.subviews) {
        WKWebView *found = workspaceView(child);
        if (found) return found;
    }
    return nil;
}

@interface KabinScreenBridge : NSObject <WKNavigationDelegate, WKScriptMessageHandlerWithReply>
@property(retain) NSPanel *panel;
@property(retain) WKWebView *web;
@property(retain) WKWebView *host;
@property(copy) NSString *payload;
@property BOOL ready;
@property BOOL guiding;
@property(retain) KabinVisualGuide *guide;
@property CGFloat expandedHeight;
@end
static KabinScreenBridge *active;

@implementation KabinScreenBridge
- (void)finish {
    if (active != self) return;
    active = nil;
    [self.guide stop]; self.guide=nil;
    [self.panel orderOut:nil];
    self.web.navigationDelegate = nil;
    [self.web.configuration.userContentController removeScriptMessageHandlerForName:@"screen" contentWorld:WKContentWorld.pageWorld];
    [self.host evaluateJavaScript:@"window.dispatchEvent(new Event('screen-panel-closed'))" completionHandler:nil];
    self.web = nil;
    self.panel = nil;
    self.host = nil;
    self.payload = nil;
    [self autorelease];
}
- (void)resize:(CGFloat)height compact:(BOOL)compact split:(BOOL)split guide:(BOOL)guide {
    NSRect bounds = (self.panel.screen ?: NSScreen.mainScreen).visibleFrame;
    NSRect old = self.panel.frame;
    CGFloat w = compact ? 56 : MIN(split ? 1040 : 596, bounds.size.width - 24);
    // The first layout after expansion still uses the 56pt icon viewport.
    if (!compact && old.size.width == 56 && self.expandedHeight > 0)
        height = self.expandedHeight;
    if (!compact) self.expandedHeight = height;
    CGFloat h = compact ? 56 : MIN(MAX(height, 110), bounds.size.height - 24);
    if (!compact && guide) w = MIN(split ? 878 : 386, bounds.size.width - 24);
    // Keep the selection anchored as the answer opens when there is room.
    CGFloat origin = old.size.width <= 56 || compact || guide ? NSMaxX(old)-w : NSMinX(old);
    CGFloat x = MIN(MAX(origin, NSMinX(bounds)+12),NSMaxX(bounds)-w-12);
    // A split first renders in the narrow web view. Keep the current height
    // until ResizeObserver reports the new two-column layout.
    if (!guide && !self.guiding && !compact && old.size.width > 100 && w != old.size.width)
        h = MIN(old.size.height, bounds.size.height - 24);
    CGFloat y = MIN(MAX(NSMaxY(old)-h,NSMinY(bounds)),NSMaxY(bounds)-h);

    if (guide && !self.guiding) {
        x=NSMaxX(bounds)-w-12; y=NSMinY(bounds)+12;
    } else if (guide) {
        y=MIN(MAX(NSMinY(old),NSMinY(bounds)),NSMaxY(bounds)-h);
    }
    self.guiding=guide;
    [self.panel setFrame:NSMakeRect(x,y,w,h) display:YES];
    self.web.layer.cornerRadius = compact ? 28 : 20;
    [self.panel invalidateShadow];
    [self.guide avoidTarget];
    if (!self.panel.visible) {
        if (NSApp.hidden) [NSApp unhideWithoutActivation];
        [self.panel orderFrontRegardless];
        [self.panel makeKeyWindow];
        [self.panel makeFirstResponder:self.web];
    }
}
- (void)userContentController:(WKUserContentController *)controller didReceiveScriptMessage:(WKScriptMessage *)message replyHandler:(void (^)(id, NSString *))reply {
    if (active != self || !message.frameInfo.isMainFrame || ![message.body isKindOfClass:NSDictionary.class]) {
        reply(nil,@"Invalid panel"); return;
    }
    NSDictionary *body = message.body;
    NSString *op = body[@"op"];
    if ([op isEqual:@"ready"] && self.payload) {
        self.ready = YES;
        reply(self.payload,nil);
        self.payload = nil;
    } else if ([op isEqual:@"close"]) {
        reply(@YES,nil); [self finish];
    } else if ([op isEqual:@"size"]) {
        [self resize:[body[@"height"] doubleValue] compact:[body[@"compact"] boolValue] split:[body[@"split"] boolValue] guide:[body[@"guide"] boolValue]];
        reply(@YES,nil);
    } else if ([op hasPrefix:@"guide."]) {
        if (!self.guide) self.guide=[[[KabinVisualGuide alloc] initWithPanel:self.panel] autorelease];
        [self.guide handle:body reply:reply];
    } else if ([op isEqual:@"copy"] && [body[@"text"] isKindOfClass:NSString.class]) {
        [NSPasteboard.generalPasteboard clearContents];
        reply(@([NSPasteboard.generalPasteboard setString:body[@"text"] forType:NSPasteboardTypeString]),nil);
    } else {
        // The secondary WebView never gets the host's Wails message handler.
        [self.host callAsyncJavaScript:@"return await window.kabinScreenRequest(request)"
            arguments:@{@"request":body} inFrame:nil inContentWorld:WKContentWorld.pageWorld
            completionHandler:^(id value,NSError *err){reply(value,err ? @"Screen AI request failed" : nil);}];
    }
}
- (void)webView:(WKWebView *)webView decidePolicyForNavigationAction:(WKNavigationAction *)action decisionHandler:(void (^)(WKNavigationActionPolicy))decide {
    BOOL allow = action.targetFrame && (!action.targetFrame.isMainFrame ||
        (!self.ready && [action.request.URL.absoluteString isEqual:@"wails://wails/screen.html"]));
    decide(allow ? WKNavigationActionPolicyAllow : WKNavigationActionPolicyCancel);
}
- (void)webViewWebContentProcessDidTerminate:(WKWebView *)webView { [self finish]; }
@end

static int presentScreen(NSString *payload) {
    if (active) {
        if (NSApp.hidden) [NSApp unhideWithoutActivation];
        [active.panel makeKeyAndOrderFront:nil];
        [active.web evaluateJavaScript:@"window.dispatchEvent(new Event('screen-expand'))" completionHandler:nil];
        return 1;
    }
    if (!payload.length) return 0;
    WKWebView *host = nil;
    for (NSWindow *window in NSApp.windows) {
        host = workspaceView(window.contentView);
        if (host && [host.URL.scheme isEqual:@"wails"]) break;
        host = nil;
    }
    id<WKURLSchemeHandler> handler = [host.configuration urlSchemeHandlerForURLScheme:@"wails"];
    if (!handler) return 0;
    NSScreen *screen = NSScreen.mainScreen;
    for (NSScreen *candidate in NSScreen.screens)
        if (NSPointInRect(NSEvent.mouseLocation,candidate.frame)) screen = candidate;
    NSRect frame = screen.visibleFrame;
    NSRect rect = NSMakeRect(NSMidX(frame)-298,NSMidY(frame)-74,596,260);
    active = [KabinScreenBridge new];
    active.host = host;
    active.payload = payload;
    NSPanel *panel = [[KabinScreenWindow alloc] initWithContentRect:rect
        styleMask:NSWindowStyleMaskBorderless|NSWindowStyleMaskNonactivatingPanel
        backing:NSBackingStoreBuffered defer:NO];
    panel.title = @"Kabin Screen AI";
    panel.releasedWhenClosed = NO;
    panel.level = NSFloatingWindowLevel;
    panel.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces|NSWindowCollectionBehaviorFullScreenAuxiliary;
    panel.hidesOnDeactivate = NO;
    panel.opaque = NO;
    panel.backgroundColor = NSColor.clearColor;
    panel.hasShadow = NO;
    active.panel = panel;
    [panel release];
    WKWebViewConfiguration *config = [WKWebViewConfiguration new];
    [config setURLSchemeHandler:handler forURLScheme:@"wails"];
    [config.userContentController addScriptMessageHandlerWithReply:active contentWorld:WKContentWorld.pageWorld name:@"screen"];
    WKWebView *web = [[WKWebView alloc] initWithFrame:NSMakeRect(0,0,596,260) configuration:config];
    [config release];
    web.underPageBackgroundColor = NSColor.clearColor;
    // Let the original desktop show between the crop, prompt and answer.
    if ([web respondsToSelector:NSSelectorFromString(@"_setDrawsBackground:")])
        [web setValue:@NO forKey:@"drawsBackground"];
    web.navigationDelegate = active;
    web.wantsLayer = YES;
    web.layer.masksToBounds = YES;
    active.web = web;
    panel.contentView = web;
    [web release];
    [web loadRequest:[NSURLRequest requestWithURL:[NSURL URLWithString:@"wails://wails/screen.html"]]];
    KabinScreenBridge *opening = active;
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 6*NSEC_PER_SEC),dispatch_get_main_queue(),^{
        if (opening == active && !opening.panel.visible) {
            [opening.host evaluateJavaScript:@"window.dispatchEvent(new Event('screen-panel-failed'))" completionHandler:nil];
            [opening finish];
        }
    });
    return 1;
}
int kabinPanel(const char *payload) {
    __block int ok = 0;
    dispatch_sync(dispatch_get_main_queue(), ^{ok = presentScreen([NSString stringWithUTF8String:payload]);});
    return ok;
}

// Temporarily hide only the floating panel, preserving the application
// underneath it and the user's current Space.
int kabinCapturePanel(int hiding) {
    __block int found = 0;
    dispatch_sync(dispatch_get_main_queue(), ^{
        if (!active) return;
        found = 1;
        active.panel.ignoresMouseEvents = hiding != 0;
        active.panel.alphaValue = hiding ? 0 : 1;
        if (!hiding) [active.panel makeKeyAndOrderFront:nil];
    });
    return found;
}
