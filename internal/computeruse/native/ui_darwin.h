// AX application/window references stay local for the lifetime of a single grant.
typedef struct {
    pid_t pid;
    atomic_bool cancelled;
    AXUIElementRef app, window;
    AXUIElementRef lastField;
    NSString *expectedText;
    NSMutableArray *nodes, *descriptions;
} UIContext;

static char *uiJSON(id value) {
    NSData *data=[NSJSONSerialization dataWithJSONObject:value options:0 error:NULL];
    return data ? strndup(data.bytes,data.length) : NULL;
}
char *cuFrontUI(void) {
    @autoreleasepool {
        if(!sessionActive())return NULL;
        NSRunningApplication *app=NSWorkspace.sharedWorkspace.frontmostApplication;
        // Wait briefly for the host to finish minimizing its window.
        for(int i=0;i<15 && [app.bundleIdentifier isEqual:@"com.kabin.desktop"] && sessionActive();i++){
            [NSThread sleepForTimeInterval:0.035];
            app=NSWorkspace.sharedWorkspace.frontmostApplication;
        }
        NSString *path=app.bundleURL.path, *name=app.localizedName, *bundle=app.bundleIdentifier;
        if(!path.length||!name.length||app.processIdentifier<=0||app.processIdentifier==getpid()||
           [@[@"com.kabin.desktop",@"com.kabin.computeruse",@"com.apple.Terminal",@"com.googlecode.iterm2",@"com.apple.keychainaccess",
              @"com.apple.SecurityAgent",@"com.apple.loginwindow"] containsObject:bundle])return NULL;
        NSString *key=@"other";
        if([bundle hasPrefix:@"com.google.Chrome"])key=@"chrome";
        else if([bundle isEqualToString:@"com.apple.TextEdit"])key=@"editor";
        return uiJSON(@{@"key":key,@"name":name,@"pid":@(app.processIdentifier),@"path":path});
    }
}
void cuCancelUI(void *ptr){atomic_store(&((UIContext*)ptr)->cancelled,true);}
static BOOL uiBound(UIContext *s) {
    return s && !atomic_load(&s->cancelled) && sessionActive() && NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier==s->pid &&
      sameAttribute(s->app,kAXFocusedWindowAttribute,s->window) &&
      !sameAttribute(s->window,kAXModalAttribute,kCFBooleanTrue);
}
// Only retain text we just produced, never an existing field value. A
// nonempty field alone cannot prove a draft survived switching applications.
static void uiForgetFill(UIContext *s) {
    if(s->lastField)CFRelease(s->lastField);
    s->lastField=NULL;
    [s->expectedText release];s->expectedText=nil;
}
static void uiRememberFill(UIContext *s,AXUIElementRef field,NSString *text) {
    uiForgetFill(s);
    s->lastField=(AXUIElementRef)CFRetain(field);
    s->expectedText=[text copy];
}
static BOOL uiFillIntact(UIContext *s) {
    if(!s->lastField)return YES;
    return [s->nodes containsObject:(id)s->lastField] &&
        sameAttribute(s->lastField,kAXValueAttribute,(CFStringRef)s->expectedText);
}
void cuReleaseUI(void *ptr) {
    UIContext *s=ptr;
    if(!s)return;
    uiForgetFill(s);
    [s->nodes release];[s->descriptions release];
    if(s->app)CFRelease(s->app);
    if(s->window)CFRelease(s->window);
    free(s);
}
void *cuBindUI(int pid) {
    @autoreleasepool {
        if(!sessionActive()||NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier!=pid)return NULL;
        UIContext *s=calloc(1,sizeof(*s));
        if(!s)return NULL;
        s->pid=pid;s->app=AXUIElementCreateApplication(pid);
        if(s->app) AXUIElementSetMessagingTimeout(s->app,0.5);
        s->window=(AXUIElementRef)attr(s->app,kAXFocusedWindowAttribute);
        if(!s->window || !uiBound(s)){cuReleaseUI(s);return NULL;}
        s->nodes=[NSMutableArray new];s->descriptions=[NSMutableArray new];
        return s;
    }
}

