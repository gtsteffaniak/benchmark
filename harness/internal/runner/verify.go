package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/adapters"
	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/docker"
	"github.com/gtsteffaniak/benchmark/harness/internal/model"
	"github.com/gtsteffaniak/benchmark/harness/internal/verify"
)

type VerifyOptions struct {
	RepoRoot string
	Cell     model.MatrixCell
	Prog     config.Program
	Ver      config.VersionEntry
	Timeout  time.Duration
}

func VerifyCell(ctx context.Context, opts VerifyOptions) (model.Trial, error) {
	trial := model.Trial{
		Schema:  model.SchemaTrial,
		Lang:    opts.Cell.Lang,
		Version: opts.Cell.Version,
		Program: opts.Cell.Program,
		Profile: "verify",
		Status:  "failed",
	}

	tc, err := config.LoadToolchains(opts.RepoRoot)
	if err != nil {
		return trial, err
	}
	ad, err := adapters.ForLanguage(opts.Cell.Lang, tc, docker.New())
	if err != nil {
		return trial, err
	}
	req := adapters.LaunchRequest{
		RepoRoot:  opts.RepoRoot,
		Lang:      opts.Cell.Lang,
		Version:   opts.Ver,
		ProgramID: opts.Cell.Program,
		WorkUnits: opts.Prog.WorkUnits,
	}
	built, err := ad.Build(ctx, req)
	if err != nil {
		trial.Error = err.Error()
		return trial, nil
	}
	args := ad.LaunchArgs(req, built)
	progDir := adapters.ProgramDir(opts.RepoRoot, opts.Cell.Lang, opts.Cell.Program)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = progDir
	cmd.Env = append(os.Environ(), "BENCH_WORKLOAD=", "PYTHONDONTWRITEBYTECODE=1")
	if opts.Cell.Lang == "java" {
		cmd = exec.CommandContext(ctx, "java", args...)
		cmd.Dir = progDir
	}
	start := time.Now()
	out, runErr := cmd.CombinedOutput()
	trial.Timing.WallNS = []int64{time.Since(start).Nanoseconds()}
	trial.RecordedAt = time.Now().UTC()
	if runErr != nil {
		trial.Error = fmt.Sprintf("%v: %s", runErr, strings.TrimSpace(string(out)))
		return trial, nil
	}
	expected, err := verify.LoadGoldenResult(opts.RepoRoot, opts.Cell.Program)
	if err != nil {
		trial.Error = fmt.Sprintf("golden: %v", err)
		return trial, nil
	}
	oc := verify.VerifyOutput(opts.Prog, out, expected)
	trial.Verify = &model.Verify{OK: oc.OK, ResultLine: oc.ResultLine, Message: oc.Message}
	if !oc.OK {
		trial.Error = oc.Message
		return trial, nil
	}
	trial.Status = "ok"
	return trial, nil
}

func NormalizeOutput(out []byte) []byte {
	return bytes.TrimSpace(out)
}