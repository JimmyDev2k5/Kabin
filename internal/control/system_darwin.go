package control

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <Security/Security.h>
#include <bsm/audit.h>
#include <unistd.h>
static unsigned int loginID(){auditinfo_addr_t a={0};return getaudit_addr(&a,sizeof(a))==0?a.ai_asid:0;}
static int readKey(unsigned char *dst,int create) {
 const void *keys[]={kSecClass,kSecAttrService,kSecAttrAccount,kSecAttrAccessible,kSecUseDataProtectionKeychain,kSecAttrSynchronizable,kSecReturnData};
 const void *vals[]={kSecClassGenericPassword,CFSTR("Kabin.control"),CFSTR("recovery.v2"),kSecAttrAccessibleWhenUnlockedThisDeviceOnly,kCFBooleanTrue,kCFBooleanFalse,kCFBooleanTrue};
 CFMutableDictionaryRef q=CFDictionaryCreateMutable(NULL,0,&kCFTypeDictionaryKeyCallBacks,&kCFTypeDictionaryValueCallBacks);
 for(int i=0;i<7;i++)CFDictionarySetValue(q,keys[i],vals[i]);
 CFTypeRef res=NULL;
 OSStatus s=SecItemCopyMatching(q,&res);
 if(s==errSecItemNotFound&&create){
 unsigned char buf[32];arc4random_buf(buf,32);
 CFDataRef data=CFDataCreate(NULL,buf,32);CFDictionaryRemoveValue(q,kSecReturnData);CFDictionarySetValue(q,kSecValueData,data);
 s=SecItemAdd(q,NULL);CFRelease(data);CFRelease(q);return s==0?readKey(dst,0):0;
 }
 CFRelease(q);if(s!=0||!res)return 0;
 int ok=CFDataGetLength(res)==32;if(ok)CFDataGetBytes(res,CFRangeMake(0,32),dst);
 CFRelease(res);return ok;
}
*/
import "C"
import (
	"crypto/sha256"
	"fmt"
	"golang.org/x/sys/unix"
	"os"
)

func lock(f *os.File) error { return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) }
func Login() uint32         { return uint32(C.loginID()) }
func boot() string {
	v, e := unix.Sysctl("kern.bootsessionuuid")
	if e != nil || v == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(v)))
}
func restarted(old string) bool { n := boot(); return n != "" && old != "" && old != n }
func secret(_ string, newKey bool) []byte {
	b := make([]byte, 32)
	var create C.int
	if newKey {
		create = 1
	}
	if C.readKey((*C.uchar)(&b[0]), create) != 1 {
		return nil
	}
	return b
}
