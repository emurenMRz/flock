//go:build windows

package flock

import (
	"syscall"

	"golang.org/x/sys/windows"
)

func (l *FileLock) lockFile() error {
	var flags uint32 = windows.LOCKFILE_EXCLUSIVE_LOCK
	var overlapped windows.Overlapped
	return windows.LockFileEx(windows.Handle(l.f.Fd()), flags, 0, 0xFFFFFFFF, 0xFFFFFFFF, &overlapped)
}

func (l *FileLock) unlockFile() error {
	var overlapped windows.Overlapped
	return windows.UnlockFileEx(windows.Handle(l.f.Fd()), 0, 0xFFFFFFFF, 0xFFFFFFFF, &overlapped)
}

func (l *FileLock) tryLockFile() (bool, error) {
	var flags uint32 = windows.LOCKFILE_EXCLUSIVE_LOCK | windows.LOCKFILE_FAIL_IMMEDIATELY
	var overlapped windows.Overlapped
	err := windows.LockFileEx(windows.Handle(l.f.Fd()), flags, 0, 0xFFFFFFFF, 0xFFFFFFFF, &overlapped)
	if err == nil {
		return true, nil
	}

	if errno, ok := err.(syscall.Errno); ok && errno == windows.ERROR_LOCK_VIOLATION {
		return false, nil
	}

	return false, err
}
