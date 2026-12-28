package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alecthomas/kong"
	"github.com/gtsteffaniak/benchmark/harness/internal/admission"
	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/docker"
	"github.com/gtsteffaniak/benchmark/harness/internal/hostinfo"
	"github.com/gtsteffaniak/benchmark/harness/internal/model"
	"github.com/gtsteffaniak/benchmark/harness/internal/planner"
	"github.com/gtsteffaniak/benchmark/harness/internal/report"
	"github.com/gtsteffaniak/benchmark/harness/internal/runner"
	"github.com/gtsteffaniak/benchmark/harness/internal/storage"
)

type CLI struct {
	Repo string `help:"Repository root (auto-detected when empty)." type:"existingdir"`

	Doctor     doctorCmd     `cmd:"doctor" help:"Summarize config and host readiness."`
	Plan       planCmd       `cmd:"plan" help:"Emit manifest JSON."`
	PullImages pullImagesCmd `cmd:"pull-images" help:"Pull toolchain container images."`
	Fixtures   fixturesCmd   `cmd:"fixtures" help:"Print fixtures directory."`
	Verify     verifyCmd     `cmd:"verify" help:"Golden verification (tiny fixtures)."`
	Bench      benchCmd      `cmd:"bench" help:"Benchmark profile (reserved host)."`
	BenchFinal benchFinal    `cmd:"bench-final" help:"Full profile benchmark."`
	Compare    compareCmd    `cmd:"compare" help:"Compare profile with bootstrap CIs."`
	Resume     resumeCmd     `cmd:"resume" help:"Print latest manifest id."`
	Report     reportCmd     `cmd:"report" help:"Build report.json from results."`
	Site       siteCmd       `cmd:"site" help:"Publish site/data/report.json (main or branch vs main)."`
	Clean      cleanCmd      `cmd:"clean" help:"Remove scratch and results."`
}

type doctorCmd struct{}
type pullImagesCmd struct{}
type fixturesCmd struct{}
type resumeCmd struct{}
type cleanCmd struct{}

type profileFlags struct {
	Profile string `help:"Profile name."`
	Lang    string `help:"Language filter (maps to BENCH_LANG)."`
	Ver     string `help:"Toolchain version id."`
	Prog    string `help:"Program id."`
}

type planCmd struct {
	profileFlags
}

type verifyCmd struct {
	profileFlags
	Stage string `default:"verify" enum:"verify,prepare,prebuilt" help:"Build and verify, prepare artifacts only, or verify prepared artifacts."`
}

type benchCmd struct {
	profileFlags
}

type benchFinal struct {
	profileFlags
}

type compareCmd struct {
	profileFlags
}

type reportCmd struct {
	Profile string `help:"Ignored; for Makefile symmetry."`
}

type siteCmd struct {
	Main     bool   `help:"Mark as production main build (no comparison section)."`
	Baseline string `help:"Path to main branch report.json for branch comparisons." type:"existingfile"`
	Branch   string `help:"Git branch name (defaults to BENCH_BRANCH or GITHUB_REF_NAME)."`
	Ref      string `help:"Git commit SHA (defaults to BENCH_REF or GITHUB_SHA)."`
}

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Name("bench-runner"),
		kong.Description("Benchmark orchestration (measurement uses bench-timer)."),
		kong.UsageOnError(),
	)
	if err := ctx.Run(&cli); err != nil {
		fmt.Fprintf(os.Stderr, "bench-runner: %v\n", err)
		os.Exit(1)
	}
}

func (c *CLI) repoRoot() (string, error) {
	if c.Repo != "" {
		return c.Repo, nil
	}
	return config.RepoRoot()
}

func (doctorCmd) Run(c *CLI) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runDoctor(root)
}

func (p *planCmd) Run(c *CLI) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runPlan(root, toPlanner(root, p.profileFlags, ""))
}

func (pullImagesCmd) Run(c *CLI) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runPullImages(root)
}

func (fixturesCmd) Run(c *CLI) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runFixtures(root)
}

func (v *verifyCmd) Run(c *CLI) error {
	return runProfile(c, v.profileFlags, v.Stage, true)
}

func (b *benchCmd) Run(c *CLI) error {
	return runProfile(c, b.profileFlags, "bench", false)
}

func (b *benchFinal) Run(c *CLI) error {
	return runProfile(c, b.profileFlags, "bench-final", false)
}

func (cmp *compareCmd) Run(c *CLI) error {
	return runProfile(c, cmp.profileFlags, "compare", false)
}

func runProfile(c *CLI, f profileFlags, mode string, verifyOnly bool) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runBench(root, mode, toPlanner(root, f, mode), verifyOnly)
}

func (resumeCmd) Run(c *CLI) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runResume(root)
}

func (r *reportCmd) Run(c *CLI) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runReport(root, r.Profile)
}

func (s *siteCmd) Run(c *CLI) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runSite(root, s)
}

func (cleanCmd) Run(c *CLI) error {
	root, err := c.repoRoot()
	if err != nil {
		return err
	}
	return runClean(root)
}

