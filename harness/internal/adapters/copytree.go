package adapters

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

func copyTree(srcRoot, dstRoot string) error {
	return filepath.Walk(srcRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(dstRoot, rel), 0o755)
		}
		if strings.HasSuffix(path, ".go") && strings.HasSuffix(filepath.Base(path), "_test.go") {
			return nil
		}
		return copyFile(path, filepath.Join(dstRoot, rel))
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, cpErr := io.Copy(out, in)
	closeErr := out.Close()
	if cpErr != nil {
		return cpErr
	}
	return closeErr
}

func listCppSources(dir string) ([]string, error) {
	var srcs []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if strings.HasSuffix(path, ".cpp") {
			srcs = append(srcs, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(srcs) == 0 {
		return nil, os.ErrNotExist
	}
	return srcs, nil
}

func listJavaSources(dir string) ([]string, error) {
	var srcs []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if strings.HasSuffix(path, ".java") {
			srcs = append(srcs, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(srcs) == 0 {
		return nil, os.ErrNotExist
	}
	return srcs, nil
}

func rustEntry(dir string) string {
	srcMain := filepath.Join(dir, "src", "main.rs")
	if st, err := os.Stat(srcMain); err == nil && !st.IsDir() {
		return srcMain
	}
	return filepath.Join(dir, "main.rs")
}

func goMultiPackage(dir string) bool {
	for _, name := range []string{"go.mod", "cmd", "internal"} {
		if st, err := os.Stat(filepath.Join(dir, name)); err == nil {
			if name == "go.mod" || st.IsDir() {
				return true
			}
		}
	}
	return false
}