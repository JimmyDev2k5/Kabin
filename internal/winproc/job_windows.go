//go:build windows

package winproc

import (
	"fmt"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ProcessGroup wraps a Windows Job Object configured with
// JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE so all assigned processes and their
// descendants terminate when the group is closed.
type ProcessGroup struct {
	mu     sync.Mutex
	handle windows.Handle
	closed bool
}

// NewProcessGroup creates a new Windows Job Object that kills all attached
// processes when closed.
func NewProcessGroup() (*ProcessGroup, error) {
	handle, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("create job object: %w", err)
	}

	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE

	_, err = windows.SetInformationJobObject(
		handle,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		_ = windows.CloseHandle(handle)
		return nil, fmt.Errorf("configure job object: %w", err)
	}

	return &ProcessGroup{handle: handle}, nil
}

// Assign attaches an open Windows process handle to this Job Object.
func (pg *ProcessGroup) Assign(processHandle windows.Handle) error {
	pg.mu.Lock()
	defer pg.mu.Unlock()

	if pg.closed || pg.handle == 0 {
		return fmt.Errorf("process group is closed")
	}
	if err := windows.AssignProcessToJobObject(pg.handle, processHandle); err != nil {
		return fmt.Errorf("assign process to job object: %w", err)
	}
	return nil
}

// Close closes the Job Object handle, terminating every process assigned to it.
func (pg *ProcessGroup) Close() error {
	pg.mu.Lock()
	defer pg.mu.Unlock()

	if pg.closed || pg.handle == 0 {
		return nil
	}
	pg.closed = true
	err := windows.CloseHandle(pg.handle)
	pg.handle = 0
	return err
}
