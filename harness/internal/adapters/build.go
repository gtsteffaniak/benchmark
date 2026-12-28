package adapters

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func scratchBin(repoRoot, lang, verID, progID string) string {
	return filepath.Join(repoRoot, ".scratch", lang, verID, progID, progID)
}

func ensureDir(path string) error {
	return os.MkdirAll(filepath.Dir(path), 0o755)
}

func runCmd(ctx context.Context, dir string, env []string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func localGoBuild(ctx context.Context, dir, bin, progID string) error {
	if err := ensureDir(bin); err != nil {
		return err
	}
	if err := ensureGoMod(dir, progID); err != nil {
		return err
	}
	return runCmd(ctx, dir, nil, "go", "build", "-o", bin, ".")
}

func ensureGoMod(dir, progID string) error {
	modPath := filepath.Join(dir, "go.mod")
	if _, err := os.Stat(modPath); err == nil {
		return nil
	}
	mod := fmt.Sprintf("module github.com/gtsteffaniak/benchmark/programs/%s\n\ngo 1.21\n", progID)
	return os.WriteFile(modPath, []byte(mod), 0o644)
}

func localRustBuild(ctx context.Context, dir, bin string) error {
	if err := ensureDir(bin); err != nil {
		return err
	}
	src := filepath.Join(dir, "main.rs")
	if _, err := os.Stat(filepath.Join(dir, "Cargo.toml")); os.IsNotExist(err) {
		return runCmd(ctx, dir, nil, "rustc", "-O", "-o", bin, src)
	}
	targetDir := filepath.Dir(filepath.Dir(bin))
	return runCmd(ctx, dir, []string{"CARGO_TARGET_DIR=" + targetDir}, "cargo", "build", "--release", "--quiet")
}

func localCppBuild(ctx context.Context, dir, bin, cxx string) error {
	if cxx == "" {
		cxx = "g++"
	}
	if err := ensureDir(bin); err != nil {
		return err
	}
	src := filepath.Join(dir, "main.cpp")
	return runCmd(ctx, dir, nil, cxx, "-std=c++20", "-O0", "-pthread", "-o", bin, src)
}

func localJavaBuild(ctx context.Context, repoRoot, dir, classDir string) error {
	if err := os.MkdirAll(classDir, 0o755); err != nil {
		return err
	}
	src := filepath.Join(dir, "Main.java")
	harness := filepath.Join(repoRoot, "harness", "support", "java", "BenchHarness.java")
	if _, err := os.Stat(harness); err == nil {
		return runCmd(ctx, dir, nil, "javac", "-d", classDir, harness, src)
	}
	return runCmd(ctx, dir, nil, "javac", "-d", classDir, src)
}