// Included by device_darwin.m. Only the foreground Apple TextEdit document
// may receive an edit. No pasteboard, synthetic key queue or screen pixels.
int cuPermission(int which) {
    return which==1 ? AXIsProcessTrusted() : CGPreflightListenEventAccess();
}
int cuSettings(int which) {
    __block BOOL opened=NO;
    onMain(^{
        // Ask from the signed application itself so macOS lists the right
        // bundle. Only the user can grant access in System Settings.
        if(which==1 && !AXIsProcessTrusted()){
            NSDictionary *options=@{(NSString *)kAXTrustedCheckOptionPrompt:@YES};
            AXIsProcessTrustedWithOptions((CFDictionaryRef)options);
        }else if(which==2 && !CGPreflightListenEventAccess()){
            CGRequestListenEventAccess();
        }
        NSString *url=which==1?
            @"x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility":
            @"x-apple.systempreferences:com.apple.preference.security?Privacy_ListenEvent";
        opened=[NSWorkspace.sharedWorkspace openURL:[NSURL URLWithString:url]];
    });
    return opened;
}

typedef struct {
    pid_t pid;
    AXUIElementRef app,window,area;
} EditorDraft;

static BOOL sameAttribute(AXUIElementRef e, CFStringRef key,CFTypeRef expected) {
    CFTypeRef v=attr(e,key);
    BOOL same=v && expected && CFEqual(v,expected);
    if(v)CFRelease(v);
    return same;
}
static BOOL editable(AXUIElementRef area,CFStringRef key) {
    Boolean yes=false;
    return AXUIElementIsAttributeSettable(area,key,&yes)==kAXErrorSuccess && yes;
}
static BOOL textEditActive(EditorDraft *d) {
    if(!d||!tap||!CGEventTapIsEnabled(tap)||atomic_load(&lost)||
        atomic_load(&revoked)||atomic_load(&command)||!cuReady())return NO;
    NSRunningApplication *app=NSWorkspace.sharedWorkspace.frontmostApplication;
    return editor(app) && app.processIdentifier==d->pid;
}
static BOOL draftBound(EditorDraft *d) {
    if(!textEditActive(d)||
       !sameAttribute(d->app,kAXFocusedWindowAttribute,d->window)||
       !sameAttribute(d->app,kAXFocusedUIElementAttribute,d->area)||
       !sameAttribute(d->area,kAXWindowAttribute,d->window)||
       !sameAttribute(d->window,kAXSubroleAttribute,kAXStandardWindowSubrole)||
       !sameAttribute(d->window,kAXModalAttribute,kCFBooleanFalse)||
       !sameAttribute(d->area,kAXRoleAttribute,kAXTextAreaRole)||
       sameAttribute(d->area,kAXSubroleAttribute,kAXSecureTextFieldSubrole))return NO;
    // Never edit a file-backed window. Reject timeouts and ambiguous replies.
    CFTypeRef url=NULL;
    AXError status=AXUIElementCopyAttributeValue(d->window,kAXDocumentAttribute,&url);
    BOOL untitled=status==kAXErrorNoValue || status==kAXErrorAttributeUnsupported ||
        (status==kAXErrorSuccess && url && CFEqual(url,CFSTR("")));
    if(url)CFRelease(url);
    return untitled && textEditActive(d);
}

static BOOL draftMatches(EditorDraft *d, NSString *expected) {
    if(!draftBound(d))return NO;
    // Check length before requesting any value, especially on initial bind.
    if(!sameAttribute(d->area,kAXNumberOfCharactersAttribute,(CFNumberRef)@(expected.length)))return NO;
    CFTypeRef range=attr(d->area,kAXSelectedTextRangeAttribute);
    CFRange caret;
    BOOL ok=range && CFGetTypeID(range)==AXValueGetTypeID() &&
        AXValueGetValue((AXValueRef)range,kAXValueCFRangeType,&caret) &&
        caret.location==(CFIndex)expected.length && caret.length==0;
    if(range)CFRelease(range);
    return ok && textEditActive(d) &&
        sameAttribute(d->area,kAXValueAttribute,(CFStringRef)expected) && draftBound(d);
}

