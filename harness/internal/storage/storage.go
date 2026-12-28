package storage

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gtsteffaniak/benchmark/harness/internal/model"
)

func WriteJSONAtomic(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func AppendTrialJSONL(path string, trial model.Trial) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	return enc.Encode(trial)
}

func ReadTrialsJSONL(path string) ([]model.Trial, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	var out []model.Trial
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		var t model.Trial
		if err := json.Unmarshal(sc.Bytes(), &t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func ManifestPath(resultsDir, manifestID string) string {
	return filepath.Join(resultsDir, manifestID, "manifest.json")
}

func TrialsPath(resultsDir, manifestID string) string {
	return filepath.Join(resultsDir, manifestID, "trials.jsonl")
}

func ReportPath(resultsDir, manifestID string) string {
	return filepath.Join(resultsDir, manifestID, "report.json")
}

func BundleDir(resultsDir, manifestID string) string {
	return filepath.Join(resultsDir, "bundles", manifestID)
}

func WriteBundleMarker(bundleDir string, manifest model.Manifest) error {
	if err := os.MkdirAll(bundleDir, 0o755); err != nil {
		return err
	}
	return WriteJSONAtomic(filepath.Join(bundleDir, "manifest.json"), manifest)
}

func LatestManifestID(resultsDir string) (string, error) {
	entries, err := os.ReadDir(resultsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	var latest string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(resultsDir, e.Name(), "manifest.json")); err == nil {
			if e.Name() > latest {
				latest = e.Name()
			}
		}
	}
	if latest == "" {
		return "", fmt.Errorf("no manifests in %s", resultsDir)
	}
	return latest, nil
}