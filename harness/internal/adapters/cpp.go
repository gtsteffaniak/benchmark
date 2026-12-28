package adapters

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

type CppAdapter struct {
	Driver string
	Clang  bool
}

func (a *CppAdapter) Probe(ctx context.Context, ver config.VersionEntry) error {
	return runProbe(ctx, ver.Probe)
}

func (a *CppAdapter) Build(ctx context.Context, req LaunchRequest) (string, error) {
	dir := programDir(req.RepoRoot, "cpp", req.ProgramID)
	bin := scratchBin(req.RepoRoot, "cpp", req.Version.ID, req.ProgramID)
	if a.Clang {
		return bin, fmt.Errorf("clang enabled but not configured for %s", req.Version.ID)
	}
	if _, err := os.Stat(filepath.Join(dir, "main.cpp")); err != nil {
		return "", fmt.Errorf("missing %s: %w", dir, err)
	}
	if req.ForceRebuild {
		if err := CleanBuildArtifacts(req.RepoRoot, "cpp", req.Version.ID, req.ProgramID); err != nil {
			return "", err
		}
	}
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	cxx := "g++"
	if err := localCppBuild(ctx, dir, bin, cxx); err != nil {
		return "", err
	}
	return bin, nil
}

func (a *CppAdapter) LaunchArgs(req LaunchRequest, built string) []string {
	return []string{built, "--mode=verify"}
}