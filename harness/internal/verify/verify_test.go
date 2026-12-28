package verify_test

import (
	"testing"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/verify"
)

func TestParseResultLine(t *testing.T) {
	out := []byte("noise\nRESULT 42\n")
	val, ok := verify.ParseResultLine(out)
	if !ok || val != "42" {
		t.Fatalf("parse=%q ok=%v", val, ok)
	}
}

func TestNumericTolerance(t *testing.T) {
	prog := config.Program{Verify: config.VerifyConfig{Mode: "numeric", Tolerance: 1e-3}}
	o := verify.VerifyOutput(prog, []byte("RESULT 1.0005\n"), "1.0")
	if !o.OK {
		t.Fatal(o.Message)
	}
	o = verify.VerifyOutput(prog, []byte("RESULT 2\n"), "1.0")
	if o.OK {
		t.Fatal("expected failure")
	}
}