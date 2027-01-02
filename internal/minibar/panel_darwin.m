#import <AppKit/AppKit.h>
#import <QuartzCore/QuartzCore.h>
#import "_cgo_export.h"

// AppKit owns the bar in the Wails process. The signed Computer Use helper
// retains sole ownership of all AX interaction, takeover and effect checks.
static const CGFloat Full = 252, Small = 40, H = 38;
static unsigned long long serial;

@interface KBGrip : NSView
@end
@implementation KBGrip
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }
- (void)mouseDown:(NSEvent *)e { [self.window performWindowDragWithEvent:e]; }
@end

@interface KBInput : NSTextField
@end
@implementation KBInput
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }
@end

@interface KBButton : NSButton
@end
@implementation KBButton
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }
@end

typedef NS_ENUM(NSInteger, KBState) {
    Ready, Working, Paused, Review, Result, Failed, Rejected
};

@interface KBMini : NSPanel <NSTextFieldDelegate>
- (instancetype)initWithLogo:(NSData *)data;
- (void)show:(BOOL)focus;
- (void)reset;
- (void)receive:(unsigned long long)seq revision:(int)revision phase:(NSString *)phase text:(NSString *)message;
@end

@implementation KBMini {
    NSVisualEffectView *glass;
    KBInput *field;
    KBButton *status, *action;
    KBGrip *icon;
    CAGradientLayer *rim, *tint, *shine;
    CAShapeLayer *stroke;
    CALayer *gem;
    NSTimer *clock, *dismiss;
    NSTimeInterval epoch, left, start, duration;
    CGFloat from, target;
    KBState state;
    unsigned long long sequence;
    int rev;
    NSString *draft;
}
- (BOOL)canBecomeKeyWindow { return YES; }
- (BOOL)canBecomeMainWindow { return NO; }

