#import "guide_darwin.h"
#import <ScreenCaptureKit/ScreenCaptureKit.h>

@interface KabinGuideMark : NSView
@property NSRect target;
@property NSInteger step;
@end

@implementation KabinGuideMark
- (BOOL)isOpaque { return NO; }
- (void)drawRect:(NSRect)dirty {
    [[NSColor clearColor] setFill];
    NSRectFillUsingOperation(dirty, NSCompositingOperationCopy);
    NSRect r = NSInsetRect(self.target,-8,-7);
    NSColor *red = [NSColor colorWithSRGBRed:1 green:.29 blue:.26 alpha:1];
    [red set];
    NSBezierPath *ring = r.size.width > r.size.height * 4
        ? [NSBezierPath bezierPathWithRoundedRect:r xRadius:14 yRadius:14]
        : [NSBezierPath bezierPathWithOvalInRect:NSInsetRect(r,-6,-4)];
    ring.lineWidth = 3.5; [ring stroke];
    // Draw into whichever side of the target has room. The mark has no
    // interactive surface and never steals focus from the underlying app.
    CGFloat dx = NSMidX(r) > NSMidX(self.bounds) ? -1 : 1;
    CGFloat dy = NSMidY(r) > NSMidY(self.bounds) ? -1 : 1;
    NSPoint end = NSMakePoint(NSMidX(r),NSMidY(r)+dy*(r.size.height/2+10));
    CGFloat offset = MIN(82, self.bounds.size.width*.27);
    CGFloat reach = MIN(80, MAX(26,(dy>0?NSMaxY(self.bounds)-end.y:end.y)-22));
    NSPoint start = NSMakePoint(end.x+dx*offset,end.y+dy*reach);
    NSBezierPath *arrow=[NSBezierPath bezierPath];
    arrow.lineWidth=3.5; arrow.lineCapStyle=NSLineCapStyleRound;
    [arrow moveToPoint:start];
    [arrow curveToPoint:end controlPoint1:NSMakePoint(end.x+dx*23,start.y)
           controlPoint2:NSMakePoint(end.x,end.y+dy*24)];
    [arrow moveToPoint:NSMakePoint(end.x-9,end.y+dy*13)]; [arrow lineToPoint:end];
    [arrow lineToPoint:NSMakePoint(end.x+9,end.y+dy*13)]; [arrow stroke];
    NSRect badge=NSMakeRect(start.x-15,start.y-15,30,30);
    [[NSBezierPath bezierPathWithOvalInRect:badge] fill];
    NSString *n = [NSString stringWithFormat:@"%ld",(long)self.step];
    NSDictionary *attrs=@{NSFontAttributeName:[NSFont boldSystemFontOfSize:15],
                           NSForegroundColorAttributeName:NSColor.whiteColor};
    NSSize size=[n sizeWithAttributes:attrs];
    [n drawAtPoint:NSMakePoint(start.x-size.width/2,start.y-size.height/2) withAttributes:attrs];
}
@end

static NSArray *visibleWindows(void) {
    return [(NSArray *)CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly |
                  kCGWindowListExcludeDesktopElements,kCGNullWindowID) autorelease];
}
static CGRect windowBounds(NSDictionary *item) {
    CGRect b=CGRectZero;
    CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)item[(id)kCGWindowBounds],&b);
    return b;
}
static NSRect cocoaRect(CGRect r) {
    return NSMakeRect(r.origin.x,NSMaxY(NSScreen.screens.firstObject.frame)-CGRectGetMaxY(r),
                      r.size.width,r.size.height);
}
static BOOL normalWindow(NSDictionary *w) {
    return [w[(id)kCGWindowLayer] integerValue]==0 &&
           [w[(id)kCGWindowAlpha] doubleValue]>0 &&
           [w[(id)kCGWindowOwnerPID] intValue]!=NSProcessInfo.processInfo.processIdentifier;
}
static NSArray *guideSources(void) {
    NSMutableArray *out=[NSMutableArray array];
    for (NSDictionary *item in visibleWindows()) {
        CGRect b=windowBounds(item);
        if (!normalWindow(item) || b.size.width<120 || b.size.height<80) continue;
        NSString *name=item[(id)kCGWindowOwnerName], *title=item[(id)kCGWindowName];
        if (!name.length) continue;
        [out addObject:@{@"id":item[(id)kCGWindowNumber],@"pid":item[(id)kCGWindowOwnerPID],
            @"name":title.length?[NSString stringWithFormat:@"%@ · %@",name,title]:name}];
    }
    return out;
}

