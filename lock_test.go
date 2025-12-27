package flock

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestLockUnlockCycle(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "test.lock")

	l := New(p)

	if err := l.Lock(); err != nil {
		t.Fatalf("Lock() failed: %v", err)
	}

	if err := l.Unlock(); err != nil {
		t.Fatalf("Unlock() failed: %v", err)
	}

	// The lock file should still exist after unlocking (not removed)
	if _, err := os.Stat(p); os.IsNotExist(err) {
		t.Fatalf("lock file disappeared after unlock")
	}
}

func TestTryLockWhenFree(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "test2.lock")

	l := New(p)

	got, err := l.TryLock()
	if err != nil {
		t.Fatalf("TryLock() returned error: %v", err)
	}
	if !got {
		t.Fatalf("TryLock() expected true on free file, got false")
	}

	if err := l.Unlock(); err != nil {
		t.Fatalf("Unlock() failed: %v", err)
	}
}

func TestTryLockWhenLocked(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "test3.lock")

	l1 := New(p)
	l2 := New(p)

	if err := l1.Lock(); err != nil {
		t.Fatalf("l1.Lock() failed: %v", err)
	}
	defer l1.Unlock()

	got, err := l2.TryLock()
	if err != nil {
		t.Fatalf("l2.TryLock() returned error: %v", err)
	}
	if got {
		t.Fatalf("l2.TryLock() expected false when l1 holds lock, got true")
	}
}

func TestLockBlocksUntilUnlocked(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "test4.lock")

	l1 := New(p)
	l2 := New(p)

	if err := l1.Lock(); err != nil {
		t.Fatalf("l1.Lock() failed: %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	locked := false
	start := time.Now()

	go func() {
		defer wg.Done()
		if err := l2.Lock(); err != nil {
			t.Errorf("l2.Lock() failed: %v", err)
			return
		}
		locked = true
		l2.Unlock()
	}()

	time.Sleep(100 * time.Millisecond)
	if locked {
		t.Fatalf("l2.Lock() should be blocked, but it acquired the lock immediately")
	}

	l1.Unlock()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		elapsed := time.Since(start)
		if !locked {
			t.Fatalf("l2.Lock() should have acquired the lock after l1.Unlock()")
		}
		if elapsed < 100*time.Millisecond {
			t.Logf("warning: l2.Lock() acquired lock too quickly (%.0fms), may not have actually blocked", elapsed.Seconds()*1000)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("l2.Lock() timed out waiting for l1 to unlock")
	}
}