void cuReleaseDraft(void *ptr) {
    EditorDraft *d=ptr;
    if(!d)return;
    if(d->window)CFRelease(d->window);
    if(d->area)CFRelease(d->area);
    if(d->app)CFRelease(d->app);
    free(d);
}
void *cuBindBlank(void) {
    @autoreleasepool {
        NSRunningApplication *front=NSWorkspace.sharedWorkspace.frontmostApplication;
        if(!editor(front))return NULL;
        EditorDraft *d=calloc(1,sizeof(*d));
        if(!d)return NULL;
        d->pid=front.processIdentifier;
        if(textEditActive(d))d->app=AXUIElementCreateApplication(d->pid);
        if(d->app){
            AXUIElementSetMessagingTimeout(d->app,0.8);
            d->window=(AXUIElementRef)attr(d->app,kAXFocusedWindowAttribute);
            d->area=(AXUIElementRef)attr(d->app,kAXFocusedUIElementAttribute);
        }
        pid_t wp=0,ep=0;
        if(d->window && d->area && AXUIElementGetPid(d->window,&wp)==kAXErrorSuccess &&
           AXUIElementGetPid(d->area,&ep)==kAXErrorSuccess && wp==d->pid && ep==wp){
            AXUIElementSetMessagingTimeout(d->window,0.8);
            AXUIElementSetMessagingTimeout(d->area,0.8);
            if(draftMatches(d,@"") && editable(d->area,kAXSelectedTextRangeAttribute) &&
                editable(d->area,kAXSelectedTextAttribute))return d;
        }
        cuReleaseDraft(d);
        return NULL;
    }
}
// Warp only after a hit test against this exact text area. Never click the
// screen position. AX sets the insertion point directly on the pinned element.
static void pointToDraft(EditorDraft *d) {
    CFTypeRef pos=attr(d->area,kAXPositionAttribute);
    CFTypeRef size=attr(d->area,kAXSizeAttribute);
    CGPoint origin;
    CGSize bounds;
    if(pos && size && CFGetTypeID(pos)==AXValueGetTypeID() && CFGetTypeID(size)==AXValueGetTypeID() &&
       AXValueGetValue((AXValueRef)pos,kAXValueCGPointType,&origin) &&
       AXValueGetValue((AXValueRef)size,kAXValueCGSizeType,&bounds) && bounds.width>52 && bounds.height>40){
        CGPoint point=CGPointMake(origin.x+26,origin.y+20);
        AXUIElementRef system=AXUIElementCreateSystemWide(),hit=NULL;
        if(system && AXUIElementCopyElementAtPosition(system,point.x,point.y,&hit)==kAXErrorSuccess &&
           hit && CFEqual(hit,d->area) && textEditActive(d))
            CGWarpMouseCursorPosition(point);
        if(hit)CFRelease(hit);
        if(system)CFRelease(system);
    }
    if(pos)CFRelease(pos);
    if(size)CFRelease(size);
}
// -2 changed before dispatch, -1 takeover before dispatch, 0 uncertain, 1 verified.
int cuDraftEdit(void *ptr,const char *before,const char *chunk) {
    @autoreleasepool {
        EditorDraft *d=ptr;
        NSString *prefix=[NSString stringWithUTF8String:before];
        NSString *piece=[NSString stringWithUTF8String:chunk];
        if(!d||!piece||!prefix)return -2;
        if(!draftMatches(d,prefix))return atomic_load(&revoked)?-1:-2;
        AXError result;
        if(!piece.length){
            pointToDraft(d);
            CFRange start=CFRangeMake(0,0);
            AXValueRef caret=AXValueCreate(kAXValueCFRangeType,&start);
            if(!caret)return -2;
            if(!textEditActive(d)){CFRelease(caret);return -1;}
            result=AXUIElementSetAttributeValue(d->area,kAXSelectedTextRangeAttribute,caret);
            CFRelease(caret);
        }else{
            if(!textEditActive(d))return -1;
            result=AXUIElementSetAttributeValue(d->area,kAXSelectedTextAttribute,(CFStringRef)piece);
        }
        if(result!=kAXErrorSuccess)return 0;
        return draftMatches(d,[prefix stringByAppendingString:piece])?1:0;
    }
}


