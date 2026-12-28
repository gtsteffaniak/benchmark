package adapters

import (
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

type GoAdapter struct {
	Driver string
}

func (a *GoAdapter) Probe(ctx context.Context, ver config.VersionEntry) error {
	return runProbe(ctx, ver.Probe)
}

func (a *GoAdapter) Build(ctx context.Context, req LaunchRequest) (string, time.Duration, error) {
	dir := programDir(req.RepoRoot, "go", req.ProgramID)
	bin := filepath.Join(req.RepoRoot, ".scratch", "go", req.Version.ID, req.ProgramID, "bin", req.ProgramID)
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		return "", 0, err
	}
	if _, err := os.Stat(filepath.Join(dir, "main.go")); err != nil {
		return "", 0, fmt.Errorf("missing %s: %w", dir, err)
	}
	if req.ForceRebuild {
		if err := CleanBuildArtifacts(req.RepoRoot, "go", req.Version.ID, req.ProgramID); err != nil {
			return "", 0, err
		}
	}
	if _, err := os.Stat(bin); err == nil {
		return bin, 0, nil
	}
	stage := filepath.Join(req.RepoRoot, ".scratch", "go", req.Version.ID, req.ProgramID, "build")
	if err := stageGoSource(dir, stage, req.ProgramID); err != nil {
		return "", 0, err
	}
	duration, err := localGoBuild(ctx, stage, bin, req.ProgramID)
	return bin, duration, err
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

// PrimeGoImports compiles only the workload's dependencies. A new toolchain
// container has an empty Go build cache, even for the standard library.
func PrimeGoImports(ctx context.Context, root, program string) (time.Duration, error) {
	src := filepath.Join(programDir(root, "go", program), "main.go")
	file, err := parser.ParseFile(token.NewFileSet(), src, nil, parser.ImportsOnly)
	if err != nil {
		return 0, err
	}
	args := []string{"build"}
	for _, imp := range file.Imports {
		pkg, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return 0, err
		}
		args = append(args, pkg)
	}
	if len(args) == 1 {
		return 0, nil
	}
	return runCmd(ctx, root, []string{"GOPROXY=off"}, "go", args...)
}
