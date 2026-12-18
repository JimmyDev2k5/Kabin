package main

/*
#cgo CFLAGS: -x objective-c -mmacosx-version-min=13.0
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>
// Only this packaged helper may display the Accessibility prompt.
static int requestAccessibility(void) {
    if (![NSBundle.mainBundle.bundleIdentifier isEqualToString:@"com.kabin.computeruse"]) return 0;
    __block BOOL opened=NO;
    dispatch_sync(dispatch_get_main_queue(), ^{
        if(!AXIsProcessTrusted()){
            NSDictionary *options=@{(NSString *)kAXTrustedCheckOptionPrompt:@YES};
            AXIsProcessTrustedWithOptions((CFDictionaryRef)options);
        }
        opened=[NSWorkspace.sharedWorkspace openURL:[NSURL URLWithString:
            @"x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"]];
    });
    return opened;
}

static void serveUI(void){
 @autoreleasepool{
  [NSApplication sharedApplication];
  [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
  [NSApp run];
 }
}
*/
import "C"
import (
	"fmt"
	"kabin/internal/computeruse/helper"
	"os"
	"runtime"
)

func init() { runtime.LockOSThread() }
func main() {
	if len(os.Args) != 3 {
		return
	}
	if os.Args[1] == "--digest" && helper.HostDigest == "" {
		fmt.Println(helper.Digest(os.Args[2]))
		return
	}
	if os.Args[1] != "--session" {
		return
	}
	c, e := helper.ConnectHost(os.Args[2])
	if e != nil {
		os.Exit(1)
	}
	go func() { helper.Serve(c, func() bool { return C.requestAccessibility() != 0 }); os.Exit(0) }()
	C.serveUI()
}
