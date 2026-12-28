package adapters

import (
	"os"
	"path/filepath"
)

// ArtifactSize returns installed artifact bytes (binary, class tree, or script).
func ArtifactSize(repoRoot, lang, verID, progID, built string) int64 {
	switch lang {
	case "java":
		return dirSize(built)
	case "python":
		if st, err := os.Stat(built); err == nil && st.IsDir() {
			return dirSize(built)
		}
		if st, err := os.Stat(built); err == nil {
			return st.Size()
		}
		return 0
	default:
		if st, err := os.Stat(built); err == nil {
			return st.Size()
		}
		return 0
	}
}

func dirSize(root string) int64 {
	var total int64
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		total += info.Size()
		return nil
	})
	return total
}