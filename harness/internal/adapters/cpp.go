package adapters

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

type CppAdapter struct {
	Driver string
	Clang  bool
}

func (a *CppAdapter) Probe(ctx context.Context, ver config.VersionEntry) error {
	return runProbe(ctx, ver.Probe)
}

func (a *CppAdapter) Build(ctx context.Context, req LaunchRequest) (string, time.Duration, error) {
	dir := programDir(req.RepoRoot, "cpp", req.ProgramID)
	bin := scratchBin(req.RepoRoot, "cpp", req.Version.ID, req.ProgramID)
	if a.Clang {
		return bin, 0, fmt.Errorf("clang enabled but not configured for %s", req.Version.ID)
	}
	if _, err := listCppSources(dir); err != nil {
		return "", 0, fmt.Errorf("missing C++ sources in %s: %w", dir, err)
	}
	if req.ForceRebuild {
		if err := CleanBuildArtifacts(req.RepoRoot, "cpp", req.Version.ID, req.ProgramID); err != nil {
			return "", 0, err
		}
	}
	if _, err := os.Stat(bin); err == nil {
		return bin, 0, nil
	}
	cxx := "g++"
	opt := "-O0"
	if strings.Contains(req.ProgramID, "full-finale") {
		opt = "-O3"
	}
	duration, err := localCppBuild(ctx, dir, bin, cxx, opt)
	return bin, duration, err
}

func (a *CppAdapter) LaunchArgs(req LaunchRequest, built string) []string {
	return []string{built, "--mode=verify"}
}
