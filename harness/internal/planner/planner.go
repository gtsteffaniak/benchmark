package planner

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/model"
)

type Options struct {
	RepoRoot  string
	Profile   string
	Lang      string
	Version   string
	Program   string
	Changed   []string
	Reason    string
}

type Plan struct {
	Manifest model.Manifest
	Profile  config.Profile
}

func Build(opts Options) (*Plan, error) {
	if opts.RepoRoot == "" {
		root, err := config.RepoRoot()
		if err != nil {
			return nil, err
		}
		opts.RepoRoot = root
	}
	profiles, err := config.LoadProfiles(opts.RepoRoot)
	if err != nil {
		return nil, err
	}
	programs, err := config.LoadPrograms(opts.RepoRoot)
	if err != nil {
		return nil, err
	}
	toolchains, err := config.LoadToolchains(opts.RepoRoot)
	if err != nil {
		return nil, err
	}
	profileName := opts.Profile
	if profileName == "" {
		profileName = "verify"
	}
	profile, err := config.ProfileByName(profiles, profileName)
	if err != nil {
		return nil, err
	}

	targetPrograms := selectPrograms(programs, opts, opts.Changed)
	targetLangs := selectLangs(toolchains, opts, profileName)

	matrix := make([]model.MatrixCell, 0, len(targetPrograms)*len(targetLangs))
	for _, lang := range targetLangs {
		for _, ver := range lang.Versions {
			if opts.Version != "" && ver.ID != opts.Version {
				continue
			}
			for _, prog := range targetPrograms {
				if opts.Program != "" && prog.ID != opts.Program {
					continue
				}
				matrix = append(matrix, model.MatrixCell{
					Lang:       lang.Name,
					Version:    ver.ID,
					Program:    prog.ID,
					Tier:       prog.Tier,
					WorkUnits:  prog.WorkUnits,
					TimeoutSec: prog.TimeoutSec,
				})
			}
		}
	}
	if len(matrix) == 0 {
		return nil, fmt.Errorf("empty plan matrix")
	}

	manifest := model.Manifest{
		Schema:    model.SchemaManifest,
		ID:        newManifestID(),
		CreatedAt: time.Now().UTC(),
		RepoRoot:  opts.RepoRoot,
		Profile:   profileName,
		Git:       readGit(opts.RepoRoot),
		Matrix:    matrix,
		Paths: model.ManifestPaths{
			ResultsDir:  filepath.Join(opts.RepoRoot, "results"),
			FixturesDir: filepath.Join(opts.RepoRoot, ".fixtures"),
			BundlePath:  filepath.Join(opts.RepoRoot, "results", "bundles"),
		},
		Reason: opts.Reason,
	}
	return &Plan{Manifest: manifest, Profile: profile}, nil
}

type langVersions struct {
	Name     string
	Versions []config.VersionEntry
}

func selectLangs(t *config.ToolchainsFile, opts Options, profileName string) []langVersions {
	var out []langVersions
	for name, lang := range t.Languages {
		if opts.Lang != "" && name != opts.Lang {
			continue
		}
		vers := lang.Versions
		if profileName == "verify" {
			vers = pinnedVersions(vers)
		}
		out = append(out, langVersions{Name: name, Versions: vers})
	}
	return out
}

func pinnedVersions(vers []config.VersionEntry) []config.VersionEntry {
	var pinned []config.VersionEntry
	for _, v := range vers {
		if v.VerifyPin {
			pinned = append(pinned, v)
		}
	}
	if len(pinned) == 0 && len(vers) > 0 {
		// Fallback: newest non-preview entry.
		for i := len(vers) - 1; i >= 0; i-- {
			if !vers[i].Preview {
				return []config.VersionEntry{vers[i]}
			}
		}
		return []config.VersionEntry{vers[len(vers)-1]}
	}
	return pinned
}

func selectPrograms(p *config.ProgramsFile, opts Options, changed []string) []config.Program {
	if opts.Program != "" {
		if prog, ok := config.ProgramByID(p, opts.Program); ok {
			return []config.Program{prog}
		}
		return nil
	}
	if len(changed) == 0 {
		return p.Programs
	}
	touched := map[string]struct{}{}
	for _, path := range changed {
		path = filepath.ToSlash(path)
		if !strings.HasPrefix(path, "programs/") {
			continue
		}
		parts := strings.Split(path, "/")
		if len(parts) < 2 {
			continue
		}
		touched[parts[1]] = struct{}{}
	}
	if len(touched) == 0 {
		return p.Programs
	}
	var out []config.Program
	for _, prog := range p.Programs {
		if _, ok := touched[prog.ID]; ok {
			out = append(out, prog)
		}
	}
	if len(out) == 0 {
		return p.Programs
	}
	return out
}

func readGit(repoRoot string) model.GitInfo {
	info := model.GitInfo{Commit: "unknown", Branch: "unknown"}
	if out, err := exec.Command("git", "-C", repoRoot, "rev-parse", "HEAD").Output(); err == nil {
		info.Commit = strings.TrimSpace(string(out))
	}
	if out, err := exec.Command("git", "-C", repoRoot, "rev-parse", "--abbrev-ref", "HEAD").Output(); err == nil {
		info.Branch = strings.TrimSpace(string(out))
	}
	if out, err := exec.Command("git", "-C", repoRoot, "status", "--porcelain").Output(); err == nil {
		info.Dirty = strings.TrimSpace(string(out)) != ""
	}
	return info
}

func newManifestID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return time.Now().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b[:])
}