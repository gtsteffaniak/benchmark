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
	hasMain := false
	if _, err := os.Stat(filepath.Join(dir, "main.go")); err == nil {
		hasMain = true
	}
	if _, err := os.Stat(filepath.Join(dir, "cmd")); err == nil {
		hasMain = true
	}
	if !hasMain {
		return "", 0, fmt.Errorf("missing main.go or cmd/ in %s", dir)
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
	if goMultiPackage(dir) {
		if err := os.RemoveAll(stage); err != nil {
			return "", 0, err
		}
		if err := copyTree(dir, stage); err != nil {
			return "", 0, err
		}
	} else if err := stageGoSource(dir, stage, req.ProgramID); err != nil {
		return "", 0, err
	}
	duration, err := localGoBuildPackage(ctx, stage, bin, req.ProgramID)
	return bin, duration, err
}

func localGoBuildPackage(ctx context.Context, dir, bin, progID string) (time.Duration, error) {
	if err := ensureDir(bin); err != nil {
		return 0, err
	}
	if err := ensureGoMod(dir, progID); err != nil {
		return 0, err
	}
	pkg := "."
	if st, err := os.Stat(filepath.Join(dir, "cmd")); err == nil && st.IsDir() {
		entries, _ := os.ReadDir(filepath.Join(dir, "cmd"))
		if len(entries) == 1 && entries[0].IsDir() {
			pkg = "./cmd/" + entries[0].Name()
		} else {
			pkg = "./cmd/finale"
		}
	}
	return runCmd(ctx, dir, []string{"GOPROXY=off"}, "go", "build", "-o", bin, pkg)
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
	dir := programDir(root, "go", program)
	if goMultiPackage(dir) {
		stage := filepath.Join(root, ".scratch", "go", "_prime", program, "build")
		_ = os.RemoveAll(stage)
		if err := copyTree(dir, stage); err != nil {
			return 0, err
		}
		return localGoBuildPackage(ctx, stage, filepath.Join(stage, "_prime_bin"), program)
	}
	src := filepath.Join(dir, "main.go")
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