- (instancetype)initWithLogo:(NSData *)data {
    NSScreen *screen = NSScreen.mainScreen;
    for (NSScreen *s in NSScreen.screens)
        if (NSMouseInRect(NSEvent.mouseLocation,s.frame,NO)) { screen=s; break; }
    NSRect area=screen.visibleFrame;
    NSRect rect=NSMakeRect(round(NSMidX(area)-Full/2),NSMaxY(area)-H-9,Full,H);
    self=[super initWithContentRect:rect styleMask:NSWindowStyleMaskBorderless|NSWindowStyleMaskNonactivatingPanel
                          backing:NSBackingStoreBuffered defer:NO];
    if (!self) return nil;
    self.title=@"Kabin Mini";
    self.collectionBehavior=NSWindowCollectionBehaviorCanJoinAllSpaces|NSWindowCollectionBehaviorFullScreenAuxiliary;
    self.level=NSFloatingWindowLevel;
    self.hidesOnDeactivate=NO;
    self.floatingPanel=YES;
    self.opaque=NO;
    self.backgroundColor=NSColor.clearColor;
    self.releasedWhenClosed=NO;
    self.appearance=[NSAppearance appearanceNamed:NSAppearanceNameAqua];
    NSView *root=self.contentView;
    root.wantsLayer=YES;
    glass=[[NSVisualEffectView alloc] initWithFrame:root.bounds];
    glass.material=NSVisualEffectMaterialPopover;
    glass.blendingMode=NSVisualEffectBlendingModeBehindWindow;
    glass.state=NSVisualEffectStateActive;
    glass.wantsLayer=YES;
    glass.layer.cornerRadius=H/2;
    glass.layer.masksToBounds=YES;
    [root addSubview:glass];
    tint=[CAGradientLayer layer];
    tint.colors=@[(id)[NSColor.whiteColor colorWithAlphaComponent:0.77].CGColor,
                  (id)[NSColor colorWithSRGBRed:0.962 green:0.958 blue:1 alpha:0.5].CGColor];
    tint.startPoint=CGPointMake(.3,1); tint.endPoint=CGPointMake(.6,0);
    [glass.layer addSublayer:tint];
    rim=[CAGradientLayer layer];
    rim.colors=@[(id)[NSColor colorWithSRGBRed:.36 green:.71 blue:1 alpha:1].CGColor,
                 (id)[NSColor colorWithSRGBRed:.57 green:.45 blue:1 alpha:1].CGColor,
                 (id)[NSColor colorWithSRGBRed:.81 green:.53 blue:.96 alpha:1].CGColor];
    rim.startPoint=CGPointMake(0,0); rim.endPoint=CGPointMake(1,.6);
    stroke=[CAShapeLayer layer]; stroke.strokeColor=NSColor.whiteColor.CGColor;
    stroke.fillColor=nil; stroke.lineWidth=1.3; rim.mask=stroke;
    [glass.layer addSublayer:rim];
    [self buildLogo:data];

    field=[[KBInput alloc] initWithFrame:NSMakeRect(38,9,Full-73,19)];
    field.font=[NSFont systemFontOfSize:13.5];
    field.textColor=[NSColor colorWithSRGBRed:.115 green:.115 blue:.21 alpha:1];
    field.bordered=NO; field.drawsBackground=NO; field.focusRingType=NSFocusRingTypeNone;
    field.usesSingleLineMode=YES; field.lineBreakMode=NSLineBreakByClipping;
    [field.cell setScrollable:YES]; [field.cell setWraps:NO]; [field.cell setSendsActionOnEndEditing:NO];
    field.placeholderAttributedString=[[NSAttributedString alloc] initWithString:@"Giao việc cho Kabin…"
        attributes:@{NSForegroundColorAttributeName:[NSColor colorWithSRGBRed:.32 green:.33 blue:.42 alpha:1],NSFontAttributeName:field.font}];
    field.accessibilityLabel=@"Kabin Mini · Giao việc cho Kabin";
    field.delegate=self; field.target=self; field.action=@selector(submit:);
    [root addSubview:field];
    status=[[KBButton alloc] initWithFrame:NSZeroRect];
    status.bordered=NO; status.bezelStyle=NSBezelStyleInline; status.alignment=NSTextAlignmentLeft;
    status.font=[NSFont systemFontOfSize:13 weight:NSFontWeightMedium];
    status.cell.lineBreakMode=NSLineBreakByTruncatingTail;
    status.target=self; status.action=@selector(details:);
    [root addSubview:status];
    action=[[KBButton alloc] initWithFrame:NSMakeRect(Full-35,2,32,34)];
    action.bordered=NO; action.imagePosition=NSImageOnly;
    action.target=self; action.action=@selector(tap:);
    [root addSubview:action];
    self.initialFirstResponder=nil;
    [self reset];
    return self;
}

- (void)buildLogo:(NSData *)data {
    icon=[[KBGrip alloc] initWithFrame:NSMakeRect(2,0,38,38)];
    icon.wantsLayer=YES;
    icon.accessibilityLabel=@"Kabin Mini · Kéo để di chuyển";
    [self.contentView addSubview:icon];
    NSImage *asset=[[NSImage alloc] initWithData:data];
    gem=[CALayer layer]; gem.bounds=CGRectMake(0,0,32,32); gem.position=CGPointMake(19,19);
    gem.contents=(id)[asset CGImageForProposedRect:NULL context:nil hints:nil];
    gem.contentsGravity=kCAGravityResizeAspect; gem.minificationFilter=kCAFilterTrilinear;
    [icon.layer addSublayer:gem];
    CALayer *reflection=[CALayer layer], *mask=[CALayer layer];
    reflection.frame=gem.bounds; mask.frame=gem.bounds; mask.contents=gem.contents;
    mask.contentsGravity=kCAGravityResizeAspect; reflection.mask=mask;
    [gem addSublayer:reflection];
    shine=[CAGradientLayer layer]; shine.frame=CGRectMake(-16,-12,64,56);
    shine.startPoint=CGPointMake(0,.35); shine.endPoint=CGPointMake(1,.65);
    shine.colors=@[(id)NSColor.clearColor.CGColor,(id)[NSColor.cyanColor colorWithAlphaComponent:.22].CGColor,
                   (id)[NSColor.whiteColor colorWithAlphaComponent:.93].CGColor,
                   (id)[NSColor.systemPinkColor colorWithAlphaComponent:.18].CGColor,(id)NSColor.clearColor.CGColor];
    shine.locations=@[@.28,@.425,@.5,@.57,@.72];
    [reflection addSublayer:shine];
}

