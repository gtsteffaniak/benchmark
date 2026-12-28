package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/adapters"
	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/docker"
	"github.com/gtsteffaniak/benchmark/harness/internal/model"
	"github.com/gtsteffaniak/benchmark/harness/internal/storage"
	"github.com/gtsteffaniak/benchmark/harness/internal/verify"
)

type VerifyOptions struct {
	RepoRoot string
	Cell     model.MatrixCell
	Prog     config.Program
	Ver      config.VersionEntry
	Timeout  time.Duration
	Stage    string
}

// A preparation job and its runtime job mount the checkout at the same path.
type preparedBuild struct {
	Path          string
	BuildWallNS   int64
	ArtifactBytes int64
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
		RepoRoot:     opts.RepoRoot,
		Lang:         opts.Cell.Lang,
		Version:      opts.Ver,
		ProgramID:    opts.Cell.Program,
		WorkUnits:    opts.Prog.WorkUnits,
		ForceRebuild: true,
	}
	dir := filepath.Join(req.RepoRoot, ".scratch", req.Lang, req.Version.ID, req.ProgramID)
	metadata := filepath.Join(dir, "prepared.json")
	var build preparedBuild
	if opts.Stage == "prebuilt" {
		data, err := os.ReadFile(metadata)
		if err != nil {
			return trial, err
		}
		if err := json.Unmarshal(data, &build); err != nil {
			return trial, err
		}
		if _, err := os.Stat(build.Path); err != nil {
			return trial, err
		}
	} else {
		start := time.Now()
		path, err := ad.Build(ctx, req)
		build.BuildWallNS = time.Since(start).Nanoseconds()
		if err != nil {
			trial.Error = err.Error()
			return trial, nil
		}
		build.Path = path
		build.ArtifactBytes = adapters.ArtifactSize(req.RepoRoot, req.Lang, req.Version.ID, req.ProgramID, path)
		if opts.Stage == "prepare" {
			if err := storage.WriteJSONAtomic(metadata, build); err != nil {
				return trial, err
			}
			trial.Status = "prepared"
			return trial, nil
		}
	}
	trial.Timing.BuildWallNS = build.BuildWallNS
	trial.Timing.ArtifactBytes = build.ArtifactBytes
	built := build.Path
	args := ad.LaunchArgs(req, built)
	progDir := adapters.ProgramDir(opts.RepoRoot, opts.Cell.Lang, opts.Cell.Program)

	var pr procResult
	if opts.Cell.Lang == "java" {
		pr = runJava(ctx, progDir, built, []string{"Main", "--mode=verify"}, false)
		trial.Timing.StartupWallNS = pr.WallNS
		if opts.Cell.Program == "01-hello-startup" {
			// Already captured.
		}
	} else {
		pr = runProc(ctx, progDir, args, false)
	}
	out := pr.Stdout
	runErr := pr.Err

	trial.Timing.WallNS = []int64{pr.WallNS}
	trial.Timing.UserNS = []int64{pr.UserNS}
	trial.Timing.SysNS = []int64{pr.SysNS}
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
