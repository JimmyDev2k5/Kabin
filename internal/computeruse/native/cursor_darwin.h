// Main-thread, non-activating overlays. The arrow never receives pointer
// events. Only the controls shown after takeover can receive clicks.
enum { Hidden, Thinking, Opening, Reading, Filling, Clicking, Checking, Paused };
static NSPanel *arrow;
static NSInteger phase;
static NSPoint tip;
static NSButton *resumeButton, *stopButton;

static NSColor *cursorColor(void) {
    unsigned rgb = 0x5634a1;
    if (phase==Opening || phase==Filling) rgb=0x204eaa;
    if (phase==Reading || phase==Clicking || phase==Checking) rgb=0x05675a;
    return [NSColor colorWithSRGBRed:(rgb>>16)/255.0 green:((rgb>>8)&255)/255.0 blue:(rgb&255)/255.0 alpha:1];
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
    [path moveToPoint:NSMakePoint(2,2)];
    [path lineToPoint:NSMakePoint(22,14)];
    [path lineToPoint:NSMakePoint(13,15)];
    [path lineToPoint:NSMakePoint(9,24)];
    [path closePath];
    path.lineJoinStyle=NSLineJoinStyleRound;
    path.lineWidth=2;
    [cursorColor() setFill]; [path fill];
    [NSColor.whiteColor setStroke]; [path stroke];
}
@end

@interface KabinBadge : NSView
@end
@implementation KabinBadge
-(void)drawRect:(NSRect)dirty {
    NSRect r=NSInsetRect(self.bounds,0.5,0.5);
    NSBezierPath *pill=[NSBezierPath bezierPathWithRoundedRect:r xRadius:15 yRadius:15];
    NSColor *tone=cursorColor();
    NSGradient *gradient=[[NSGradient alloc] initWithStartingColor:[tone blendedColorWithFraction:0.12 ofColor:NSColor.whiteColor] endingColor:tone];
    [gradient drawInBezierPath:pill angle:-25]; [gradient release];
    [[NSColor.whiteColor colorWithAlphaComponent:0.36] setStroke]; [pill stroke];
    [@"Kabin" drawAtPoint:NSMakePoint(11,8) withAttributes:typeStyle(NSFontWeightBold)];
    [[NSColor.whiteColor colorWithAlphaComponent:0.42] setFill];
    NSRectFill(NSMakeRect(52,8,1,15));
    if (phase==Paused) return;
    NSString *name=@[@"", @"ellipsis.bubble", @"arrow.up.forward", @"eye", @"text.cursor", @"hand.tap", @"checkmark.circle"][phase];
    NSImage *icon=[NSImage imageWithSystemSymbolName:name accessibilityDescription:nil];
    if (icon) {
        NSImage *white=[NSImage imageWithSize:NSMakeSize(16,16) flipped:NO drawingHandler:^BOOL(NSRect rect){
            [icon drawInRect:rect];
            [NSColor.whiteColor setFill];
            NSRectFillUsingOperation(rect,NSCompositingOperationSourceIn);
            return YES;
        }];
        [white drawInRect:NSMakeRect(60,7,16,16)];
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
    button.contentTintColor=NSColor.whiteColor;
    if (action==3) {
        button.imagePosition=NSImageLeading;
        button.attributedTitle=[[[NSAttributedString alloc] initWithString:@" Tiếp tục" attributes:typeStyle(NSFontWeightSemibold)] autorelease];
    }
    [bar.contentView addSubview:button];
    return button;
}

static NSRect badgeBounds(NSPoint point, NSRect screen, CGFloat width) {
    CGFloat x=point.x+16, y=point.y-55;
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
    BOOL travel=move && arrow.visible && !NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion;
    if (travel) {
        [NSAnimationContext runAnimationGroup:^(NSAnimationContext *group) {
            group.duration=0.15;
            group.timingFunction=[CAMediaTimingFunction functionWithControlPoints:0.22 :0.8 :0.28 :1];
            [[arrow animator] setFrame:pointer display:YES];
            [[bar animator] setFrame:badge display:YES];
        } completionHandler:nil];
    } else {
        [arrow setFrame:pointer display:YES];
        [bar setFrame:badge display:YES];
    }
    [arrow orderFrontRegardless];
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
