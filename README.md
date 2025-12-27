# flock

flock is a small Go package that provides a cross-platform file lock primitive.

## Features

- Simple API: `New`, `Lock`, `TryLock`, `Unlock`.
- Cross-platform: uses `flock` on Unix-like systems and `LockFileEx` on Windows.
- Robustness: verifies that the locked file was not removed or replaced while waiting.

## Installation

Install from the module path:

```sh
go install github.com/emurenMRz/flock@latest
```

## Quick example

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/emurenMRz/flock"
)

func main() {
    l := flock.New("test.lock")

    // Retry up to 5 times using TryLock (non-blocking)
    for i := 0; i < 5; i++ {
        locked, err := l.TryLock()
        if err != nil {
            log.Fatalf("system error: %v", err)
        }

        if locked {
            fmt.Println("lock acquired")
            // do work while holding the lock
            time.Sleep(2 * time.Second)
            l.Unlock()
            fmt.Println("lock released")
            return
        }

        fmt.Println("locked by another process... waiting 1s")
        time.Sleep(1 * time.Second)
    }

    fmt.Println("could not acquire lock")
}
```

## API reference

- `type FileLock` — represents a file-backed lock. It holds the path and an open `*os.File`.
- `func New(path string) *FileLock` — create a new `FileLock` for the given path.
- `func (l *FileLock) Lock() error` — acquire an exclusive lock, blocking until it is obtained. The implementation opens the file, performs an OS-specific lock, and then verifies the file identity to ensure it wasn't swapped while waiting.
- `func (l *FileLock) TryLock() (bool, error)` — attempt to acquire the lock without blocking. Returns `(true, nil)` on success, `(false, nil)` if another process holds the lock, or `(false, err)` for real errors (e.g., permission failures). On failure it closes the opened file handle.
- `func (l *FileLock) Unlock() error` — release the OS lock and close the file handle.

## Platform details

- Unix-like (Linux, macOS, FreeBSD): uses `golang.org/x/sys/unix`'s `flock` to acquire an exclusive lock. `TryLock` uses `LOCK_NB` to avoid blocking.
- Windows: uses `golang.org/x/sys/windows` `LockFileEx`/`UnlockFileEx` with `LOCKFILE_EXCLUSIVE_LOCK`. `TryLock` sets `LOCKFILE_FAIL_IMMEDIATELY` to fail immediately if the lock is held.

## Behavior notes and robustness

- The library opens (or creates) a lock file at the provided path and locks that file descriptor. After locking, it runs a file identity check (via `os.SameFile`) to ensure the file at the path is the same file referenced by the opened descriptor. This guards against scenarios where the file was removed and recreated or atomically replaced while a lock attempt was pending.
- `Lock()` blocks until the OS grants the exclusive lock. `TryLock()` never blocks; it either succeeds, reports the lock is held by someone else, or returns a real error.
- `Unlock()` releases the lock and closes the file. The lock file is not removed by the library; callers may remove it if they wish after unlocking.

## Error handling

- System-level errors (IO, permission errors) are returned as `error` from the API.
- Replacements or removals of the lock file while waiting are reported as errors from the identity check.
