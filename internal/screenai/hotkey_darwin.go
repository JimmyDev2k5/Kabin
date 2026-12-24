package screenai

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework Carbon
#include <Carbon/Carbon.h>
#include <dispatch/dispatch.h>
extern void screenShortcutPressed(void);
static EventHotKeyRef activeKey;
static EventHandlerRef listener;
static int held;
static OSStatus receiveKey(EventHandlerCallRef next,EventRef event,void *data){
 EventHotKeyID id;
 if(GetEventParameter(event,kEventParamDirectObject,typeEventHotKeyID,NULL,sizeof(id),NULL,&id)!=noErr||id.signature!='KbnS')return eventNotHandledErr;
 if(GetEventKind(event)==kEventHotKeyReleased)held=0;
 else if(!held){held=1;screenShortcutPressed();}
 return noErr;
}
static int setShortcut(int key,int flags){
 __block OSStatus status=0;
 dispatch_sync(dispatch_get_main_queue(), ^{
  if(!listener){
   EventTypeSpec types[]={{kEventClassKeyboard,kEventHotKeyPressed},{kEventClassKeyboard,kEventHotKeyReleased}};
   status=InstallApplicationEventHandler(receiveKey,2,types,NULL,&listener);
   if(status)return;
  }
  static UInt32 counter=0;
  EventHotKeyRef replacement=NULL;
  EventHotKeyID id={'KbnS',++counter};
  UInt32 mods=((flags&1)?optionKey:0)|((flags&2)?shiftKey:0)|((flags&4)?controlKey:0)|((flags&8)?cmdKey:0);
  status=RegisterEventHotKey(key,mods,id,GetApplicationEventTarget(),0,&replacement);
  if(!status){if(activeKey)UnregisterEventHotKey(activeKey);activeKey=replacement;held=0;}
 });
 return status;
}
*/
import "C"
import "sync/atomic"

var handler atomic.Pointer[func()]

//export screenShortcutPressed
func screenShortcutPressed() {
	if f := handler.Load(); f != nil {
		go (*f)()
	}
}

func registerKey(letter byte, mods int, notify func()) bool {
	keys := [26]int{0, 11, 8, 2, 14, 3, 5, 4, 34, 38, 40, 37, 46, 45, 31, 35, 12, 15, 1, 17, 32, 9, 13, 7, 16, 6}
	if C.setShortcut(C.int(keys[letter-'A']), C.int(mods)) != 0 {
		return false
	}
	handler.Store(&notify)
	return true
}
