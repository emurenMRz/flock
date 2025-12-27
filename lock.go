package flock

import (
	"fmt"
	"os"
)

type FileLock struct {
	path string
	f    *os.File
}

func New(path string) *FileLock {
	return &FileLock{
		path: path,
	}
}

func (l *FileLock) Lock() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return err
	}
	l.f = f

	if err := l.lockFile(); err != nil {
		l.f.Close()
		l.f = nil
		return err
	}

	if err := l.checkFileIdentity(); err != nil {
		l.unlockFile()
		l.f.Close()
		l.f = nil
		return err
	}

	return nil
}

func (l *FileLock) Unlock() error {
	if l.f == nil {
		return nil
	}

	if err := l.unlockFile(); err != nil {
		return err
	}

	err := l.f.Close()
	l.f = nil
	return err
}

// TryLock attempts to acquire the lock without blocking.
// Returns (true, nil) if successful.
// Returns (false, nil) if another process holds the lock (no wait).
// Returns (false, error) on other errors (e.g., permissions).
func (l *FileLock) TryLock() (bool, error) {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return false, err
	}
	l.f = f

	locked, err := l.tryLockFile()
	if err != nil {
		l.f.Close()
		l.f = nil
		return false, err
	}

	if !locked {
		l.f.Close()
		l.f = nil
		return false, nil
	}

	if err := l.checkFileIdentity(); err != nil {
		l.unlockFile()
		l.f.Close()
		l.f = nil
		return false, err
	}

	return true, nil
}

// checkFileIdentity verifies that the opened file handle and the file
// currently at the path are the same (by inode/FileIndex).
func (l *FileLock) checkFileIdentity() error {
	fdStat, err := l.f.Stat()
	if err != nil {
		return err
	}

	pathStat, err := os.Stat(l.path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file was removed while locked")
		}
		return err
	}

	if !os.SameFile(fdStat, pathStat) {
		return fmt.Errorf("file was replaced while locked (inode mismatch)")
	}

	return nil
}
