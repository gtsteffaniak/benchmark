package adapters

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

type PythonAdapter struct {
	Driver string
}

func (a *PythonAdapter) Probe(ctx context.Context, ver config.VersionEntry) error {
	return runProbe(ctx, ver.Probe)
}

func (a *PythonAdapter) Build(ctx context.Context, req LaunchRequest) (string, time.Duration, error) {
	dir := programDir(req.RepoRoot, "python", req.ProgramID)
	script := filepath.Join(dir, "main.py")
	if _, err := os.Stat(script); err != nil {
		return "", 0, err
	}
	return dir, 0, nil
}

func (a *PythonAdapter) LaunchArgs(req LaunchRequest, built string) []string {
	bin := req.Version.Binary
	if bin == "" {
		bin = "python3"
	}
	entry := filepath.Join(built, "main.py")
	return []string{bin, entry, "--mode=verify"}
}