static NSString *uiString(AXUIElementRef node,CFStringRef key) {
    id value=[(id)attr(node,key) autorelease];
    return [value isKindOfClass:NSString.class] ? value : @"";
}
static BOOL uiEmpty(AXUIElementRef node) {
    CFTypeRef n=attr(node,kAXNumberOfCharactersAttribute);
    if(n){
        BOOL empty=CFEqual(n,(CFNumberRef)@0);
        CFRelease(n);
        if(!empty)return NO;
    }
    return sameAttribute(node,kAXValueAttribute,CFSTR(""));
}
static NSDictionary *uiDescribe(AXUIElementRef node,NSString *role) {
    NSString *kind=@{@"AXButton":@"button",@"AXLink":@"link",@"AXCheckBox":@"checkbox",
        @"AXRadioButton":@"radio",@"AXTab":@"tab",@"AXMenuItem":@"menuitem",
        @"AXTextField":@"textbox",@"AXTextArea":@"textbox",@"AXComboBox":@"combobox",
        @"AXPopUpButton":@"button",@"AXDisclosureTriangle":@"button"}[role];
    if(!kind || sameAttribute(node,kAXEnabledAttribute,kCFBooleanFalse) ||
       sameAttribute(node,kAXSubroleAttribute,kAXSecureTextFieldSubrole) ||
       sameAttribute(node,CFSTR("AXProtectedContent"),kCFBooleanTrue))return nil;
    NSString *name=uiString(node,kAXTitleAttribute);
    if(!name.length)name=uiString(node,kAXDescriptionAttribute);
    if(!name.length)name=uiString(node,kAXPlaceholderValueAttribute);
    NSString *state=@"", *action=@"";
    if([kind isEqual:@"textbox"]){
        if(!name.length)name=@"Text area";
        if(sameAttribute(node,kAXSubroleAttribute,CFSTR("AXSearchField")))kind=@"searchbox";
        BOOL empty=uiEmpty(node);
        state=empty?@"empty":@"filled";
        if(empty && (editable(node,kAXValueAttribute)||editable(node,kAXSelectedTextAttribute)))action=@"fill";
    }else{
        CFArrayRef acts=NULL;
        if(AXUIElementCopyActionNames(node,&acts)==kAXErrorSuccess && acts){
            if([(NSArray*)acts containsObject:(NSString*)kAXPressAction])action=@"click";
            CFRelease(acts);
        }
        if([kind isEqual:@"checkbox"]||[kind isEqual:@"radio"]||[kind isEqual:@"tab"]){
            id value=[(id)attr(node,kAXValueAttribute) autorelease];
            if([value isKindOfClass:NSNumber.class])state=[value boolValue]?@"on":@"off";
        }else if(sameAttribute(node,kAXExpandedAttribute,kCFBooleanTrue))state=@"expanded";
    }
    if(!name.length||name.length>96)return nil;
    return @{@"role":kind,@"label":name,@"state":state,@"action":action};
}

static void uiWalk(UIContext *s,AXUIElementRef node,int depth,int *budget,CFAbsoluteTime until) {
    if(depth>18||*budget<=0||s->nodes.count>=64||CFAbsoluteTimeGetCurrent()>until||
       atomic_load(&s->cancelled)||inputRevoked()||atomic_load(&command))return;
    (*budget)--;
    pid_t pid=0;
    if(AXUIElementGetPid(node,&pid)!=kAXErrorSuccess||pid!=s->pid)return;
    NSString *role=uiString(node,kAXRoleAttribute);
    if(sameAttribute(node,CFSTR("AXHidden"),kCFBooleanTrue))return;
    NSDictionary *desc=uiDescribe(node,role);
    if(desc){[s->nodes addObject:(id)node];[s->descriptions addObject:desc];}
    if([role isEqual:@"AXTextField"]||[role isEqual:@"AXTextArea"]||[role isEqual:@"AXSecureTextField"])return;
    CFArrayRef children=NULL;
    if(AXUIElementCopyAttributeValues(node,kAXChildrenAttribute,0,128,&children)!=kAXErrorSuccess||!children)return;
    for(id obj in (NSArray*)children){
        if(CFGetTypeID((CFTypeRef)obj)==AXUIElementGetTypeID())
            uiWalk(s,(AXUIElementRef)obj,depth+1,budget,until);
    }
    CFRelease(children);
}