@implementation KabinVisualGuide {
    NSPanel *_panel, *_overlay;
    NSRect _bounds;
    CGWindowID _window;
    pid_t _pid;
    NSTimer *_timer;
    NSUInteger _revision;
    BOOL _front, _typing;
    uint32_t _mouse, _keys;
    NSDate *_lastPoll;
}
- (instancetype)initWithPanel:(NSPanel *)panel {
    if ((self=[super init])) _panel=panel;
    return self;
}
- (void)clear {
    [_overlay orderOut:nil];
    [_overlay release]; _overlay=nil;
}
- (void)stop {
    [_timer invalidate]; _timer=nil;
    [_lastPoll release]; _lastPoll=nil;
    [self clear]; _window=0; _pid=0; _front=NO; _typing=NO; _revision++;
}
- (void)dealloc { [self stop]; [super dealloc]; }
- (void)avoidTarget {
    if (!_overlay || !_front) return;
    NSRect target=[_overlay convertRectToScreen:((KabinGuideMark *)_overlay.contentView).target];
    target=NSInsetRect(target,-18,-18);
    NSRect p=_panel.frame;
    if (!NSIntersectsRect(p,target)) return;
    NSRect b=(_panel.screen ?: NSScreen.mainScreen).visibleFrame;
    CGFloat xs[]={NSMaxX(b)-NSWidth(p)-10,NSMinX(b)+10};
    CGFloat ys[]={NSMinY(b)+10,NSMaxY(b)-NSHeight(p)-10};
    for(int i=0;i<2;i++) for(int j=0;j<2;j++){
        NSRect next=NSMakeRect(xs[i],ys[j],NSWidth(p),NSHeight(p));
        if(!NSIntersectsRect(next,target)){[_panel setFrameOrigin:next.origin];return;}
    }
}
// Counters reveal that an input occurred, never what was typed. Do not
// capture on a timer: only a new revision permits a new automatic request.
- (void)poll {
    if (!_window) return;
    if ([_lastPoll timeIntervalSinceNow]<-15) { [self stop]; return; }
    BOOL found=NO;
    NSRect b=NSZeroRect;
    if (NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier==_pid) {
        for (NSDictionary *item in visibleWindows()) {
            if (!normalWindow(item) || [item[(id)kCGWindowOwnerPID] intValue]!=_pid) continue;
            if ([item[(id)kCGWindowNumber] unsignedIntValue]==_window) {
                b=cocoaRect(windowBounds(item)); found=b.size.width>=120 && b.size.height>=80;
            }
            break; // A different document or modal window must not inherit the grant.
        }
    }
    uint32_t mouse=CGEventSourceCounterForEventType(kCGEventSourceStateCombinedSessionState,kCGEventLeftMouseUp);
    uint32_t keys=CGEventSourceCounterForEventType(kCGEventSourceStateCombinedSessionState,kCGEventKeyUp);
    NSPoint pt=NSEvent.mouseLocation;
    BOOL click=mouse!=_mouse && NSPointInRect(pt,b) && !NSPointInRect(pt,_panel.frame);
    BOOL typed=_typing && keys!=_keys && !_panel.isKeyWindow;
    _keys=keys; _mouse=mouse;
    if (_front!=found || (found && (!NSEqualRects(b,_bounds)||click||typed))) {
        _revision++; [self clear];
    }
    _bounds=b; _front=found;
}
- (void)tick:(NSTimer *)timer { [self poll]; }

