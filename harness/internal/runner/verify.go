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
	ImportSetupNS int64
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
		if req.Lang == "go" {
			elapsed, err := adapters.PrimeGoImports(ctx, req.RepoRoot, req.ProgramID)
			if err != nil {
				return trial, fmt.Errorf("prime Go imports: %w", err)
			}
			build.ImportSetupNS = elapsed.Nanoseconds()
		}
		path, elapsed, err := ad.Build(ctx, req)
		build.BuildWallNS = elapsed.Nanoseconds()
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
	trial.Timing.ImportSetupNS = build.ImportSetupNS
	trial.Timing.ArtifactBytes = build.ArtifactBytes
	built := build.Path
	args := ad.LaunchArgs(req, built)
	progDir := adapters.ProgramDir(opts.RepoRoot, opts.Cell.Lang, opts.Cell.Program)

	expected, err := verify.LoadGoldenResult(opts.RepoRoot, opts.Cell.Program)
	if err != nil {
		return trial, fmt.Errorf("golden: %w", err)
	}

	// Pages measures fresh processes. Discard the first launch to prime file
	// caches, then take a median so one slow launch cannot dominate the cell.
	warmups, samples := 0, 1
	if opts.Stage == "prebuilt" {
		warmups, samples = 1, 3
	}
	for i := 0; i < warmups+samples; i++ {
		var pr procResult
		if opts.Cell.Lang == "java" {
			pr = runJava(ctx, progDir, built, []string{"Main", "--mode=verify"}, false)
		} else {
			pr = runProc(ctx, progDir, args, false)
		}
		if pr.Err != nil {
			return trial, fmt.Errorf("launch %d: %w: %s", i+1, pr.Err, strings.TrimSpace(string(pr.Stderr)))
		}
		oc := verify.VerifyOutput(opts.Prog, pr.Stdout, expected)
		trial.Verify = &model.Verify{OK: oc.OK, ResultLine: oc.ResultLine, Message: oc.Message}
		if !oc.OK {
			return trial, fmt.Errorf("launch %d: %s", i+1, oc.Message)
		}
		if i < warmups {
			continue
		}
		if pr.WallNS <= 0 {
			return trial, fmt.Errorf("invalid wall time on launch %d", i+1)
		}
		trial.Timing.WallNS = append(trial.Timing.WallNS, pr.WallNS)
		trial.Timing.UserNS = append(trial.Timing.UserNS, pr.UserNS)
		trial.Timing.SysNS = append(trial.Timing.SysNS, pr.SysNS)
	}
	trial.RecordedAt = time.Now().UTC()
	trial.Status = "ok"
	return trial, nil
}

func NormalizeOutput(out []byte) []byte {
	return bytes.TrimSpace(out)
}
