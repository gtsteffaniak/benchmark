package adapters

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

type GoAdapter struct {
	Driver string
}

func (a *GoAdapter) Probe(ctx context.Context, ver config.VersionEntry) error {
	return runProbe(ctx, ver.Probe)
}

func (a *GoAdapter) Build(ctx context.Context, req LaunchRequest) (string, error) {
	dir := programDir(req.RepoRoot, "go", req.ProgramID)
	bin := filepath.Join(req.RepoRoot, ".scratch", "go", req.Version.ID, req.ProgramID, "bin", req.ProgramID)
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dir, "main.go")); err != nil {
		return "", fmt.Errorf("missing %s: %w", dir, err)
	}
	if req.ForceRebuild {
		if err := CleanBuildArtifacts(req.RepoRoot, "go", req.Version.ID, req.ProgramID); err != nil {
			return "", err
		}
	}
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	stage := filepath.Join(req.RepoRoot, ".scratch", "go", req.Version.ID, req.ProgramID, "build")
	if err := stageGoSource(dir, stage, req.ProgramID); err != nil {
		return "", err
	}
	if err := localGoBuild(ctx, stage, bin, req.ProgramID); err != nil {
		return "", err
	}
	return bin, nil
}

func stageGoSource(srcDir, stageDir, progID string) error {
	if err := os.MkdirAll(stageDir, 0o755); err != nil {
		return err
	}
	in, err := os.Open(filepath.Join(srcDir, "main.go"))
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(filepath.Join(stageDir, "main.go"))
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func (a *GoAdapter) LaunchArgs(req LaunchRequest, built string) []string {
	return []string{built, "--mode=verify"}
}