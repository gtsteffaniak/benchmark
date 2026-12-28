package adapters

import (
	"os"
	"path/filepath"
)

// CleanBuildArtifacts removes cached build outputs so the next Build times a real compile.
func CleanBuildArtifacts(repoRoot, lang, verID, progID string) error {
	switch lang {
	case "go":
		return os.RemoveAll(filepath.Join(repoRoot, ".scratch", "go", verID, progID))
	case "rust", "cpp":
		bin := scratchBin(repoRoot, lang, verID, progID)
		_ = os.Remove(bin)
		return nil
	case "java":
		return os.RemoveAll(filepath.Join(repoRoot, ".scratch", "java", verID, progID, "classes"))
	default:
		return nil
	}
}