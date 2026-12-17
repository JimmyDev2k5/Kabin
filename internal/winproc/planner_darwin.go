package winproc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// Parameters are data, never concatenated into Seatbelt source. Only the
// signed-in CLI can read its account. Kabin does not open or copy credentials.
// No fork, Apple Events, GUI services, shell, local listeners or general writes.
const plannerPolicy = `(version 1)
(deny default)
(allow process-exec (literal (param "EXE")))
(allow file-read-metadata sysctl-read)
(allow file-read* (subpath "/System") (subpath "/usr/lib") (subpath "/usr/share")
 (subpath "/Library/Managed Preferences") (subpath "/Library/Security") (subpath "/private/var/db/timezone") (literal "/Library/Preferences/com.apple.networkd.plist")
 (literal "/dev/null") (literal "/dev/urandom") (literal "/dev/random")
 (literal "/dev/autofs_nowait") (literal "/private/etc/hosts") (literal "/private/etc/resolv.conf")
 (literal "/private/var/run/resolv.conf") (literal (param "EXE"))
 (literal (param "HOME")) (literal "/")
 (literal (string-append (param "HOME") "/.CFUserTextEncoding"))
 (literal (string-append (param "HOME") "/Library/Preferences/com.openai.codex.plist"))
 (literal (string-append (param "HOME") "/.codex/installation_id"))
 (literal (string-append (param "HOME") "/.codex/models_cache.json"))
 (literal (string-append (param "HOME") "/.codex/config.toml"))
 (literal (string-append (param "HOME") "/.codex/auth.json")))
(allow file-read* file-write* (subpath (param "TEMP")) (literal "/dev/null"))
; Codex opens its existing installation ID read/write even in an ephemeral thread.
; No creation, deletion, rename or access to other user-writable paths.
(allow file-write-data (literal (string-append (param "HOME") "/.codex/installation_id")))
(allow user-preference-read)
(allow ipc-posix-shm-read-data (ipc-posix-name-regex #"^apple[.]cfprefs[.]"))
(allow mach-lookup (global-name "com.apple.cfprefsd.daemon") (global-name "com.apple.cfprefsd.agent")
 (global-name "com.apple.system.notification_center") (global-name "com.apple.system.opendirectoryd.libinfo")
 (global-name "com.apple.SecurityServer") (global-name "com.apple.trustd.agent") (global-name "com.apple.trustd")
 (global-name "com.apple.bsd.dirhelper") (global-name "com.apple.SystemConfiguration.configd"))
(allow network-outbound (remote tcp "*:443") (literal "/private/var/run/mDNSResponder"))
`

func SpawnPlanner(ctx context.Context, exe string, args []string, dir, home string, job *ProcessGroup) (*SpawnedProcess, error) {
	if job == nil || !filepath.IsAbs(dir) || !filepath.IsAbs(exe) || !filepath.IsAbs(home) {
		return nil, os.ErrInvalid
	}
	id := filepath.Join(home, ".codex", "installation_id")
	st, err := os.Lstat(id)
	if err != nil || !st.Mode().IsRegular() || st.Size() < 1 || st.Size() > 128 || st.Sys().(*syscall.Stat_t).Nlink != 1 {
		return nil, errors.New("missing private CLI installation ID")
	}
	for _, path := range []string{dir, exe, home, id} {
		canonical, e := filepath.EvalSymlinks(path)
		if e != nil || canonical != path {
			return nil, os.ErrInvalid
		}
	}
	argv := []string{"-D", "EXE=" + exe, "-D", "HOME=" + home, "-D", "TEMP=" + dir, "-p", plannerPolicy, exe}
	return spawnAttached(ctx, "/usr/bin/sandbox-exec", append(argv, args...), dir, map[string]string{
		"HOME": home, "TMPDIR": dir + "/", "PATH": "/usr/bin:/bin", "LANG": "en_US.UTF-8",
	}, job, false)
}
func NewPlannerGroup() (*ProcessGroup, error) { return NewProcessGroup() }
