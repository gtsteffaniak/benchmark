package planner_test

import (
	"testing"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/planner"
)

func TestBuildFullMatrix(t *testing.T) {
	root, err := config.RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planner.Build(planner.Options{RepoRoot: root, Profile: "verify"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Manifest.Schema != "manifest/v1" {
		t.Fatalf("schema %q", plan.Manifest.Schema)
	}
	// verify profile: 18 programs × 5 pinned langs
	if got := len(plan.Manifest.Matrix); got != 18*5 {
		t.Fatalf("matrix cells = %d, want %d", got, 18*5)
	}
}

func TestChangedPathPlanning(t *testing.T) {
	root, _ := config.RepoRoot()
	plan, err := planner.Build(planner.Options{
		RepoRoot: root,
		Profile:  "verify",
		Lang:     "go",
		Changed:  []string{"programs/01-hello-startup/go/main.go"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, cell := range plan.Manifest.Matrix {
		if cell.Program != "01-hello-startup" {
			t.Fatalf("unexpected program %s", cell.Program)
		}
		if cell.Lang != "go" {
			t.Fatalf("unexpected lang %s", cell.Lang)
		}
	}
}