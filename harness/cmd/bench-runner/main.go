package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/admission"
	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/docker"
	"github.com/gtsteffaniak/benchmark/harness/internal/model"
	"github.com/gtsteffaniak/benchmark/harness/internal/planner"
	"github.com/gtsteffaniak/benchmark/harness/internal/report"
	"github.com/gtsteffaniak/benchmark/harness/internal/runner"
	"github.com/gtsteffaniak/benchmark/harness/internal/storage"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	if err := dispatch(cmd, args); err != nil {
		fmt.Fprintf(os.Stderr, "bench-runner: %v\n", err)
		os.Exit(1)
	}
}

func dispatch(cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	profile := fs.String("profile", "", "profile name")
	lang := fs.String("lang", "", "language filter")
	ver := fs.String("ver", "", "toolchain version")
	prog := fs.String("prog", "", "program id")
	repo := fs.String("repo", "", "repo root override")
	_ = fs.Parse(args)

	root := *repo
	if root == "" {
		r, err := config.RepoRoot()
		if err != nil {
			return err
		}
		root = r
	}

	switch cmd {
	case "doctor":
		return runDoctor(root)
	case "plan":
		return runPlan(root, planner.Options{RepoRoot: root, Profile: *profile, Lang: *lang, Version: *ver, Program: *prog})
	case "pull-images":
		return runPullImages(root)
	case "fixtures":
		return runFixtures(root)
	case "verify", "bench", "bench-final", "compare":
		return runBench(root, cmd, planner.Options{RepoRoot: root, Profile: *profile, Lang: *lang, Version: *ver, Program: *prog}, cmd == "verify")
	case "resume":
		return runResume(root)
	case "report":
		return runReport(root, *profile)
	case "clean":
		return runClean(root)
	default:
		usage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `bench-runner commands:
  doctor plan pull-images fixtures verify bench bench-final compare resume report clean
`)
}

func runDoctor(repoRoot string) error {
	tc, err := config.LoadToolchains(repoRoot)
	if err != nil {
		return err
	}
	profiles, err := config.LoadProfiles(repoRoot)
	if err != nil {
		return err
	}
	programs, err := config.LoadPrograms(repoRoot)
	if err != nil {
		return err
	}
	fmt.Printf("toolchain versions: %d (clang enabled: %v)\n", config.CountToolchainVersions(tc), tc.Clang.Enabled)
	fmt.Printf("profiles: %d programs: %d\n", len(profiles.Profiles), len(programs.Programs))
	dk := docker.New()
	fmt.Printf("docker: %v\n", dk.Available())
	return nil
}

func runPlan(repoRoot string, opts planner.Options) error {
	opts.RepoRoot = repoRoot
	p, err := planner.Build(opts)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(p.Manifest)
}

func runPullImages(repoRoot string) error {
	tc, err := config.LoadToolchains(repoRoot)
	if err != nil {
		return err
	}
	dk := docker.New()
	ctx := context.Background()
	for _, lang := range tc.Languages {
		for _, ver := range lang.Versions {
			if ver.Image == "" {
				continue
			}
			fmt.Printf("pulling %s\n", ver.Image)
			if err := dk.Pull(ctx, ver.Image); err != nil {
				fmt.Printf("warn: %v\n", err)
			}
		}
	}
	return nil
}

func runFixtures(repoRoot string) error {
	fmt.Printf("fixtures dir: %s\n", filepath.Join(repoRoot, ".fixtures"))
	return nil
}