- (void)paintLogo:(NSTimeInterval)now {
    CGFloat progress=(Full-self.frame.size.width)/(Full-Small);
    CGFloat amount=state==Working && !NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion ? progress : 0;
    double u=fmod((now-epoch)/1.90,1.0);
    double crest=(1-cos(u*2*M_PI))*.5, sweep=sin(u*2*M_PI);
    CGFloat scale=(22+progress*7+amount*crest*2.6)/32;
    CATransform3D m=CATransform3DIdentity;
    m.m34=-1.0/95;
    m=CATransform3DTranslate(m,0,-1.3*crest*amount,0);
    m=CATransform3DRotate(m,amount*sweep*.15,0,0,1);
    m=CATransform3DRotate(m,amount*sweep*.49,0,1,0);
    m=CATransform3DRotate(m,-.16*amount*crest,1,0,0);
    gem.transform=CATransform3DScale(m,scale,scale,1);
    shine.hidden=amount<.02;
    shine.position=CGPointMake(-24+MAX(0,MIN(1,(u-.11)/.68))*80,16);
    shine.opacity=amount*MIN(1,crest*1.5);
}

// Resize the actual window so the transparent area never eats desktop clicks.
- (void)layoutWidth:(CGFloat)w {
    w=round(w/2)*2;
    NSRect frame=self.frame;
    if (w!=frame.size.width) {
        [self setFrame:NSMakeRect(NSMidX(frame)-w/2,frame.origin.y,w,H) display:NO];
    }
    NSRect r=NSMakeRect(0,0,w,H);
    if (rim.frame.size.width!=w) {
        glass.frame=r;
        glass.maskImage=[NSImage imageWithSize:r.size flipped:NO drawingHandler:^BOOL(NSRect bounds) {
            [NSColor.whiteColor setFill];
            [[NSBezierPath bezierPathWithRoundedRect:bounds xRadius:19 yRadius:19] fill];
            return YES;
        }];
        rim.frame=r; tint.frame=r; stroke.frame=r;
        CGPathRef path=CGPathCreateWithRoundedRect(CGRectInset(r,.65,.65),18.35,18.35,NULL);
        stroke.path=path; CGPathRelease(path);
        [self invalidateShadow];
    }
    CGFloat fill=MIN(1,MAX(0,(w-Small)/88));
    glass.hidden=fill==0;
    glass.alphaValue=fill;
    self.hasShadow=fill>.55;
    [icon setFrameOrigin:NSMakePoint(1+(w-Small)/(Full-Small),0)];
    CGFloat fade=MIN(1,MAX(0,(w-187)/65));
    [action setFrameOrigin:NSMakePoint(w-35,2)];
    action.alphaValue=fade; action.hidden=fade<.07; action.enabled=fade>.7;
    status.alphaValue=fade; status.hidden=state==Ready || fade<.07;
    status.frame=NSMakeRect(39,0,MAX(1,w-73),H);
}

- (void)tick:(NSTimer *)sender {
    NSTimeInterval now=CACurrentMediaTime();
    BOOL hover=NSPointInRect(NSEvent.mouseLocation,self.frame);
    if (state!=Working || hover) left=0;
    else if (!left) left=now;
    CGFloat wanted=left && now-left>=.16 ? Small : Full;
    if (target!=wanted) {
        start=now; from=self.frame.size.width; target=wanted;
        duration=NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion ? 0 :
            (target==Small ? .28 : .22)*sqrt(fabs(target-from)/(Full-Small));
    }
    [CATransaction begin]; [CATransaction setDisableActions:YES];
    if (self.frame.size.width!=target) {
        double t=duration ? MIN(1,(now-start)/duration) : 1;
        [self layoutWidth:from+(target-from)*t*t*(3-2*t)];
    }
    [self paintLogo:now];
    [CATransaction commit];
    if (state!=Working && self.frame.size.width==Full) {
        [clock invalidate]; clock=nil;
    }
}

