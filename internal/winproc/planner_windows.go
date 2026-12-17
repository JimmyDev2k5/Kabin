package winproc

import (
	"context"
	"crypto/rand"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"
)

func NewPlannerGroup() (*ProcessGroup, error) {
	pg, e := NewProcessGroup()
	if e != nil {
		return nil, e
	}
	var limit windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limit.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_ACTIVE_PROCESS
	limit.BasicLimitInformation.ActiveProcessLimit = 1
	_, e = windows.SetInformationJobObject(pg.handle, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limit)), uint32(unsafe.Sizeof(limit)))
	if e == nil {
		ui := uint32(0xff)
		_, e = windows.SetInformationJobObject(pg.handle, windows.JobObjectBasicUIRestrictions, uintptr(unsafe.Pointer(&ui)), 4)
	}
	if e != nil {
		pg.Close()
		return nil, e
	}
	return pg, nil
}

func SpawnPlanner(ctx context.Context, exe string, args []string, dir, home string, job *ProcessGroup) (*SpawnedProcess, error) {
	if job == nil || !filepath.IsAbs(dir) || !filepath.IsAbs(exe) || !strings.EqualFold(filepath.Ext(exe), ".exe") {
		return nil, os.ErrInvalid
	}
	// No access grant to the user's CLI profile. A missing in-container
	// sign-in must fail, including on systems without AppContainer support.
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	// The caller cancels the job as a unit, including before Wait releases
	// the process handle. Do not install an additional per-handle killer.
	return spawnWindows(nil, exe, args, dir, map[string]string{
		"SystemRoot": windowsSystemRoot(), "TEMP": dir, "TMP": dir, "USERPROFILE": dir, "CODEX_HOME": dir,
	}, job, true)
}

type securityCapabilities struct {
	SID             *windows.SID
	Capabilities    *windows.SIDAndAttributes
	Count, Reserved uint32
}

// No persistent profile. Give a per-run AppContainer write access only to
// the scratch directory and inherit only the three stdio handles.
func startRestricted(line, env, wd *uint16, dir string, si windows.StartupInfo, pi *windows.ProcessInformation) error {
	name, e := windows.UTF16PtrFromString("Kabin.Planner." + rand.Text())
	if e != nil {
		return e
	}
	derive := windows.NewLazySystemDLL("userenv.dll").NewProc("DeriveAppContainerSidFromAppContainerName")
	if e = derive.Find(); e != nil {
		return e
	}
	var sid *windows.SID
	r, _, _ := derive.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&sid)))
	if r != 0 || sid == nil {
		return os.ErrPermission
	}
	defer windows.FreeSid(sid)
	token, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil {
		return e
	}
	sd, e := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + token.User.Sid.String() + ")(A;OICI;FA;;;" + sid.String() + ")")
	if e != nil {
		return e
	}
	acl, _, e := sd.DACL()
	if e != nil {
		return e
	}
	if e = windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); e != nil {
		return e
	}
	internet, e := windows.StringToSid("S-1-15-3-1")
	if e != nil {
		return e
	}
	cap := windows.SIDAndAttributes{Sid: internet, Attributes: windows.SE_GROUP_ENABLED}
	caps := securityCapabilities{SID: sid, Capabilities: &cap, Count: 1}
	list, e := windows.NewProcThreadAttributeList(2)
	if e != nil {
		return e
	}
	defer list.Delete()
	const securityCapabilitiesAttribute = 0x20009
	if e = list.Update(securityCapabilitiesAttribute, unsafe.Pointer(&caps), unsafe.Sizeof(caps)); e != nil {
		return e
	}
	handles := [3]windows.Handle{si.StdInput, si.StdOutput, si.StdErr}
	if e = list.Update(windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST, unsafe.Pointer(&handles[0]), unsafe.Sizeof(handles)); e != nil {
		return e
	}
	var startup windows.StartupInfoEx
	startup.StartupInfo = si
	startup.Cb = uint32(unsafe.Sizeof(startup))
	startup.ProcThreadAttributeList = list.List()
	e = windows.CreateProcess(nil, line, nil, nil, true, creationFlagsHiddenSuspended|windows.EXTENDED_STARTUPINFO_PRESENT, env, wd, &startup.StartupInfo, pi)
	runtime.KeepAlive(caps)
	runtime.KeepAlive(handles)
	return e
}
