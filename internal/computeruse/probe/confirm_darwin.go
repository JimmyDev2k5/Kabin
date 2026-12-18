package probe

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
// Let the user release the confirmation button and put the mouse down
// before the helper arms takeover. No app is opened during the countdown.
static BOOL prepareProbe(void){
 NSAlert *alert=[[[NSAlert alloc]init] autorelease];
 alert.messageText=@"Kabin Computer Use";
 alert.informativeText=@"Bắt đầu sau 3 giây. Để yên chuột và bàn phím cho đến khi có kết quả.";
 [alert addButtonWithTitle:@"Hủy"];
 __block int seconds=3;
 NSTimer *timer=[NSTimer timerWithTimeInterval:1 repeats:YES block:^(NSTimer *t){
  if(--seconds==0){
   [NSApp stopModalWithCode:NSAlertSecondButtonReturn];
  }else{
   alert.messageText=[NSString stringWithFormat:@"Kabin Computer Use · %d",seconds];
  }
 }];
 [NSRunLoop.mainRunLoop addTimer:timer forMode:NSModalPanelRunLoopMode];
 NSModalResponse result=[alert runModal];
 [timer invalidate];
 [alert.window orderOut:nil];
 return result==NSAlertSecondButtonReturn;
}
static int confirmProbe(const char *text,int ask){
 @autoreleasepool{
  [NSApplication sharedApplication];
  [NSRunningApplication.currentApplication activateWithOptions:0];
  NSAlert *alert=[[[NSAlert alloc]init] autorelease];
  alert.messageText=@"Kabin Computer Use";
  alert.informativeText=[NSString stringWithUTF8String:text];
  [alert addButtonWithTitle:ask?@"Hủy":@"OK"];
  if(ask)[alert addButtonWithTitle:@"Chạy thử"];
  if([alert runModal]!=NSAlertSecondButtonReturn || !ask)return 0;
  return prepareProbe();
 }
}
*/
import "C"
import (
	"runtime"
	"unsafe"
)

func init() { runtime.LockOSThread() }
func probeDialog(text string, ask C.int) bool {
	t := C.CString(text)
	defer C.free(unsafe.Pointer(t))
	return C.confirmProbe(t, ask) != 0
}
func confirmTest(goal string) bool {
	return probeDialog(goal+"\n\nChỉ thử với tài liệu trống. Codex hoặc Ollama nhận yêu cầu, nhãn và trạng thái giao diện. Di chuột hoặc nhấn phím để dừng.", 1)
}
func testResult(text string) { probeDialog(text, 0) }
