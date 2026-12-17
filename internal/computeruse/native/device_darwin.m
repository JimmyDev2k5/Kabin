#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>
#import <QuartzCore/QuartzCore.h>
#include <stdatomic.h>

static NSPanel *bar;
static NSTextField *title;
static NSButton *toggle;
static CFMachPortRef tap;
static CFRunLoopSourceRef source;
static atomic_int command;
static atomic_bool changed, lost, revoked;

static CGEventRef monitorInput(CGEventTapProxy proxy, CGEventType type, CGEventRef event,void *info) {
    if (type==kCGEventTapDisabledByTimeout||type==kCGEventTapDisabledByUserInput) atomic_store(&lost,true);
    else {atomic_store(&revoked,true);atomic_store(&changed,true);}
    return event;
}
@interface KabinIsland : NSPanel
@end
@implementation KabinIsland
-(void)act:(NSButton *)sender {
    if (atomic_load(&command)!=4) atomic_store(&command,sender.tag);
}
@end
int cuReady(void){
    if(!AXIsProcessTrusted() || !CGPreflightListenEventAccess())return 0;
    CFDictionaryRef session=CGSessionCopyCurrentDictionary();
    if(!session)return 0;
    BOOL live=CFDictionaryGetValue(session,kCGSessionOnConsoleKey)==kCFBooleanTrue &&
        CFDictionaryGetValue(session,CFSTR("CGSSessionScreenIsLocked"))!=kCFBooleanTrue;
    CFRelease(session);
    return live;
}
static void onMain(dispatch_block_t b){if(NSThread.isMainThread)b();else dispatch_sync(dispatch_get_main_queue(),b);}
static NSButton *control(NSString *label,NSInteger tag,CGFloat x,CGFloat width) {
    NSButton *button=[NSButton buttonWithTitle:label target:bar action:@selector(act:)];
    button.frame=NSMakeRect(x,9,width,30);button.tag=tag;
    button.bordered=NO;button.font=[NSFont systemFontOfSize:13 weight:NSFontWeightSemibold];
    button.contentTintColor=tag==4?NSColor.systemRedColor:NSColor.systemMintColor;
    [button setAccessibilityLabel:label];
    [bar.contentView addSubview:button];return button;
}
int cuOpen(const char *text){
    if(!cuReady())return 0;
    __block int ready=0;
    onMain(^{
        if(bar)return;
        atomic_store(&revoked,false);atomic_store(&command,0);atomic_store(&lost,false);atomic_store(&changed,false);
        CGEventMask mask=0;
        int types[]={1,2,3,4,5,6,7,10,11,12,22,25,26,27};
        for(unsigned i=0;i<sizeof(types)/sizeof(int);i++)mask|=CGEventMaskBit(types[i]);
        tap=CGEventTapCreate(kCGSessionEventTap,kCGHeadInsertEventTap,kCGEventTapOptionListenOnly,mask,monitorInput,NULL);
        if(!tap)return;
        source=CFMachPortCreateRunLoopSource(NULL,tap,0);
        CFRunLoopAddSource(CFRunLoopGetMain(),source,kCFRunLoopCommonModes);
        NSScreen *screen=NSScreen.mainScreen;
        NSRect r=screen.visibleFrame;
        bar=[[KabinIsland alloc] initWithContentRect:NSMakeRect(NSMidX(r)-214,NSMaxY(r)-60,428,48)
          styleMask:NSWindowStyleMaskBorderless|NSWindowStyleMaskNonactivatingPanel
          backing:NSBackingStoreBuffered defer:NO];
        bar.releasedWhenClosed=NO;bar.floatingPanel=YES;bar.hidesOnDeactivate=NO;
        bar.level=NSFloatingWindowLevel;bar.opaque=NO;bar.backgroundColor=NSColor.clearColor;
        bar.collectionBehavior=NSWindowCollectionBehaviorCanJoinAllSpaces|NSWindowCollectionBehaviorFullScreenAuxiliary;
        bar.appearance=[NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
        NSView *view=bar.contentView;view.wantsLayer=YES;
        view.layer.cornerRadius=24;view.layer.backgroundColor=[NSColor colorWithWhite:0.055 alpha:0.97].CGColor;
        view.layer.borderWidth=1.5;view.layer.borderColor=NSColor.systemMintColor.CGColor;
        title=[NSTextField labelWithString:[NSString stringWithUTF8String:text]];
        title.frame=NSMakeRect(20,13,247,21);title.lineBreakMode=NSLineBreakByTruncatingTail;
        title.textColor=NSColor.whiteColor;title.font=[NSFont systemFontOfSize:14 weight:NSFontWeightMedium];
        [view addSubview:title];toggle=control(@"Tạm dừng",2,267,90);control(@"Dừng",4,359,58);
        [bar orderFrontRegardless];ready=1;
    });
    return ready;
}
void cuUpdate(const char *text,int p){
    NSString *label=[[NSString alloc]initWithUTF8String:text];
    dispatch_async(dispatch_get_main_queue(),^{
        if(bar){title.stringValue=label;toggle.tag=p?3:2;toggle.title=p?@"Tiếp tục":@"Tạm dừng";
            [toggle setAccessibilityLabel:toggle.title];
            bar.contentView.layer.borderColor=(p?NSColor.systemOrangeColor:NSColor.systemMintColor).CGColor;}
    });
    [label release];
}
int cuEvent(void) {
    int n=atomic_exchange(&command,0);
    if(n==4)return n;
    if(atomic_load(&lost)||!tap||!CGEventTapIsEnabled(tap)||!cuReady())return 5;
    bool input=atomic_exchange(&changed,false);
    return n?n:(input?1:0);
}
void cuClose(void){
    onMain(^{
        if(source){CFRunLoopRemoveSource(CFRunLoopGetMain(),source,kCFRunLoopCommonModes);CFRelease(source);source=NULL;}
        if(tap){CFMachPortInvalidate(tap);CFRelease(tap);tap=NULL;}
        [bar close];[bar release];bar=nil;title=nil;toggle=nil;
    });
}
static BOOL editor(NSRunningApplication *app){
    return [app.bundleIdentifier isEqualToString:@"com.apple.TextEdit"] &&
        [app.bundleURL.path isEqualToString:@"/System/Applications/TextEdit.app"];
}
int cuLaunch(const char *file){
    @autoreleasepool{
        if(atomic_load(&revoked)||atomic_load(&lost)||!cuReady())return -1;
        NSURL *app=[NSURL fileURLWithPath:@"/System/Applications/TextEdit.app"];
        NSWorkspaceOpenConfiguration *config=[NSWorkspaceOpenConfiguration configuration];
        dispatch_semaphore_t done=dispatch_semaphore_create(0);
        dispatch_retain(done);
        __block BOOL ok=NO;
        void (^finish)(NSRunningApplication *, NSError *)=^(NSRunningApplication *a,NSError *e){
            ok=e==nil&&editor(a);dispatch_semaphore_signal(done);dispatch_release(done);
        };
        if(*file)[NSWorkspace.sharedWorkspace openURLs:@[[NSURL fileURLWithPath:[NSString stringWithUTF8String:file]]] withApplicationAtURL:app configuration:config completionHandler:finish];
        else [NSWorkspace.sharedWorkspace openApplicationAtURL:app configuration:config completionHandler:finish];
        if(dispatch_semaphore_wait(done,dispatch_time(DISPATCH_TIME_NOW,10LL*NSEC_PER_SEC))!=0){dispatch_release(done);return 0;}
        dispatch_release(done);
        for(int i=0;ok && i<30;i++){
            if(editor(NSWorkspace.sharedWorkspace.frontmostApplication))return 1;
            [NSThread sleepForTimeInterval:0.04];
        }
        return 0;
    }
}
static CFTypeRef attr(AXUIElementRef el,CFStringRef name){
    CFTypeRef v=NULL;if(el)AXUIElementCopyAttributeValue(el,name,&v);return v;
}
char *cuInspect(int whole){
    @autoreleasepool{
        NSRunningApplication *app=NSWorkspace.sharedWorkspace.frontmostApplication;
        if(!editor(app)||atomic_load(&revoked)||atomic_load(&lost)||!cuReady())return NULL;
        AXUIElementRef root=AXUIElementCreateApplication(app.processIdentifier);
        if(!root)return NULL;
        AXUIElementSetMessagingTimeout(root,1.0);
        AXUIElementRef window=(AXUIElementRef)attr(root,kAXFocusedWindowAttribute);
        NSString *kind=(NSString*)attr(window,kAXSubroleAttribute);
        CFTypeRef modal=attr(window,kAXModalAttribute);
        BOOL normal=[kind isEqualToString:@"AXStandardWindow"] && modal==kCFBooleanFalse;
        if(modal)CFRelease(modal);
        [kind release];
        AXUIElementRef el=(AXUIElementRef)attr(root,kAXFocusedUIElementAttribute);
        NSString *role=(NSString*)attr(el,kAXRoleAttribute);
        NSString *sub=(NSString*)attr(el,kAXSubroleAttribute);
        char *out=NULL;
        AXUIElementRef owner=(AXUIElementRef)attr(el,kAXWindowAttribute);
        if(normal&&window&&owner&&CFEqual(window,owner)&&[role isEqualToString:@"AXTextArea"]&&
           ![sub isEqualToString:@"AXSecureTextField"]&&!atomic_load(&revoked)){
            NSString *v=(NSString*)attr(el,whole?kAXValueAttribute:kAXSelectedTextAttribute);
            CFTypeRef again=attr(root,kAXFocusedUIElementAttribute);
            CFTypeRef active=attr(root,kAXFocusedWindowAttribute);
            if(active&&CFEqual(active,window)&&again&&CFEqual(el,again)&&[v isKindOfClass:NSString.class]&&
                v.length>0&&v.length<=4096&&v.UTF8String&&strlen(v.UTF8String)==[v lengthOfBytesUsingEncoding:NSUTF8StringEncoding]&&
                NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier==app.processIdentifier&&
                !atomic_load(&revoked)&&!atomic_load(&lost)&&cuReady())out=strdup(v.UTF8String);
            if(active)CFRelease(active);
            if(again)CFRelease(again);[v release];
        }
        if(owner)CFRelease(owner);if(window)CFRelease(window);
        [role release];[sub release];if(el)CFRelease(el);CFRelease(root);return out;
    }
}

int cuRearm(void) {
    if(atomic_load(&lost)||!cuReady()||!tap||!CGEventTapIsEnabled(tap))return 0;
    // Only an explicit Resume or one-shot approval calls this function.
    atomic_exchange(&changed,false);
    atomic_store(&revoked,false);
    if(atomic_load(&changed)||atomic_load(&command)) {
        atomic_store(&revoked,true);
        return 0;
    }
    return 1;
}

// Only this view receives these CGEvents. Delivery is synchronous and never
// posts to the window server, the key window, or another application's queue.
@interface KabinDraft : NSView
@property(nonatomic,assign) NSTextField *field;
@property(nonatomic,assign) BOOL held, selected, released;
@property(nonatomic,assign) int64_t nonce;
@end
@implementation KabinDraft
-(BOOL)accept:(NSEvent *)event {
    return self.nonce && event.CGEvent &&
        CGEventGetIntegerValueField(event.CGEvent,kCGEventSourceUserData)==self.nonce;
}
-(void)mouseDown:(NSEvent *)e {
    if([self accept:e]&&!self.held){
        self.held=YES;self.selected=YES;
        self.layer.borderColor=NSColor.systemTealColor.CGColor;
        if(!NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion){
            NSImageView *cursor=[NSImageView imageViewWithImage:
                [NSImage imageWithSystemSymbolName:@"cursorarrow.click.2" accessibilityDescription:nil]];
            cursor.contentTintColor=NSColor.systemTealColor;
            cursor.frame=NSMakeRect(378,80,30,30);
            [self addSubview:cursor];
            cursor.alphaValue=0.25;
            [NSAnimationContext runAnimationGroup:^(NSAnimationContext *ctx){
                ctx.duration=0.18;cursor.animator.alphaValue=1;
            } completionHandler:nil];
        }
    }
}
-(void)mouseUp:(NSEvent *)e {
    if([self accept:e]&&self.held){self.held=NO;self.released=YES;}
}
-(void)keyDown:(NSEvent *)e {
    if(![self accept:e]||self.held||!self.selected)return;
    UniChar chars[2];UniCharCount count=0;
    CGEventKeyboardGetUnicodeString(e.CGEvent,2,&count,chars);
    if(!count||count>2)return;
    self.held=YES;
    NSString *text=[NSString stringWithCharacters:chars length:count];
    self.field.stringValue=[self.field.stringValue stringByAppendingString:text];
}
-(void)keyUp:(NSEvent *)e {
    if([self accept:e]&&self.held){self.held=NO;self.released=YES;}
}
@end
static NSPanel *draft;
static KabinDraft *target;
static BOOL padLive(void){
    return bar && tap && CGEventTapIsEnabled(tap) && !atomic_load(&lost)
        && !atomic_load(&revoked) && !atomic_load(&command) && cuReady();
}
int cuPadOpen(void){
    __block int ok=0;
    onMain(^{
        if(!padLive()||draft)return;
        NSRect r=bar.frame;
        draft=[[NSPanel alloc] initWithContentRect:NSMakeRect(NSMinX(r),NSMinY(r)-130,428,120)
            styleMask:NSWindowStyleMaskBorderless|NSWindowStyleMaskNonactivatingPanel
            backing:NSBackingStoreBuffered defer:NO];
        draft.releasedWhenClosed=NO;draft.level=NSFloatingWindowLevel;
        draft.hidesOnDeactivate=NO;draft.ignoresMouseEvents=YES;
        target=[[KabinDraft alloc] initWithFrame:draft.contentView.bounds];
        draft.contentView=target;target.wantsLayer=YES;
        target.layer.borderWidth=2;target.layer.borderColor=NSColor.systemMintColor.CGColor;
        NSTextField *label=[NSTextField labelWithString:@"Kabin   ·   Bản nháp thử"];
        label.frame=NSMakeRect(18,86,390,22);[target addSubview:label];
        target.field=[NSTextField wrappingLabelWithString:@""];
        target.field.frame=NSMakeRect(18,10,390,70);
        [target addSubview:target.field];
        [draft orderFrontRegardless];ok=1;
    });
    return ok;
}
static int privatePair(KabinDraft *target,int click,const char *ch,const char *expected,CGPoint point,BOOL (*live)(void)){
    int result=-1;
    CGEventRef down,up;
    if(click){
        down=CGEventCreateMouseEvent(NULL,kCGEventLeftMouseDown,point,kCGMouseButtonLeft);
        up=CGEventCreateMouseEvent(NULL,kCGEventLeftMouseUp,point,kCGMouseButtonLeft);
    }else{
        down=CGEventCreateKeyboardEvent(NULL,0,true);
        up=CGEventCreateKeyboardEvent(NULL,0,false);
    }
    if(down&&up){
        if(!click){
            NSString *s=[NSString stringWithUTF8String:ch];UniChar text[2];
            [s getCharacters:text range:NSMakeRange(0,s.length)];
            CGEventKeyboardSetUnicodeString(down,s.length,text);
        }
        int64_t token=0;arc4random_buf(&token,sizeof(token));token|=1;
        target.nonce=token;target.released=NO;
        CGEventSetIntegerValueField(down,kCGEventSourceUserData,token);
        CGEventSetIntegerValueField(up,kCGEventSourceUserData,token);
        NSEvent *a=[NSEvent eventWithCGEvent:down],*b=[NSEvent eventWithCGEvent:up];
        if(a&&b&&live()){
            result=0;
            if(click){[target mouseDown:a];[target mouseUp:b];}
            else {[target keyDown:a];[target keyUp:b];}
            if(target.released&&!target.held&&target.selected&&
                [target.field.stringValue isEqualToString:[NSString stringWithUTF8String:expected]])result=1;
        }
        target.nonce=0;
    }
    if(down)CFRelease(down);
    if(up)CFRelease(up);
    return result;
}
int cuPair(int click,const char *ch,const char *expected){
    __block int result=-1;
    onMain(^{
        if(!padLive()||!draft.visible||target.window!=draft||target.held)return;
        NSPoint p=[draft convertPointToScreen:NSMakePoint(40,42)];
        CGPoint point=CGPointMake(p.x,NSMaxY(NSScreen.screens.firstObject.frame)-p.y);
        result=privatePair(target,click,ch,expected,point,padLive);
    });
    return result;
}
void cuPadClose(void){
    onMain(^{
        [draft close];[draft release];draft=nil;
        [target release];target=nil;
    });
}

#include "textedit.inc"
