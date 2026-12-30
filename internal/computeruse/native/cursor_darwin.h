// Main-thread, non-activating overlays. The arrow never receives pointer
// events. Only the controls shown after takeover can receive clicks.
enum { Hidden, Thinking, Opening, Reading, Filling, Clicking, Checking, Paused };
static NSPanel *arrow;
static NSInteger phase;
static NSPoint tip;
static NSButton *resumeButton, *stopButton;

static NSColor *cursorRGB(unsigned rgb) {
    return [NSColor colorWithSRGBRed:(rgb>>16)/255.0 green:((rgb>>8)&255)/255.0 blue:(rgb&255)/255.0 alpha:1];
}

static NSColor *cursorAccent(void) {
    if (phase==Opening || phase==Filling) return cursorRGB(0x8aceff);
    if (phase==Reading || phase==Clicking || phase==Checking) return cursorRGB(0x72e4cd);
    return cursorRGB(0xc0acff);
}

static NSString *caption(void) {
    return @[@"", @"Đang suy nghĩ", @"Đang mở", @"Đang đọc", @"Đang nhập", @"Đang bấm", @"Kiểm tra", @""][phase];
}
static NSDictionary *typeStyle(CGFloat weight) {
    return @{NSFontAttributeName:[NSFont systemFontOfSize:12 weight:weight],
             NSForegroundColorAttributeName:NSColor.whiteColor};
}

@interface KabinArrow : NSView
@end
@implementation KabinArrow
-(BOOL)isFlipped { return YES; }
-(void)drawRect:(NSRect)dirty {
    NSBezierPath *path=[NSBezierPath bezierPath];
    // The tip is the anchor on every phase. A short stem keeps the
    // silhouette distinct from the user's arrow on both light and dark UI.
    [path moveToPoint:NSMakePoint(2,2)];
    [path lineToPoint:NSMakePoint(21,13)];
    [path curveToPoint:NSMakePoint(20.6,14.8) controlPoint1:NSMakePoint(22,13.6) controlPoint2:NSMakePoint(21.8,14.7)];
    [path lineToPoint:NSMakePoint(14.2,15.5)];
    [path lineToPoint:NSMakePoint(17.5,21.5)];
    [path curveToPoint:NSMakePoint(17,23) controlPoint1:NSMakePoint(17.8,22.1) controlPoint2:NSMakePoint(17.6,22.7)];
    [path lineToPoint:NSMakePoint(14.7,24.2)];
    [path curveToPoint:NSMakePoint(13.2,23.7) controlPoint1:NSMakePoint(14.1,24.5) controlPoint2:NSMakePoint(13.5,24.3)];
    [path lineToPoint:NSMakePoint(10,17.6)];
    [path lineToPoint:NSMakePoint(6,22.4)];
    [path curveToPoint:NSMakePoint(4.2,21.8) controlPoint1:NSMakePoint(5.4,23.2) controlPoint2:NSMakePoint(4.3,23)];
    [path closePath];
    path.lineJoinStyle=NSLineJoinStyleRound;
    path.lineWidth=1.8;
    NSGradient *fill=[[NSGradient alloc] initWithStartingColor:cursorRGB(0x9472ff) endingColor:cursorRGB(0x5035dd)];
    [fill drawInBezierPath:path angle:65];
    [fill release];
    [NSColor.whiteColor setStroke]; [path stroke];
}
@end

@interface KabinBadge : NSView
@end
@implementation KabinBadge
-(void)drawRect:(NSRect)dirty {
    NSRect r=NSInsetRect(self.bounds,0.5,0.5);
    NSBezierPath *pill=[NSBezierPath bezierPathWithRoundedRect:r xRadius:15 yRadius:15];
    NSColor *tone=cursorRGB(0x191929);
    NSGradient *gradient=[[NSGradient alloc] initWithStartingColor:[tone blendedColorWithFraction:0.14 ofColor:cursorRGB(0x9584f7)] endingColor:tone];
    [gradient drawInBezierPath:pill angle:-25]; [gradient release];
    [[NSColor.whiteColor colorWithAlphaComponent:0.28] setStroke]; [pill stroke];
    [@"Kabin" drawAtPoint:NSMakePoint(11,8) withAttributes:typeStyle(NSFontWeightBold)];
    [[NSColor.whiteColor colorWithAlphaComponent:0.21] setFill];
    NSRectFill(NSMakeRect(52,8,1,15));
    if (phase==Paused) return;
    NSString *name=@[@"", @"ellipsis.bubble", @"arrow.up.forward", @"eye", @"text.cursor", @"hand.tap", @"checkmark.circle"][phase];
    NSImage *icon=[NSImage imageWithSystemSymbolName:name accessibilityDescription:nil];
    if (icon) {
        NSColor *accent=cursorAccent();
        NSImage *tinted=[NSImage imageWithSize:NSMakeSize(16,16) flipped:NO drawingHandler:^BOOL(NSRect rect){
            [icon drawInRect:rect];
            [accent setFill];
            NSRectFillUsingOperation(rect,NSCompositingOperationSourceIn);
            return YES;
        }];
        [tinted drawInRect:NSMakeRect(60,7,16,16)];
    }
    [caption() drawAtPoint:NSMakePoint(81,8) withAttributes:typeStyle(NSFontWeightSemibold)];
}
@end

