package config_test

import (
	"path/filepath"
	"testing"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

func TestLoadRepoConfigs(t *testing.T) {
	root, err := config.RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	tc, err := config.LoadToolchains(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := config.CountToolchainVersions(tc); got != 33 {
		t.Fatalf("toolchain versions = %d, want 33", got)
	}
	if tc.Clang.Enabled {
		t.Fatal("clang should be disabled")
	}
	programs, err := config.LoadPrograms(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(programs.Programs) != 18 {
		t.Fatalf("programs = %d, want 18", len(programs.Programs))
	}
	profiles, err := config.LoadProfiles(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"verify", "explore", "compare", "full"} {
		if _, err := config.ProfileByName(profiles, name); err != nil {
			t.Fatalf("profile %s: %v", name, err)
		}
	}
}

func TestStrictRejectsUnknownKey(t *testing.T) {
	bad := []byte("schema: programs/v1\nprograms: []\nunknown: 1\n")
	var pf config.ProgramsFile
	if err := config.StrictUnmarshal(bad, &pf); err == nil {
		t.Fatal("expected unknown key error")
	}
}

func TestProgramByID(t *testing.T) {
	root, _ := config.RepoRoot()
	programs, _ := config.LoadPrograms(root)
	if _, ok := config.ProgramByID(programs, "01-hello-startup"); !ok {
		t.Fatal("01-hello-startup missing")
	}
	_ = filepath.Join(root, "config")
}