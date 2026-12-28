package hostwatchdog

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/admission"
)

// Options configure the independent host lock watchdog.
type Options struct {
	LockPath string
	StaleSec int
	Log      func(string)
}

// Result describes lock inspection outcome.
type Result struct {
	Status  string
	Message string
	LockAge time.Duration
}

// Inspect checks the benchmark host lock without breaking it.
// Exit semantics match the legacy shell watchdog: 0 ok, 2 stale held lock.
func Inspect(opts Options) (Result, int) {
	if opts.LockPath == "" {
		opts.LockPath = admission.DefaultLockPath
	}
	if opts.StaleSec <= 0 {
		opts.StaleSec = 7200
	}
	logf := opts.Log
	if logf == nil {
		logf = func(string) {}
	}

	if _, err := os.Stat(opts.LockPath); os.IsNotExist(err) {
		msg := fmt.Sprintf("ok: lock file absent (%s)", opts.LockPath)
		logf(msg)
		return Result{Status: "absent", Message: msg}, 0
	}

	// Non-blocking acquire probe.
	ctrl := admission.New(opts.LockPath)
	try := admission.TryAcquireProbe(ctrl)
	if try.Acquired {
		_ = try.Release()
		msg := fmt.Sprintf("ok: lock file present but not held")
		logf(msg)
		return Result{Status: "idle", Message: msg}, 0
	}

	info, err := os.Stat(opts.LockPath)
	if err != nil {
		msg := fmt.Sprintf("warn: stat lock: %v", err)
		logf(msg)
		return Result{Status: "error", Message: msg}, 2
	}
	age := time.Since(info.ModTime())
	if age > time.Duration(opts.StaleSec)*time.Second {
		msg := fmt.Sprintf("warn: lock held >%ds (age=%s); inspect holder", opts.StaleSec, age.Round(time.Second))
		logf(msg)
		return Result{Status: "stale", Message: msg, LockAge: age}, 2
	}
	msg := fmt.Sprintf("ok: lock active (age=%s)", age.Round(time.Second))
	logf(msg)
	return Result{Status: "active", Message: msg, LockAge: age}, 0
}

// EnsureLockDir creates the parent directory for the host lock with safe permissions.
func EnsureLockDir(lockPath string) error {
	return os.MkdirAll(filepath.Dir(lockPath), 0o755)
}