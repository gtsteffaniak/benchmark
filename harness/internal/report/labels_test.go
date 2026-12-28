package report_test

import (
	"testing"

	"github.com/gtsteffaniak/benchmark/harness/internal/report"
)

func TestMajorDisplayLabel(t *testing.T) {
	cases := map[string]string{
		"go|1.22.12":     "Go 1.22",
		"go|1.28rc1":     "Go 1.28 RC",
		"rust|1.96.1":    "Rust 1.96",
		"cpp|gcc-13.5.0": "GCC 13",
		"java|temurin-21": "Java 21",
		"python|3.12.16": "Python 3.12",
	}
	for key, want := range cases {
		lang, ver, _ := stringsCut(key)
		got := report.MajorDisplayLabel(lang, ver)
		if got != want {
			t.Fatalf("%s: got %q want %q", key, got, want)
		}
	}
}

func stringsCut(key string) (string, string, bool) {
	for i, c := range key {
		if c == '|' {
			return key[:i], key[i+1:], true
		}
	}
	return key, "", false
}