- (void)refreshAction {
    BOOL empty=field.stringValue.length==0;
    NSString *symbol=@"stop.fill", *label=@"Dừng";
    NSColor *color=[NSColor colorWithSRGBRed:.39 green:.25 blue:.92 alpha:1];
    if (state==Ready) {
        symbol=empty ? @"xmark" : @"return";
        label=empty ? @"Ẩn Kabin Mini" : @"Gửi bằng Enter";
        if (empty) color=[NSColor colorWithSRGBRed:.43 green:.43 blue:.5 alpha:1];
    } else if (state==Result) {
        symbol=@"checkmark"; label=@"Giao việc tiếp"; color=NSColor.systemGreenColor;
    } else if (state==Rejected || state==Failed) {
        symbol=@"pencil"; label=@"Sửa lệnh";
    }
    NSImageSymbolConfiguration *config=[NSImageSymbolConfiguration configurationWithPointSize:
        state==Ready && empty ? 10.5 : 12.5 weight:NSFontWeightSemibold];
    action.image=[[NSImage imageWithSystemSymbolName:symbol accessibilityDescription:label] imageWithSymbolConfiguration:config];
    action.contentTintColor=color; action.toolTip=label; action.accessibilityLabel=label;
    rim.opacity=self.isKeyWindow || state==Working ? 1 : .72;
}
- (void)reset {
    [clock invalidate]; clock=nil;
    [dismiss invalidate]; dismiss=nil;
    state=Ready; draft=nil; left=0; target=Full; rev=0;
    field.stringValue=@""; field.hidden=NO;
    status.title=@""; status.toolTip=nil;
    [CATransaction begin]; [CATransaction setDisableActions:YES];
    [self layoutWidth:Full];
    [self paintLogo:CACurrentMediaTime()];
    [self refreshAction];
    [CATransaction commit];
}
- (void)show:(BOOL)focus {
    [self orderFrontRegardless];
    if (focus && state==Ready) {
        [self makeKeyWindow];
        [self makeFirstResponder:field];
    }
}
- (void)restoreDraft {
    NSString *text=draft ?: @"";
    [self reset];
    field.stringValue=text;
    [self refreshAction];
    [self show:YES];
}
- (void)display:(KBState)next title:(NSString *)text detail:(NSString *)detail {
    if (next==Working && state!=Working) {
        epoch=CACurrentMediaTime(); left=0;
    }
    state=next;
    field.hidden=YES;
    status.title=text;
    status.accessibilityLabel=text;
    status.toolTip=detail;
    [self refreshAction];
    [self layoutWidth:self.frame.size.width];
    if (state==Working && !clock) {
        clock=[NSTimer timerWithTimeInterval:1.0/60 target:self selector:@selector(tick:) userInfo:nil repeats:YES];
        [NSRunLoop.mainRunLoop addTimer:clock forMode:NSRunLoopCommonModes];
    }
    [self tick:nil];
}
- (void)submit:(id)sender {
    if (state!=Ready || !self.visible || (NSApp.currentEvent.type==NSEventTypeKeyDown && NSApp.currentEvent.isARepeat)) return;
    NSString *text=[field.stringValue stringByTrimmingCharactersInSet:NSCharacterSet.whitespaceAndNewlineCharacterSet];
    if (!text.length) return;
    if ([text lengthOfBytesUsingEncoding:NSUTF8StringEncoding]>4096 ||
        [text rangeOfString:[NSString stringWithFormat:@"%C",(unichar)0]].location!=NSNotFound) { NSBeep(); return; }
    sequence=++serial; rev=0; draft=[text copy];
    [self makeFirstResponder:nil];
    field.stringValue=@"";
    [self display:Working title:@"Đang suy nghĩ" detail:nil];
    [self resignKeyWindow];
    if (!kbMiniEvent(sequence,0,"submit",(char *)text.UTF8String)) [self restoreDraft];
}
- (void)receive:(unsigned long long)seq revision:(int)revision phase:(NSString *)phase text:(NSString *)message {
    if (seq!=sequence || state==Ready || (revision && revision<=rev)) return;
    rev=revision;
    if ([phase isEqual:@"rejected"]) {
        [self display:Rejected title:@"Kiểm tra cài đặt" detail:message];
    } else if ([phase isEqual:@"paused"]) {
        [self display:Paused title:@"▶  Tiếp tục" detail:@"Đã tạm dừng · Bấm để tiếp tục"];
    } else if ([phase isEqual:@"approval"]) {
        [self display:Review title:@"Xác nhận trong Chat" detail:@"Bấm để xem yêu cầu"];
    } else if ([phase isEqual:@"Done"] || [phase isEqual:@"Cancelled"]) {
        BOOL done=[phase isEqual:@"Done"];
        draft=nil;
        [self display:Result title:done ? [message componentsSeparatedByString:@"\n"].firstObject : @"Đã dừng" detail:message];
        __weak KBMini *bar=self;
        dismiss=[NSTimer scheduledTimerWithTimeInterval:done ? 5 : 2 repeats:NO block:^(NSTimer *t){ [bar reset]; }];
    } else if ([phase isEqual:@"Failed"] || [phase isEqual:@"Interrupted"]) {
        [self display:Failed title:message detail:message];
    } else {
        [self display:Working title:message detail:nil];
    }
}
- (void)tap:(id)sender {
    switch (state) {
        case Ready:
            if (field.stringValue.length) [self submit:sender];
            else [self orderOut:nil];
            break;
        case Failed: case Rejected: [self restoreDraft]; break;
        case Result: [self reset]; [self show:YES]; break;
        default: kbMiniEvent(sequence,rev,"stop",""); break;
    }
}
- (void)details:(id)sender {
    if (state==Paused) {
        [self resignKeyWindow];
        kbMiniEvent(sequence,rev,"resume","");
    } else if (state==Rejected) kbMiniEvent(sequence,rev,"settings","");
    else if (state==Review || state==Result || state==Failed) kbMiniEvent(sequence,rev,"open","");
}
- (void)controlTextDidChange:(NSNotification *)note { [self refreshAction]; }
- (void)becomeKeyWindow { [super becomeKeyWindow]; [self refreshAction]; }
- (void)resignKeyWindow { [super resignKeyWindow]; [self refreshAction]; }
- (BOOL)control:(NSControl *)control textView:(NSTextView *)view doCommandBySelector:(SEL)command {
    if (command==@selector(insertNewline:)) { [self submit:view]; return YES; }
    if (command==@selector(cancelOperation:)) { [self orderOut:nil]; return YES; }
    return NO;
}
- (BOOL)performKeyEquivalent:(NSEvent *)event {
    if ((event.modifierFlags & NSEventModifierFlagDeviceIndependentFlagsMask)==NSEventModifierFlagCommand && field.currentEditor) {
        NSString *name=@{@"a":@"selectAll:",@"c":@"copy:",@"x":@"cut:",@"v":@"paste:",@"z":@"undo:"}[event.charactersIgnoringModifiers];
        if (name) return [NSApp sendAction:NSSelectorFromString(name) to:field.currentEditor from:self];
    }
    return [super performKeyEquivalent:event];
}
@end

static KBMini *mini;
void kbMiniShow(void *bytes,int length,int focus) {
    NSData *logo=[NSData dataWithBytes:bytes length:length];
    dispatch_async(dispatch_get_main_queue(),^{
        if (!mini) mini=[[KBMini alloc] initWithLogo:logo];
        [mini show:focus!=0];
    });
}
void kbMiniHide(void) {
    dispatch_async(dispatch_get_main_queue(),^{
        [mini reset]; [mini orderOut:nil]; mini=nil;
    });
}
void kbMiniUpdate(unsigned long long seq,int revision,char *phase,char *message) {
    NSString *p=[NSString stringWithUTF8String:phase], *text=[NSString stringWithUTF8String:message];
    dispatch_async(dispatch_get_main_queue(),^{ [mini receive:seq revision:revision phase:p text:text]; });
}
