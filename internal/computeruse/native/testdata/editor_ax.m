// Exercise the real macOS AX transport against this process only. The
// off-screen window is never made key and receives no system mouse/keys.
#import <ApplicationServices/ApplicationServices.h>
// Keep the offscreen provider deterministic when a user is typing elsewhere.
static uint32_t counts[64];
#define CGEventSourceCounterForEventType(source,type) counts[(type) & 63]
#import "../device_darwin.m"
#include <assert.h>
#include <unistd.h>

static void checkArea(AXUIElementRef area, BOOL stream) {
    assert(sameAttribute(area,kAXRoleAttribute,kAXTextAreaRole));
    assert(editable(area,kAXSelectedTextAttribute));
    assert(editable(area,kAXSelectedTextRangeAttribute));
    CFRange start=CFRangeMake(0,0);
    AXValueRef caret=AXValueCreate(kAXValueCFRangeType,&start);
    assert(AXUIElementSetAttributeValue(area,kAXSelectedTextRangeAttribute,caret)==kAXErrorSuccess);
    CFRelease(caret);
    NSString *expected=@"";
    NSArray *example=@[@"Chào",@" 🙂 ",@"Việt",@" Nam"];
    char line[64];
    if(stream){puts("ready");fflush(stdout);}
    for(NSUInteger i=0;stream||i<example.count;i++){
        NSString *s;
        if(stream){
            if(!fgets(line,sizeof(line),stdin))break;
            assert(strchr(line,'\n'));
            line[strcspn(line,"\n")]=0;
            s=[NSString stringWithUTF8String:line];
            assert(s.length>0 && s.length<=8);
        }else s=example[i];
        assert(AXUIElementSetAttributeValue(area,kAXSelectedTextAttribute,(CFStringRef)s)==kAXErrorSuccess);
        expected=[expected stringByAppendingString:s];
        assert(sameAttribute(area,kAXNumberOfCharactersAttribute,(CFNumberRef)@(expected.length)));
        assert(sameAttribute(area,kAXValueAttribute,(CFStringRef)expected));
        CFTypeRef range=attr(area,kAXSelectedTextRangeAttribute);
        CFRange r;
        assert(range && AXValueGetValue((AXValueRef)range,kAXValueCFRangeType,&r));
        assert(!r.length && r.location==expected.length);
        CFRelease(range);
        if(stream){puts(expected.UTF8String);fflush(stdout);}
    }
}
int main(int argc,char **argv) {
    @autoreleasepool {
        alarm(10);
        [NSApplication sharedApplication];
        NSWindow *window=[[NSWindow alloc] initWithContentRect:NSMakeRect(-3000,-3000,480,480)
            styleMask:NSWindowStyleMaskTitled backing:NSBackingStoreBuffered defer:NO];
        window.alphaValue=0;
        NSTextView *view=[[NSTextView alloc]initWithFrame:NSMakeRect(0,0,480,480)];
        [window setContentView:view];
        [window makeFirstResponder:view];
        [window orderBack:nil];
        dispatch_async(dispatch_get_main_queue(),^{
            @autoreleasepool {
                AXUIElementRef root=AXUIElementCreateApplication(getpid());
                NSArray *windows=(NSArray *)attr(root,kAXWindowsAttribute);
                assert(windows.count==1);
                AXUIElementRef w=(AXUIElementRef)windows.firstObject;
                assert(sameAttribute(w,kAXSubroleAttribute,kAXStandardWindowSubrole));
                assert(sameAttribute(w,kAXModalAttribute,kCFBooleanFalse));
                CFTypeRef url=NULL;
                AXError status=AXUIElementCopyAttributeValue(w,kAXDocumentAttribute,&url);
                assert(status==kAXErrorNoValue || status==kAXErrorAttributeUnsupported ||
                    (status==kAXErrorSuccess && url && CFEqual(url,CFSTR(""))));
                if(url)CFRelease(url);
                NSArray *children=(NSArray *)attr(w,kAXChildrenAttribute);
                AXUIElementRef area=NULL;
                for(id child in children) {
                    if(sameAttribute((AXUIElementRef)child,kAXRoleAttribute,kAXTextAreaRole))area=(AXUIElementRef)child;
                }
                assert(area && sameAttribute(area,kAXWindowAttribute,w));
                atomic_store(&baseline,inputCount());
                counts[NSEventTypeMouseEntered]++;
                counts[NSEventTypeMouseExited]++;
                assert(!inputRevoked());
                CGEventType inputs[]={kCGEventMouseMoved,kCGEventLeftMouseDown,kCGEventLeftMouseUp,
                    kCGEventKeyDown,kCGEventKeyUp,kCGEventScrollWheel,kCGEventFlagsChanged,kCGEventOtherMouseDragged};
                for(size_t i=0;i<sizeof(inputs)/sizeof(*inputs);i++){
                    counts[inputs[i]]++;
                    assert(inputRevoked());
                    atomic_store(&baseline,inputCount());
                }
                UIContext session={.pid=getpid(),.app=root,.window=w,
                   .nodes=[NSMutableArray array],.descriptions=[NSMutableArray array]};
                uiRefresh(&session);
                assert(session.nodes.count==1 && [session.descriptions[0][@"action"] isEqual:@"fill"]);
                assert(uiInsert(NULL,area,@"Hà Nội"));
                uiRefresh(&session);
                assert([session.descriptions[0][@"state"] isEqual:@"filled"] &&
                  [session.descriptions[0][@"action"] isEqual:@""]);
                uiRememberFill(&session,area,@"Hà Nội");
                uiRefresh(&session);
                assert(uiFillIntact(&session));
                assert(AXUIElementSetAttributeValue(area,kAXValueAttribute,CFSTR("Hà Nam"))==kAXErrorSuccess);
                uiRefresh(&session);
                assert([session.descriptions[0][@"state"] isEqual:@"filled"] && !uiFillIntact(&session));
                uiForgetFill(&session);
                assert(AXUIElementSetAttributeValue(area,kAXValueAttribute,CFSTR(""))==kAXErrorSuccess);
                checkArea(area,argc==2&&strcmp(argv[1],"--receive")==0);
                if(argc==1){
                    NSButton *box=[NSButton checkboxWithTitle:@"Show panel" target:nil action:nil];
                    box.frame=NSMakeRect(0,0,200,48);
                    window.contentView=box;
                    uiRefresh(&session);
                    assert(session.nodes.count>0);
                    NSUInteger n=[session.descriptions indexOfObjectPassingTest:^BOOL(NSDictionary *v,NSUInteger i,BOOL *stop){
                        return [v[@"label"] isEqual:@"Show panel"] && [v[@"action"] isEqual:@"click"];
                    }];
                    assert(n!=NSNotFound);
                    assert(AXUIElementPerformAction((AXUIElementRef)session.nodes[n],kAXPressAction)==kAXErrorSuccess);
                    uiRefresh(&session);
                    assert([session.descriptions[n][@"state"] isEqual:@"on"]);
                }
                [children release];[windows release];CFRelease(root);
                puts("AX insert and readback verified");
                exit(0);
            }
        });
        [NSApp run];
    }
}
