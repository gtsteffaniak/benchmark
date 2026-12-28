package admission_test

import (
	"testing"

	"github.com/gtsteffaniak/benchmark/harness/internal/admission"
)

func TestAcquireRelease(t *testing.T) {
	dir := t.TempDir()
	lock := admission.TestHookLockPath(dir)
	a := admission.New(lock)
	if err := a.Acquire("m1"); err != nil {
		t.Fatal(err)
	}
	b := admission.New(lock)
	if err := b.Acquire("m2"); err == nil {
		t.Fatal("expected deferred_busy")
	}
	if err := a.Release(); err != nil {
		t.Fatal(err)
	}
	if err := b.Acquire("m2"); err != nil {
		t.Fatal(err)
	}
	j := b.Journal()
	if len(j) < 1 {
		t.Fatal("expected journal entries")
	}
}