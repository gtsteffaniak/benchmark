package verify

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

const ResultPrefix = "RESULT "

type Outcome struct {
	OK             bool
	ResultLine     string
	ExpectedSHA256 string
	Message        string
}

func FixturePath(repoRoot, lang, program string) string {
	return filepath.Join(repoRoot, ".fixtures", lang, program+".txt")
}

func LoadExpectedSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(bytes.TrimSpace(data))
	return hex.EncodeToString(sum[:]), nil
}

func ParseResultLine(output []byte) (string, bool) {
	sc := bufio.NewScanner(bytes.NewReader(output))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, ResultPrefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, ResultPrefix)), true
		}
	}
	return "", false
}

func Compare(mode string, got, want string, tol float64) error {
	switch mode {
	case "exact", "hash":
		if got != want {
			return fmt.Errorf("got %q want %q", got, want)
		}
	case "numeric":
		gv, err1 := strconv.ParseFloat(got, 64)
		wv, err2 := strconv.ParseFloat(want, 64)
		if err1 != nil || err2 != nil {
			return fmt.Errorf("numeric parse failed")
		}
		if math.Abs(gv-wv) > tol {
			return fmt.Errorf("delta %g > tol %g", math.Abs(gv-wv), tol)
		}
	default:
		return fmt.Errorf("unknown verify mode %q", mode)
	}
	return nil
}

func VerifyOutput(prog config.Program, output []byte, expected string) Outcome {
	val, ok := ParseResultLine(output)
	if !ok {
		return Outcome{OK: false, Message: "missing RESULT line"}
	}
	if err := Compare(prog.Verify.Mode, val, expected, prog.Verify.Tolerance); err != nil {
		return Outcome{OK: false, ResultLine: val, Message: err.Error()}
	}
	return Outcome{OK: true, ResultLine: val}
}

func HashReader(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}