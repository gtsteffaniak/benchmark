package hostwatchdog_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/admission"
	"github.com/gtsteffaniak/benchmark/harness/internal/hostwatchdog"
)

func TestInspectAbsent(t *testing.T) {
	dir := t.TempDir()
	lock := filepath.Join(dir, "host.lock")
	res, code := hostwatchdog.Inspect(hostwatchdog.Options{LockPath: lock})
	if code != 0 || res.Status != "absent" {
		t.Fatalf("got %+v code=%d", res, code)
	}
}

func TestInspectHeldFresh(t *testing.T) {
	dir := t.TempDir()
	lock := admission.TestHookLockPath(dir)
	ctrl := admission.New(lock)
	if err := ctrl.Acquire("test"); err != nil {
		t.Fatal(err)
	}
	defer ctrl.Release()

	res, code := hostwatchdog.Inspect(hostwatchdog.Options{LockPath: lock, StaleSec: 3600})
	if code != 0 || res.Status != "active" {
		t.Fatalf("got %+v code=%d", res, code)
	}
}

func TestInspectStale(t *testing.T) {
	dir := t.TempDir()
	lock := admission.TestHookLockPath(dir)
	if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(lock, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	old := time.Now().Add(-3 * time.Hour)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	// Lock not held but mtime is old — treat as held path: probe acquires, so status idle.
	// Simulate held: acquire in goroutine... skip; instead test stale on active hold with backdated file after acquire is complex.
	// Backdate while another process holds — use ctrl hold and backdate (doesn't change flock semantics).
	ctrl := admission.New(lock)
	if err := ctrl.Acquire("x"); err != nil {
		t.Fatal(err)
	}
	defer ctrl.Release()
	_ = os.Chtimes(lock, old, old)

	res, code := hostwatchdog.Inspect(hostwatchdog.Options{LockPath: lock, StaleSec: 60})
	if code != 2 || res.Status != "stale" {
		t.Fatalf("got %+v code=%d", res, code)
	}
}