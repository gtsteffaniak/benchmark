package adapters

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

type JavaAdapter struct {
	Driver string
}

func (a *JavaAdapter) Probe(ctx context.Context, ver config.VersionEntry) error {
	if ver.HomeEnv != "" {
		if os.Getenv(ver.HomeEnv) == "" {
			return fmt.Errorf("%s unset", ver.HomeEnv)
		}
	}
	return runProbe(ctx, ver.Probe)
}

func (a *JavaAdapter) Build(ctx context.Context, req LaunchRequest) (string, time.Duration, error) {
	dir := programDir(req.RepoRoot, "java", req.ProgramID)
	classDir := filepath.Join(req.RepoRoot, ".scratch", "java", req.Version.ID, req.ProgramID, "classes")
	if _, err := os.Stat(filepath.Join(dir, "Main.java")); err != nil {
		return "", 0, fmt.Errorf("missing %s: %w", dir, err)
	}
	if req.ForceRebuild {
		if err := CleanBuildArtifacts(req.RepoRoot, "java", req.Version.ID, req.ProgramID); err != nil {
			return "", 0, err
		}
	}
	duration, err := localJavaBuild(ctx, req.RepoRoot, dir, classDir)
	return classDir, duration, err
}

func (a *JavaAdapter) LaunchArgs(req LaunchRequest, built string) []string {
	return []string{"-cp", built, "Main", "--mode=verify"}
}
