package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// RepoRoot walks upward from cwd to find config/programs.yaml.
func RepoRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := cwd
	for {
		candidate := filepath.Join(dir, "config", "programs.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("repo root not found from %s", cwd)
		}
		dir = parent
	}
}

func LoadToolchains(repoRoot string) (*ToolchainsFile, error) {
	return loadFile[ToolchainsFile](filepath.Join(repoRoot, "config", "toolchains.yaml"))
}

func LoadProfiles(repoRoot string) (*ProfilesFile, error) {
	return loadFile[ProfilesFile](filepath.Join(repoRoot, "config", "profiles.yaml"))
}

func LoadPrograms(repoRoot string) (*ProgramsFile, error) {
	return loadFile[ProgramsFile](filepath.Join(repoRoot, "config", "programs.yaml"))
}

func loadFile[T any](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v T
	if err := StrictUnmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &v, nil
}

func ProgramByID(p *ProgramsFile, id string) (Program, bool) {
	for _, prog := range p.Programs {
		if prog.ID == id {
			return prog, true
		}
	}
	return Program{}, false
}

func ProgramWeight(p *ProgramsFile, id string) int {
	if p == nil {
		return 1
	}
	if prog, ok := ProgramByID(p, id); ok {
		return EffectiveWeight(prog)
	}
	return 1
}

func ProfileByName(p *ProfilesFile, name string) (Profile, error) {
	prof, ok := p.Profiles[name]
	if !ok {
		return Profile{}, fmt.Errorf("unknown profile %q", name)
	}
	return prof, nil
}

func LookupVersion(tc *ToolchainsFile, lang, id string) (VersionEntry, error) {
	l, ok := tc.Languages[lang]
	if !ok {
		return VersionEntry{}, fmt.Errorf("unknown language %q", lang)
	}
	for _, v := range l.Versions {
		if v.ID == id {
			return v, nil
		}
	}
	return VersionEntry{}, fmt.Errorf("unknown version %q for %q", id, lang)
}

func CountToolchainVersions(t *ToolchainsFile) int {
	n := 0
	for _, lang := range t.Languages {
		n += len(lang.Versions)
	}
	return n
}