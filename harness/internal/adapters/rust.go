package adapters

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/docker"
)

type RustAdapter struct {
	Driver string
	Docker *docker.Client
}

func (a *RustAdapter) Probe(ctx context.Context, ver config.VersionEntry) error {
	if ver.Derived && a.Docker != nil && a.Docker.Available() {
		return nil
	}
	return runProbe(ctx, []string{"rustc", "--version"})
}

func (a *RustAdapter) Build(ctx context.Context, req LaunchRequest) (string, time.Duration, error) {
	dir := programDir(req.RepoRoot, "rust", req.ProgramID)
	bin := scratchBin(req.RepoRoot, "rust", req.Version.ID, req.ProgramID)
	if _, err := os.Stat(filepath.Join(dir, "main.rs")); err != nil {
		return "", 0, fmt.Errorf("missing %s: %w", dir, err)
	}
	if req.ForceRebuild {
		if err := CleanBuildArtifacts(req.RepoRoot, "rust", req.Version.ID, req.ProgramID); err != nil {
			return "", 0, err
		}
	}
	if _, err := os.Stat(bin); err == nil {
		return bin, 0, nil
	}
	duration, err := localRustBuild(ctx, dir, bin)
	return bin, duration, err
}

func (a *RustAdapter) LaunchArgs(req LaunchRequest, built string) []string {
	return []string{built, "--mode=verify"}
}

func (a *RustAdapter) DockerImage(ver config.VersionEntry) string {
	if ver.Image != "" {
		return ver.Image
	}
	return "rust:" + ver.ID
}
