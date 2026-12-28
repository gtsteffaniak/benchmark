package verify

import (
	"os"
	"path/filepath"
	"strings"
)

// LoadGoldenResult reads programs/<id>/golden/verify/result.line (or result.txt).
func LoadGoldenResult(repoRoot, programID string) (string, error) {
	base := filepath.Join(repoRoot, "programs", programID, "golden", "verify")
	for _, name := range []string{"result.line", "result.txt"} {
		data, err := os.ReadFile(filepath.Join(base, name))
		if err != nil {
			continue
		}
		line := strings.TrimSpace(string(data))
		if strings.HasPrefix(line, ResultPrefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, ResultPrefix)), nil
		}
		return line, nil
	}
	return "", os.ErrNotExist
}