// Only the standard File > New item, with TextEdit's unmodified Cmd-N
// equivalent. A custom shortcut or unsupported locale falls back to handoff.
static AXUIElementRef fileNew(AXUIElementRef app) {
    AXUIElementRef bar=(AXUIElementRef)attr(app,kAXMenuBarAttribute);
    NSArray *menus=[(NSArray *)attr(bar,kAXChildrenAttribute) autorelease];
    if(bar)CFRelease(bar);
    if(![menus isKindOfClass:NSArray.class]||menus.count>32)return NULL;
    for(id entry in menus){
        AXUIElementRef file=(AXUIElementRef)entry;
        if(!sameAttribute(file,kAXTitleAttribute,CFSTR("File")) &&
           !sameAttribute(file,kAXTitleAttribute,CFSTR("Tệp")))continue;
        NSArray *sub=[(NSArray *)attr(file,kAXChildrenAttribute) autorelease];
        if(sub.count!=1)return NULL;
        NSArray *items=[(NSArray *)attr((AXUIElementRef)sub.firstObject,kAXChildrenAttribute) autorelease];
        if(items.count>96)return NULL;
        for(id child in items){
            AXUIElementRef item=(AXUIElementRef)child;
            if((sameAttribute(item,kAXTitleAttribute,CFSTR("New")) ||
                sameAttribute(item,kAXTitleAttribute,CFSTR("Mới"))) &&
               sameAttribute(item,kAXRoleAttribute,kAXMenuItemRole) &&
               sameAttribute(item,kAXEnabledAttribute,kCFBooleanTrue) &&
               sameAttribute(item,kAXMenuItemCmdModifiersAttribute,(CFNumberRef)@0) &&
               (sameAttribute(item,kAXMenuItemCmdCharAttribute,CFSTR("N")) ||
                sameAttribute(item,kAXMenuItemCmdCharAttribute,CFSTR("n"))))return item;
        }
    }
    return NULL;
}
int cuNewDocument(void **out) {
    @autoreleasepool {
        EditorDraft current={.pid=NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier};
        if(!textEditActive(&current))return -2;
        current.app=AXUIElementCreateApplication(current.pid);
        if(!current.app)return -2;
        AXUIElementSetMessagingTimeout(current.app,0.8);
        current.window=(AXUIElementRef)attr(current.app,kAXFocusedWindowAttribute);
        NSArray *old=[(NSArray *)attr(current.app,kAXWindowsAttribute) autorelease];
        int result=-2;
        if(current.window && [old containsObject:(id)current.window] &&
           sameAttribute(current.window,kAXSubroleAttribute,kAXStandardWindowSubrole) &&
           sameAttribute(current.window,kAXModalAttribute,kCFBooleanFalse)){
            AXUIElementRef item=fileNew(current.app);
            pid_t pid=0;
            if(item && AXUIElementGetPid(item,&pid)==kAXErrorSuccess && pid==current.pid &&
               sameAttribute(current.app,kAXFocusedWindowAttribute,current.window) && textEditActive(&current)){
                result=0;
                if(AXUIElementPerformAction(item,kAXPressAction)==kAXErrorSuccess){
                    for(int i=0;i<25 && textEditActive(&current);i++){
                        EditorDraft *next=cuBindBlank();
                        if(next && next->pid==current.pid && ![old containsObject:(id)next->window]){
                            *out=next;
                            result=1;
                            break;
                        }
                        cuReleaseDraft(next);
                        [NSThread sleepForTimeInterval:0.04];
                    }
                }
            }
        }
        if(current.window)CFRelease(current.window);
        CFRelease(current.app);
        return result;
    }
}
