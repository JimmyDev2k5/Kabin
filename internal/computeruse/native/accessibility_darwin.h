// AX permissions, node attributes and the read-only editor test precondition.
int cuPermission(void) {return AXIsProcessTrusted();}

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
    if(!d||
        inputRevoked()||atomic_load(&command)||!cuReady())return NO;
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
