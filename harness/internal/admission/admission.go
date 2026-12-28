package admission

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const DefaultLockPath = "/run/lock/benchmarks/host.lock"

// Controller serializes benchmark host access.
type Controller struct {
	LockPath string
	mu       sync.Mutex
	held     bool
	file     *os.File
	journal  []JournalEntry
}

type JournalEntry struct {
	At      time.Time `json:"at"`
	Event   string    `json:"event"`
	Detail  string    `json:"detail,omitempty"`
	Deferred bool     `json:"deferred_busy,omitempty"`
}

func New(lockPath string) *Controller {
	if lockPath == "" {
		lockPath = DefaultLockPath
	}
	return &Controller{LockPath: lockPath}
}

// Acquire attempts a non-blocking flock; returns deferred_busy when lock is held.
func (c *Controller) Acquire(manifestID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.held {
		return fmt.Errorf("admission: already held locally")
	}
	if err := os.MkdirAll(filepath.Dir(c.LockPath), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(c.LockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if err := flockTryLock(f); err != nil {
		_ = f.Close()
		c.appendJournal("busy", manifestID, true)
		return fmt.Errorf("deferred_busy: %w", err)
	}
	c.file = f
	c.held = true
	c.appendJournal("acquired", manifestID, false)
	return nil
}

func (c *Controller) Release() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.held {
		return nil
	}
	err := flockUnlock(c.file)
	closeErr := c.file.Close()
	c.file = nil
	c.held = false
	c.appendJournal("released", "", false)
	if err != nil {
		return err
	}
	return closeErr
}

func (c *Controller) Journal() []JournalEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]JournalEntry, len(c.journal))
	copy(out, c.journal)
	return out
}

func (c *Controller) appendJournal(event, detail string, deferred bool) {
	c.journal = append(c.journal, JournalEntry{
		At:       time.Now().UTC(),
		Event:    event,
		Detail:   detail,
		Deferred: deferred,
	})
}

// TestHookLockPath returns a temp lock path for unit tests.
func TestHookLockPath(dir string) string {
	return filepath.Join(dir, "host.lock")
}

// ProbeResult reports a non-blocking lock probe.
type ProbeResult struct {
	Acquired bool
	release  func() error
}

func (p ProbeResult) Release() error {
	if p.release == nil {
		return nil
	}
	return p.release()
}

// TryAcquireProbe opens the lock file and attempts LOCK_NB; caller must Release when Acquired.
func TryAcquireProbe(c *Controller) ProbeResult {
	if err := os.MkdirAll(filepath.Dir(c.LockPath), 0o755); err != nil {
		return ProbeResult{}
	}
	f, err := os.OpenFile(c.LockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return ProbeResult{}
	}
	if err := flockTryLock(f); err != nil {
		_ = f.Close()
		return ProbeResult{Acquired: false}
	}
	return ProbeResult{
		Acquired: true,
		release: func() error {
			err := flockUnlock(f)
			_ = f.Close()
			return err
		},
	}
}