static void uiRefresh(UIContext *s) {
    [s->nodes removeAllObjects];[s->descriptions removeAllObjects];
    int budget=512;
    uiWalk(s,s->window,0,&budget,CFAbsoluteTimeGetCurrent()+4);
}
// Accessibility reports global points from the top of the primary display.
// Geometry stays in the helper. It never determines where to click or type.
static void pointAtUI(AXUIElementRef node, BOOL window, BOOL fill) {
    CFTypeRef pos=attr(node,kAXPositionAttribute), size=attr(node,kAXSizeAttribute);
    CGPoint p; CGSize d;
    BOOL valid=pos && size && CFGetTypeID(pos)==AXValueGetTypeID() && CFGetTypeID(size)==AXValueGetTypeID() &&
        AXValueGetValue((AXValueRef)pos,kAXValueCGPointType,&p) &&
        AXValueGetValue((AXValueRef)size,kAXValueCGSizeType,&d);
    if (pos) CFRelease(pos);
    if (size) CFRelease(size);
    if (!valid || !isfinite(p.x) || !isfinite(p.y) || !isfinite(d.width) || !isfinite(d.height) ||
        d.width<=0 || d.height<=0) return;
    onMain(^{
        if (!bar || phase==Paused || phase==Hidden || (window && phase!=Reading)) return;
        CGFloat x=window?d.width*0.64:fill?MIN(24,d.width/2):d.width/2;
        CGFloat y=window?MIN(64,d.height/3):fill?MIN(26,d.height/2):d.height/2;
        NSPoint point=NSMakePoint(p.x+x, NSMaxY(NSScreen.screens.firstObject.frame)-p.y-y);
        showCursor(point, YES);
    });
}
char *cuObserveUI(void *ptr) {
    @autoreleasepool {
        UIContext *s=ptr;
        if(!uiBound(s))return NULL;
        pointAtUI(s->window,YES,NO);
        uiRefresh(s);
        return uiFillIntact(s) && uiBound(s)?uiJSON(s->descriptions):NULL;
    }
}
static BOOL uiInsert(UIContext *s,AXUIElementRef node,NSString *text) {
    CFStringRef key=editable(node,kAXValueAttribute)?kAXValueAttribute:kAXSelectedTextAttribute;
    return uiEmpty(node) && (!s || uiBound(s)) &&
       AXUIElementSetAttributeValue(node,key,(CFStringRef)text)==kAXErrorSuccess &&
       sameAttribute(node,kAXValueAttribute,(CFStringRef)text);
}
int cuApplyUI(void *ptr,int index,int fill,const char *value) {
    @autoreleasepool {
        UIContext *s=ptr;
        if(!uiBound(s)||index<0||index>=s->nodes.count)return -1;
        AXUIElementRef node=(AXUIElementRef)[[s->nodes[index] retain] autorelease];
        NSDictionary *desc=[[s->descriptions[index] retain] autorelease];
        pointAtUI(node,NO,fill);
        [NSThread sleepForTimeInterval:0.16];
        if(!uiBound(s))return -1;
        uiRefresh(s);
        BOOL valid=uiFillIntact(s) && index<s->nodes.count && CFEqual(node,(CFTypeRef)s->nodes[index]) &&
            [desc isEqual:s->descriptions[index]] && [desc[@"action"] isEqual:(fill?@"fill":@"click")];
        [s->nodes removeAllObjects];[s->descriptions removeAllObjects];
        if(!valid||!uiBound(s))return -1;
        if(fill){
            NSString *text=[NSString stringWithUTF8String:value];
            if(!uiInsert(s,node,text))return 0;
            uiRememberFill(s,node,text);
            return 1;
        }
        // A click can intentionally navigate away or submit the field.
        uiForgetFill(s);
        return AXUIElementPerformAction(node,kAXPressAction)==kAXErrorSuccess;
    }
}

int cuCustomApp(const char *raw) {
    @autoreleasepool {
        NSBundle *app=[NSBundle bundleWithPath:[NSString stringWithUTF8String:raw]];
        NSString *bundle=app.bundleIdentifier;
        return bundle.length && [app.infoDictionary[@"CFBundlePackageType"] isEqual:@"APPL"] &&
            [NSFileManager.defaultManager isExecutableFileAtPath:app.executablePath] &&
            ![bundle hasPrefix:@"com.google.Chrome"] &&
            ![@[@"com.apple.TextEdit",@"com.kabin.desktop",@"com.kabin.computeruse",@"com.apple.Terminal",@"com.googlecode.iterm2",
                @"com.apple.keychainaccess",@"com.apple.SecurityAgent",@"com.apple.loginwindow",
                @"com.apple.ScriptEditor2",@"com.apple.Automator"] containsObject:bundle] &&
            ![bundle isEqual:NSBundle.mainBundle.bundleIdentifier];
    }
}

// A return to an already bound app must not silently reopen a closed window.
int cuActivateApp(const char *raw, int pid) {
    @autoreleasepool {
        if(!sessionActive())return 0;
        NSString *path=[NSString stringWithUTF8String:raw];
        NSRunningApplication *app=nil;
        if(pid){
            app=[NSRunningApplication runningApplicationWithProcessIdentifier:pid];
            if(!app || app.terminated || ![app.bundleURL.path isEqual:path])return 0;
        }else{
            for(NSRunningApplication *candidate in NSWorkspace.sharedWorkspace.runningApplications){
                if([candidate.bundleURL.path isEqual:path] && !candidate.terminated){
                    app=candidate; break;
                }
            }
        }
        if(app){
            AXUIElementRef target=AXUIElementCreateApplication(app.processIdentifier);
            AXUIElementRef window=(AXUIElementRef)attr(target,kAXFocusedWindowAttribute);
            if(target)CFRelease(target);
            if(window){
                if(sessionActive() && sameAttribute(window,kAXMinimizedAttribute,kCFBooleanTrue))
                    AXUIElementSetAttributeValue(window,kAXMinimizedAttribute,kCFBooleanFalse);
                if(sessionActive())AXUIElementPerformAction(window,kAXRaiseAction);
                CFRelease(window);
                if(!sessionActive())return 0;
                if(!app.active)[app activateWithOptions:0];
                return 1;
            }
            if(pid)return 0;
            // First visit to a running app without windows. Request reopen.
        }
        if(!sessionActive())return 0;
        NSWorkspaceOpenConfiguration *cfg=[NSWorkspaceOpenConfiguration configuration];
        cfg.activates=YES;
        [NSWorkspace.sharedWorkspace openApplicationAtURL:[NSURL fileURLWithPath:path]
            configuration:cfg completionHandler:nil];
        return 1;
    }
}
