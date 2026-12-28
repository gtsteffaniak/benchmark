package adapters

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/docker"
)

type LaunchRequest struct {
	RepoRoot     string
	Lang         string
	Version      config.VersionEntry
	ProgramID    string
	WorkUnits    float64
	BinaryPath   string
	ForceRebuild bool
}

type Adapter interface {
	Probe(ctx context.Context, ver config.VersionEntry) error
	Build(ctx context.Context, req LaunchRequest) (string, time.Duration, error)
	LaunchArgs(req LaunchRequest, built string) []string
}

func ForLanguage(name string, tc *config.ToolchainsFile, dk *docker.Client) (Adapter, error) {
	lang, ok := tc.Languages[name]
	if !ok {
		return nil, fmt.Errorf("unknown language %q", name)
	}
	switch name {
	case "go":
		return &GoAdapter{Driver: lang.Driver}, nil
	case "rust":
		return &RustAdapter{Driver: lang.Driver, Docker: dk}, nil
	case "cpp":
		return &CppAdapter{Driver: lang.Driver, Clang: tc.Clang.Enabled}, nil
	case "java":
		return &JavaAdapter{Driver: lang.Driver}, nil
	case "python":
		return &PythonAdapter{Driver: lang.Driver}, nil
	default:
		return nil, fmt.Errorf("no adapter for %q", name)
	}
}

func runProbe(ctx context.Context, probe []string) error {
	if len(probe) == 0 {
		return nil
	}
	cmd := exec.CommandContext(ctx, probe[0], probe[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func programDir(repoRoot, lang, program string) string {
	return fmt.Sprintf("%s/programs/%s/%s", repoRoot, program, lang)
}

// ProgramDir is the launch working directory (language implementation dir).
func ProgramDir(repoRoot, lang, program string) string {
	return programDir(repoRoot, lang, program)
}