func runBench(repoRoot, mode string, opts planner.Options, verifyOnly bool) error {
	if opts.Profile == "" {
		opts.Profile = "verify"
		if mode == "bench-final" {
			opts.Profile = "full"
		} else if mode == "compare" {
			opts.Profile = "compare"
		}
	}
	plan, err := planner.Build(opts)
	if err != nil {
		return err
	}
	lockPath := ""
	if opts.Profile == "verify" {
		lockPath = filepath.Join(repoRoot, ".scratch", "host.lock")
	}
	ctrl := admission.New(lockPath)
	if err := ctrl.Acquire(plan.Manifest.ID); err != nil {
		if strings.Contains(err.Error(), "deferred_busy") {
			fmt.Println(err.Error())
			return nil
		}
		return err
	}
	defer ctrl.Release()

	resDir := plan.Manifest.Paths.ResultsDir
	if err := storage.WriteJSONAtomic(storage.ManifestPath(resDir, plan.Manifest.ID), plan.Manifest); err != nil {
		return err
	}
	programs, err := config.LoadPrograms(repoRoot)
	if err != nil {
		return err
	}
	toolchains, err := config.LoadToolchains(repoRoot)
	if err != nil {
		return err
	}
	ctx := context.Background()
	var okN, failN int
	for i := range plan.Manifest.Matrix {
		cell := plan.Manifest.Matrix[i]
		trial := model.Trial{
			Schema:     model.SchemaTrial,
			ManifestID: plan.Manifest.ID,
			TrialIndex: i,
			Lang:       cell.Lang,
			Version:    cell.Version,
			Program:    cell.Program,
			Profile:    plan.Manifest.Profile,
			Status:     "skipped",
			Timing:     model.Timing{WallNS: []int64{0}},
			RecordedAt: time.Now().UTC(),
		}
		if verifyOnly {
			prog, found := config.ProgramByID(programs, cell.Program)
			if !found {
				trial.Status = "failed"
				trial.Error = "unknown program"
			} else {
				ver, verr := config.LookupVersion(toolchains, cell.Lang, cell.Version)
				if verr != nil {
					trial.Status = "failed"
					trial.Error = verr.Error()
				} else {
					runCtx, cancel := context.WithTimeout(ctx, time.Duration(prog.TimeoutSec)*time.Second)
					trial, _ = runner.VerifyCell(runCtx, runner.VerifyOptions{
						RepoRoot: repoRoot,
						Cell:     cell,
						Prog:     prog,
						Ver:      ver,
					})
					trial.ManifestID = plan.Manifest.ID
					trial.TrialIndex = i
					cancel()
				}
			}
			if trial.Status == "ok" {
				okN++
			} else {
				failN++
			}
		}
		if err := storage.AppendTrialJSONL(storage.TrialsPath(resDir, plan.Manifest.ID), trial); err != nil {
			return err
		}
	}
	_ = storage.WriteBundleMarker(storage.BundleDir(resDir, plan.Manifest.ID), plan.Manifest)
	fmt.Printf("manifest %s matrix=%d profile=%s verify_ok=%d verify_failed=%d\n",
		plan.Manifest.ID, len(plan.Manifest.Matrix), plan.Manifest.Profile, okN, failN)
	if verifyOnly && failN > 0 {
		return fmt.Errorf("%d verify failures", failN)
	}
	return nil
}

func runResume(repoRoot string) error {
	resDir := filepath.Join(repoRoot, "results")
	id, err := storage.LatestManifestID(resDir)
	if err != nil {
		return err
	}
	fmt.Printf("resume manifest %s\n", id)
	return nil
}

func runReport(repoRoot string, profile string) error {
	resDir := filepath.Join(repoRoot, "results")
	id, err := storage.LatestManifestID(resDir)
	if err != nil {
		return err
	}
	trials, err := storage.ReadTrialsJSONL(storage.TrialsPath(resDir, id))
	if err != nil {
		return err
	}
	var manifest model.Manifest
	data, err := os.ReadFile(storage.ManifestPath(resDir, id))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	profiles, err := config.LoadProfiles(repoRoot)
	if err != nil {
		return err
	}
	prof, err := config.ProfileByName(profiles, manifest.Profile)
	if err != nil {
		return err
	}
	var prev *model.Report
	prevPath := filepath.Join(repoRoot, "site", "data", "report.json")
	if b, err := os.ReadFile(prevPath); err == nil {
		var pr model.Report
		if json.Unmarshal(b, &pr) == nil {
			prev = &pr
		}
	}
	rep := report.Generate(report.Options{
		Manifest:   manifest,
		Profile:    prof,
		Trials:     trials,
		PrevReport: prev,
		RedactHost: true,
	})
	if err := storage.WriteJSONAtomic(storage.ReportPath(resDir, id), rep); err != nil {
		return err
	}
	sitePath := filepath.Join(repoRoot, "site", "data", "report.json")
	if err := storage.WriteJSONAtomic(sitePath, rep); err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(rep.Summary)
}

func runClean(repoRoot string) error {
	for _, p := range []string{".scratch", filepath.Join("results")} {
		target := filepath.Join(repoRoot, p)
		fmt.Printf("clean %s\n", target)
		_ = os.RemoveAll(target)
	}
	return nil
}