static NSPanel *overlay(NSView *view) {
    NSPanel *p=[[KabinIsland alloc] initWithContentRect:view.frame
        styleMask:NSWindowStyleMaskBorderless|NSWindowStyleMaskNonactivatingPanel
        backing:NSBackingStoreBuffered defer:NO];
    p.contentView=view; [view release];
    p.releasedWhenClosed=NO; p.floatingPanel=YES; p.hidesOnDeactivate=NO;
    p.level=NSFloatingWindowLevel; p.opaque=NO; p.backgroundColor=NSColor.clearColor;
    p.hasShadow=YES; p.ignoresMouseEvents=YES;
    p.collectionBehavior=NSWindowCollectionBehaviorCanJoinAllSpaces|NSWindowCollectionBehaviorFullScreenAuxiliary;
    return p;
}

static NSButton *cursorButton(NSString *label,NSString *symbol,int action,NSRect frame) {
    NSImage *icon=[NSImage imageWithSystemSymbolName:symbol accessibilityDescription:label];
    NSButton *button=[NSButton buttonWithImage:icon target:bar action:@selector(act:)];
    button.frame=frame; button.bordered=NO; button.tag=action;
    button.toolTip=label; [button setAccessibilityLabel:label];
    button.contentTintColor=action==4 ? cursorRGB(0xff938f) : cursorAccent();
    if (action==3) {
        button.imagePosition=NSImageLeading;
        button.attributedTitle=[[[NSAttributedString alloc] initWithString:@" Tiếp tục" attributes:typeStyle(NSFontWeightSemibold)] autorelease];
    }
    [bar.contentView addSubview:button];
    return button;
}

static NSRect badgeBounds(NSPoint point, NSRect screen, CGFloat width) {
    CGFloat x=point.x+19, y=point.y-54;
    if (x+width>NSMaxX(screen)-5) x=point.x-width-10;
    if (y<NSMinY(screen)+5) y=point.y+12;
    return NSMakeRect(MAX(NSMinX(screen)+5,MIN(x,NSMaxX(screen)-width-5)),
                      MAX(NSMinY(screen)+5,MIN(y,NSMaxY(screen)-36)),width,31);
}

static CGFloat configureBadge(void) {
    BOOL paused=phase==Paused;
    bar.ignoresMouseEvents=!paused;
    resumeButton.hidden=stopButton.hidden=!paused;
    bar.contentView.needsDisplay=arrow.contentView.needsDisplay=YES;
    return paused?167:ceil([caption() sizeWithAttributes:typeStyle(NSFontWeightSemibold)].width)+94;
}

static void showCursor(NSPoint point, BOOL move) {
    if (!bar || phase==Hidden) return;
    NSScreen *screen=NSScreen.mainScreen;
    for (NSScreen *s in NSScreen.screens) {
        if (NSPointInRect(point,s.frame)) {screen=s; break;}
    }
    NSRect r=screen.visibleFrame;
    tip=NSMakePoint(round(MAX(NSMinX(r)+3,MIN(point.x,NSMaxX(r)-24))),
                    round(MAX(NSMinY(r)+25,MIN(point.y,NSMaxY(r)-3))));
    NSRect badge=badgeBounds(tip,r,configureBadge());
    NSRect pointer=NSMakeRect(tip.x-2,tip.y-24,24,26);
    // Move the two panels together. Never tween a badge resize or animate
    // across displays. Pause must leave only the actual controls visible.
    BOOL travel=move && arrow.visible && arrow.screen==screen && phase!=Paused &&
        !NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion;
    if (travel) {
        [NSAnimationContext runAnimationGroup:^(NSAnimationContext *group) {
            CGFloat distance=hypot(pointer.origin.x-arrow.frame.origin.x,pointer.origin.y-arrow.frame.origin.y);
            group.duration=MIN(0.15,0.075+distance/8500);
            group.timingFunction=[CAMediaTimingFunction functionWithControlPoints:0.22 :0.8 :0.28 :1];
            [[arrow animator] setFrame:pointer display:YES];
            [[bar animator] setFrame:badge display:YES];
        } completionHandler:nil];
    } else {
        [arrow setFrame:pointer display:YES];
        [bar setFrame:badge display:YES];
    }
    if (phase==Paused) [arrow orderOut:nil];
    else [arrow orderFrontRegardless];
    [bar orderFrontRegardless];
}

static void createCursor(void) {
    phase=Hidden;
    NSRect r=NSScreen.mainScreen.visibleFrame;
    tip=NSMakePoint(NSMaxX(r)-214,NSMinY(r)+108);
    arrow=overlay([[KabinArrow alloc] initWithFrame:NSMakeRect(0,0,24,26)]);
    bar=overlay([[KabinBadge alloc] initWithFrame:NSMakeRect(0,0,167,31)]);
    resumeButton=cursorButton(@"Tiếp tục",@"play.fill",3,NSMakeRect(56,0,79,31));
    stopButton=cursorButton(@"Dừng",@"stop.fill",4,NSMakeRect(135,0,31,31));
}

int cuOpen(const char *text){
    if(!cuReady())return 0;
    __block int ready=0;
    onMain(^{
        if(bar)return;
        atomic_store(&baseline,inputCount());
        atomic_store(&reported,false);
        atomic_store(&command,0);
        createCursor();
        ready=1;
    });
    return ready;
}
void cuUpdate(int stage){
    if (stage<Hidden || stage>Paused) return;
    onMain(^{
        if(!bar)return;
        if (phase==stage) return;
        phase=stage;
        if(phase==Hidden){ [arrow orderOut:nil]; [bar orderOut:nil]; return; }
        showCursor(tip,NO);
    });
}
void cuClose(void){
    onMain(^{
        [bar close]; [bar release]; bar=nil;
        [arrow close]; [arrow release]; arrow=nil;
        resumeButton=stopButton=nil;
        phase=Hidden;
    });
}
