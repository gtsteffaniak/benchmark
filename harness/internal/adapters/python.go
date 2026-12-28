package adapters

import (
	"context"
	"path/filepath"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

type PythonAdapter struct {
	Driver string
}

func (a *PythonAdapter) Probe(ctx context.Context, ver config.VersionEntry) error {
	return runProbe(ctx, ver.Probe)
}

func (a *PythonAdapter) Build(ctx context.Context, req LaunchRequest) (string, error) {
	script := filepath.Join(programDir(req.RepoRoot, "python", req.ProgramID), "main.py")
	return script, nil
}

func (a *PythonAdapter) LaunchArgs(req LaunchRequest, built string) []string {
	bin := req.Version.Binary
	if bin == "" {
		bin = "python3"
	}
	return []string{bin, built, "--mode=verify"}
}