- (void)mark:(NSDictionary *)body {
    [self clear];
    NSArray *box=body[@"box"];
    _typing=[body[@"input"] boolValue];
    if (![box isKindOfClass:NSArray.class] || box.count!=4) return;
    for (id n in box) if (![n isKindOfClass:NSNumber.class] || [n doubleValue]<0 || [n doubleValue]>1000) return;
    CGFloat w=NSWidth(_bounds)/1000,h=NSHeight(_bounds)/1000;
    NSRect r=NSMakeRect([box[0] doubleValue]*w,(1000-[box[3] doubleValue])*h,
                        ([box[2] doubleValue]-[box[0] doubleValue])*w,
                        ([box[3] doubleValue]-[box[1] doubleValue])*h);
    if (NSIsEmptyRect(r)) return;
    _overlay=[[NSPanel alloc] initWithContentRect:_bounds
          styleMask:NSWindowStyleMaskBorderless|NSWindowStyleMaskNonactivatingPanel
          backing:NSBackingStoreBuffered defer:NO];
    _overlay.releasedWhenClosed=NO;
    _overlay.backgroundColor=NSColor.clearColor; _overlay.opaque=NO; _overlay.hasShadow=NO;
    _overlay.ignoresMouseEvents=YES; _overlay.hidesOnDeactivate=NO;
    _overlay.level=NSFloatingWindowLevel-1;
    _overlay.collectionBehavior=NSWindowCollectionBehaviorFullScreenAuxiliary |
        NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorIgnoresCycle;
    KabinGuideMark *mark=[[[KabinGuideMark alloc] initWithFrame:NSMakeRect(0,0,NSWidth(_bounds),NSHeight(_bounds))] autorelease];
    mark.target=r; mark.step=MAX(1,[body[@"step"] integerValue]);
    _overlay.contentView=mark;
    [self avoidTarget];
    [_overlay orderFrontRegardless];
    [mark setNeedsDisplay:YES];
}
- (void)capture:(void (^)(id,NSString *))reply API_AVAILABLE(macos(14.0)) {
    CGWindowID window=_window;
    pid_t pid=_pid;
    NSUInteger revision=_revision;
    // A desktop-independent filter excludes Kabin, the annotation and every
    // unrelated app even when they overlap the selected window.
    [SCShareableContent getShareableContentExcludingDesktopWindows:YES onScreenWindowsOnly:YES
        completionHandler:^(SCShareableContent *content,NSError *error){
        SCWindow *match=nil;
        for (SCWindow *item in content.windows) {
            if (item.windowID==window && item.owningApplication.processID==pid) {match=item; break;}
        }
        if (!match || error) {
            dispatch_async(dispatch_get_main_queue(),^{ reply(nil,@"guideCapture"); });
            return;
        }
        SCContentFilter *filter=[[[SCContentFilter alloc] initWithDesktopIndependentWindow:match] autorelease];
        SCStreamConfiguration *config=[[[SCStreamConfiguration alloc] init] autorelease];
        CGSize size=match.frame.size;
        CGFloat scale=MIN(filter.pointPixelScale,1600/MAX(MAX(size.width,size.height),1));
        config.width=MAX(1,round(size.width*scale)); config.height=MAX(1,round(size.height*scale));
        config.showsCursor=NO; config.ignoreShadowsSingleWindow=YES;
        [SCScreenshotManager captureImageWithFilter:filter configuration:config completionHandler:^(CGImageRef image,NSError *err){
            NSString *png=nil;
            if (image && !err) {
                NSBitmapImageRep *rep=[[[NSBitmapImageRep alloc] initWithCGImage:image] autorelease];
                NSData *data=[rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
                if (data.length>0 && data.length<=10*1024*1024) png=[data base64EncodedStringWithOptions:0];
            }
            dispatch_async(dispatch_get_main_queue(),^{
                [self poll];
                if (!self->_front || self->_revision!=revision) reply(@{@"stale":@YES},nil);
                else if (!png) reply(nil,@"guideCapture");
                else reply(@{@"png":png},nil);
            });
        }];
    }];
}
- (void)handle:(NSDictionary *)body reply:(void (^)(id,NSString *))reply {
    NSString *op=body[@"op"];
    if ([op isEqual:@"guide.stop"]) { [self stop]; reply(@YES,nil); return; }
    if (@available(macOS 14.0,*)) {
        if ([op isEqual:@"guide.sources"]) {
            if (!CGPreflightScreenCaptureAccess()) {reply(nil,@"guidePermission");return;}
            reply(guideSources(),nil);return;
        }
        if ([op isEqual:@"guide.bind"]) {
            [self stop];
            for(NSDictionary *item in guideSources()){
                if (![item[@"id"] isEqual:body[@"id"]] || ![item[@"pid"] isEqual:body[@"pid"]]) continue;
                _window=[item[@"id"] unsignedIntValue]; _pid=[item[@"pid"] intValue];
                _lastPoll=[NSDate new];
                [self poll];
                _timer=[NSTimer scheduledTimerWithTimeInterval:.24 target:self selector:@selector(tick:) userInfo:nil repeats:YES];
                reply(@YES,nil);return;
            }
            reply(nil,@"guideWindow");return;
        }
        if (!_window) {reply(nil,@"guideStopped");return;}
        [_lastPoll release]; _lastPoll=[NSDate new];
        [self poll];
        if ([op isEqual:@"guide.status"]) {
            reply(@{@"front":@(_front),@"revision":@(_revision)},nil); return;
        }
        if ([op isEqual:@"guide.clear"]) { [self clear];reply(@YES,nil);return; }
        if (!_front || [body[@"revision"] unsignedIntegerValue]!=_revision) {
            reply(@{@"stale":@YES},nil);return;
        }
        if ([op isEqual:@"guide.frame"]) { [self capture:reply];return; }
        if ([op isEqual:@"guide.mark"]) { [self mark:body];reply(@YES,nil);return; }
        reply(nil,@"guideCommand");
    } else reply(nil,@"guideOS");
}
@end
