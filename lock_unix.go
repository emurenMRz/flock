//go:build linux || darwin || freebsd

package flock

import (
	"errors"

	"golang.org/x/sys/unix"
)

func (l *FileLock) lockFile() error {
	return unix.Flock(int(l.f.Fd()), unix.LOCK_EX)
}

func (l *FileLock) unlockFile() error {
	return unix.Flock(int(l.f.Fd()), unix.LOCK_UN)
}

func (l *FileLock) tryLockFile() (bool, error) {
	err := unix.Flock(int(l.f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if err == nil {
		return true, nil
	}

	if errors.Is(err, unix.EWOULDBLOCK) {
		return false, nil
	}

	return false, err
}