func toPlanner(repoRoot string, f profileFlags, mode string) planner.Options {
	profile := f.Profile
	if profile == "" {
		profile = "verify"
		switch mode {
		case "bench-final":
			profile = "full"
		case "compare":
			profile = "compare"
		case "bench":
			profile = "explore"
		}
	}
	return planner.Options{
		RepoRoot: repoRoot,
		Profile:  profile,
		Lang:     f.Lang,
		Version:  f.Ver,
		Program:  f.Prog,
	}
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
	for i, cell := range plan.Manifest.Matrix {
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
					var verifyErr error
					trial, verifyErr = runner.VerifyCell(runCtx, runner.VerifyOptions{
						RepoRoot: repoRoot,
						Cell:     cell,
						Prog:     prog,
						Ver:      ver,
						Stage:    mode,
					})
					if verifyErr != nil {
						trial.Error = verifyErr.Error()
					}
					trial.ManifestID = plan.Manifest.ID
					trial.TrialIndex = i
					cancel()
				}
			}
			if trial.Status == "ok" || (mode == "prepare" && trial.Status == "prepared") {
				okN++
			} else {
				fmt.Fprintf(os.Stderr, "%s %s %s: %s\n", cell.Lang, cell.Version, cell.Program, trial.Error)
				failN++
			}
		}
		if err := storage.AppendTrialJSONL(storage.TrialsPath(resDir, plan.Manifest.ID), trial); err != nil {
			return err
		}
	}
	plan.Manifest.FinishedAt = time.Now().UTC()
	hostSnap := hostinfo.Collect()
	plan.Manifest.Host = &model.HostEnvironment{
		CPUModel:           hostSnap.CPUModel,
		CPUCores:           hostSnap.CPUCores,
		RAMGiB:             hostSnap.RAMGiB,
		OS:                 hostSnap.OS,
		Kernel:             hostSnap.Kernel,
		ContainerCPUs:      hostSnap.ContainerCPUs,
		ContainerMemoryGiB: hostSnap.ContainerMemoryGiB,
		NetworkIsolated:    hostSnap.NetworkIsolated,
	}
	plan.Manifest.Protocol = &model.RunProtocol{
		DeterminismOK: failN == 0,
		Driver:        "native",
	}
	_ = storage.WriteJSONAtomic(storage.ManifestPath(resDir, plan.Manifest.ID), plan.Manifest)
	_ = storage.WriteBundleMarker(storage.BundleDir(resDir, plan.Manifest.ID), plan.Manifest)
	fmt.Printf("manifest %s matrix=%d profile=%s %s_ok=%d %s_failed=%d\n",
		plan.Manifest.ID, len(plan.Manifest.Matrix), plan.Manifest.Profile, mode, okN, mode, failN)
	if verifyOnly && failN > 0 {
		return fmt.Errorf("%d %s failures", failN, mode)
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
	_ = profile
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
	toolchains, _ := config.LoadToolchains(repoRoot)
	programs, _ := config.LoadPrograms(repoRoot)
	rep := report.Generate(report.Options{
		Manifest:   manifest,
		Profile:    prof,
		Trials:     trials,
		PrevReport: prev,
		RedactHost: true,
		Toolchains: toolchains,
		Programs:   programs,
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

func runSite(repoRoot string, s *siteCmd) error {
	sitePath := filepath.Join(repoRoot, "site", "data", "report.json")
	rep, err := report.LoadReportFile(sitePath)
	if err != nil {
		if rerr := runReport(repoRoot, ""); rerr != nil {
			return fmt.Errorf("no site report and no results: %w", err)
		}
		rep, err = report.LoadReportFile(sitePath)
		if err != nil {
			return err
		}
	}
	branch := s.Branch
	if branch == "" {
		branch = os.Getenv("BENCH_BRANCH")
	}
	if branch == "" {
		branch = os.Getenv("GITHUB_REF_NAME")
	}
	ref := s.Ref
	if ref == "" {
		ref = os.Getenv("BENCH_REF")
	}
	if ref == "" {
		ref = os.Getenv("GITHUB_SHA")
	}
	main := s.Main
	if !main && branch == "main" {
		main = true
	}
	var baseline *model.Report
	if !main {
		if s.Baseline == "" {
			return fmt.Errorf("branch site publish requires --baseline (main report.json)")
		}
		b, err := report.LoadReportFile(s.Baseline)
		if err != nil {
			return err
		}
		baseline = &b
	}
	_, err = report.PublishSite(report.SiteOptions{
		RepoRoot: repoRoot,
		Report:   rep,
		Main:     main,
		Branch:   branch,
		Ref:      ref,
		Baseline: baseline,
	})
	return err
}

func runClean(repoRoot string) error {
	for _, p := range []string{".scratch", "results"} {
		target := filepath.Join(repoRoot, p)
		fmt.Printf("clean %s\n", target)
		_ = os.RemoveAll(target)
	}
	return nil
}