#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>
#import <QuartzCore/QuartzCore.h>
#include <stdatomic.h>

static NSPanel *bar;
static atomic_int command;
static atomic_bool reported;
static atomic_uint baseline;

// Crossing a window boundary can generate mouseEntered/mouseExited even
// with a stationary pointer when a window appears. Count only input events,
// without reading any key values or mouse positions.
static uint32_t inputCount(void) {
    static const CGEventType types[]={
        kCGEventMouseMoved,kCGEventLeftMouseDown,kCGEventLeftMouseUp,kCGEventLeftMouseDragged,
        kCGEventRightMouseDown,kCGEventRightMouseUp,kCGEventRightMouseDragged,
        kCGEventOtherMouseDown,kCGEventOtherMouseUp,kCGEventOtherMouseDragged,
        kCGEventKeyDown,kCGEventKeyUp,kCGEventFlagsChanged,kCGEventScrollWheel,
        kCGEventTabletPointer,kCGEventTabletProximity
    };
    uint32_t n=0;
    for(size_t i=0;i<sizeof(types)/sizeof(*types);i++)
        n+=CGEventSourceCounterForEventType(kCGEventSourceStateCombinedSessionState,types[i]);
    return n;
}
static BOOL inputRevoked(void) {
    return inputCount()!=atomic_load(&baseline);
}
@interface KabinIsland : NSPanel
@end
@implementation KabinIsland
-(void)act:(NSButton *)sender {
    if (atomic_load(&command)!=4) atomic_store(&command,sender.tag);
}
@end
int cuReady(void){
    if(!AXIsProcessTrusted())return 0;
    CFDictionaryRef session=CGSessionCopyCurrentDictionary();
    if(!session)return 0;
    BOOL live=CFDictionaryGetValue(session,kCGSessionOnConsoleKey)==kCFBooleanTrue &&
        CFDictionaryGetValue(session,CFSTR("CGSSessionScreenIsLocked"))!=kCFBooleanTrue;
    CFRelease(session);
    return live;
}
static void onMain(dispatch_block_t b){if(NSThread.isMainThread)b();else dispatch_sync(dispatch_get_main_queue(),b);}
// This runs in the Chat process, which owns the minimized window.
// A separate LSUIElement cannot deactivate its parent.
void cuYieldAfterMinimize(void) {
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 300 * NSEC_PER_MSEC), dispatch_get_main_queue(), ^{
        if (!NSApp.isActive || NSApp.keyWindow) return;
        for (NSWindow *w in NSApp.windows) {
            if (w.isMiniaturized) { [NSApp deactivate]; break; }
        }
    });
}
#include "cursor_darwin.h"
int cuEvent(void) {
    int n=atomic_exchange(&command,0);
    if(n==4)return n;
    if(!cuReady())return 5;
    if(n)return n;
    return inputRevoked()&&!atomic_exchange(&reported,true)?1:0;
}
static BOOL editor(NSRunningApplication *app){
    return [app.bundleIdentifier isEqualToString:@"com.apple.TextEdit"] &&
        [app.bundleURL.path isEqualToString:@"/System/Applications/TextEdit.app"];
}
static CFTypeRef attr(AXUIElementRef el,CFStringRef name){
    CFTypeRef v=NULL;if(el)AXUIElementCopyAttributeValue(el,name,&v);return v;
}
char *cuInspect(void){
    @autoreleasepool{
        NSRunningApplication *app=NSWorkspace.sharedWorkspace.frontmostApplication;
        if(!editor(app)||inputRevoked()||!cuReady())return NULL;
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
           ![sub isEqualToString:@"AXSecureTextField"]&&!inputRevoked()){
            NSString *v=(NSString*)attr(el,kAXValueAttribute);
            CFTypeRef again=attr(root,kAXFocusedUIElementAttribute);
            CFTypeRef active=attr(root,kAXFocusedWindowAttribute);
            if(active&&CFEqual(active,window)&&again&&CFEqual(el,again)&&[v isKindOfClass:NSString.class]&&
                v.length>0&&v.length<=4096&&v.UTF8String&&strlen(v.UTF8String)==[v lengthOfBytesUsingEncoding:NSUTF8StringEncoding]&&
                NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier==app.processIdentifier&&
                !inputRevoked()&&cuReady())out=strdup(v.UTF8String);
            if(active)CFRelease(active);
            if(again)CFRelease(again);[v release];
        }
        if(owner)CFRelease(owner);if(window)CFRelease(window);
        [role release];[sub release];if(el)CFRelease(el);CFRelease(root);return out;
    }
}

int cuRearm(void) {
    if(!cuReady()||atomic_load(&command))return 0;
    atomic_store(&baseline,inputCount());
    atomic_store(&reported,false);
    return !inputRevoked()&&!atomic_load(&command);
}

static BOOL sessionActive(void){
    return bar
        && !inputRevoked() && !atomic_load(&command) && cuReady();
}
#include "accessibility_darwin.h"
#include "ui_darwin.h"
