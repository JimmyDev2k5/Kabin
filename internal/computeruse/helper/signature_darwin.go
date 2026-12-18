package helper

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <Security/Security.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <bsm/audit.h>

// Bind verification to the live peer, not a PID that could be recycled.
// SecCodeCheckValidity checks the dynamic code against its static code.
static int validPeer(int fd, const char *identifier) {
 audit_token_t token;
 socklen_t len = sizeof(token);
 if (getsockopt(fd,SOL_LOCAL,LOCAL_PEERTOKEN,&token,&len) || len!=sizeof(token)) return 0;
 CFDataRef data=CFDataCreate(NULL,(const UInt8*)&token,sizeof(token));
 const void *keys[]={kSecGuestAttributeAudit};
 const void *values[]={data};
 CFDictionaryRef attrs=CFDictionaryCreate(NULL,keys,values,1,&kCFTypeDictionaryKeyCallBacks,&kCFTypeDictionaryValueCallBacks);
 SecCodeRef peer=NULL;
 SecRequirementRef req=NULL;
 CFStringRef text=CFStringCreateWithCString(NULL,identifier,kCFStringEncodingUTF8);
 int ok=SecCodeCopyGuestWithAttributes(NULL,attrs,kSecCSDefaultFlags,&peer)==errSecSuccess &&
   SecRequirementCreateWithString(text,kSecCSDefaultFlags,&req)==errSecSuccess &&
   SecCodeCheckValidity(peer,kSecCSDefaultFlags,req)==errSecSuccess;
 if(req)CFRelease(req);
 if(peer)CFRelease(peer);
 CFRelease(text);
 CFRelease(attrs);
 CFRelease(data);
 return ok;
}
#include <stdlib.h>
*/
import "C"

import (
	"net"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/unix"
)

const agentBinary = "Contents/MacOS/" + Name

func installPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Applications", Name+".app"), nil
}

func publishInstall(dir, dest string) error { return unix.RenamexNp(dir, dest, unix.RENAME_EXCL) }

func validPeer(c *net.UnixConn, requirement string) bool {
	raw, err := c.SyscallConn()
	if err != nil {
		return false
	}
	text := C.CString(requirement)
	defer C.free(unsafe.Pointer(text))
	var ok bool
	err = raw.Control(func(fd uintptr) { ok = C.validPeer(C.int(fd), text) != 0 })
	return err == nil && ok
}
