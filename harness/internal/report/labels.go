package report

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	reGoVer     = regexp.MustCompile(`^(\d+)\.(\d+)`)
	reRustVer   = regexp.MustCompile(`^(\d+)\.(\d+)`)
	reGcc       = regexp.MustCompile(`gcc-(\d+)`)
	rePython    = regexp.MustCompile(`^(\d+)\.(\d+)`)
	reTemurin   = regexp.MustCompile(`temurin-(\d+)`)
)

// MajorDisplayLabel renders user-facing toolchain labels (major / RC only).
func MajorDisplayLabel(lang, versionID string) string {
	lang = strings.ToLower(lang)
	switch lang {
	case "go":
		id := strings.TrimSuffix(versionID, ".")
		if strings.Contains(id, "rc") {
			parts := strings.SplitN(id, "rc", 2)
			majMin := parts[0]
			if m := reGoVer.FindStringSubmatch(majMin); len(m) == 3 {
				return fmt.Sprintf("Go %s.%s RC", m[1], m[2])
			}
			return "Go " + id
		}
		if m := reGoVer.FindStringSubmatch(id); len(m) == 3 {
			return fmt.Sprintf("Go %s.%s", m[1], m[2])
		}
		return "Go " + versionID
	case "rust":
		if m := reRustVer.FindStringSubmatch(versionID); len(m) == 3 {
			return fmt.Sprintf("Rust %s.%s", m[1], m[2])
		}
		return "Rust " + versionID
	case "cpp":
		if m := reGcc.FindStringSubmatch(versionID); len(m) == 2 {
			return "GCC " + m[1]
		}
		return versionID
	case "java":
		if m := reTemurin.FindStringSubmatch(versionID); len(m) == 2 {
			return "Java " + m[1]
		}
		return "Java " + versionID
	case "python":
		if m := rePython.FindStringSubmatch(versionID); len(m) == 3 {
			return fmt.Sprintf("Python %s.%s", m[1], m[2])
		}
		return "Python " + versionID
	default:
		return versionID
	}
}

// VersionSortKey orders majors newest-first within a language.
func VersionSortKey(lang, versionID string) int {
	lang = strings.ToLower(lang)
	switch lang {
	case "go":
		id := strings.TrimSuffix(versionID, ".")
		id = strings.ReplaceAll(id, "rc1", "99") // rc sorts above prior minors in same major
		if m := reGoVer.FindStringSubmatch(id); len(m) == 3 {
			maj, _ := strconvAtoi(m[1])
			min, _ := strconvAtoi(m[2])
			return maj*100 + min
		}
	case "rust":
		if m := reRustVer.FindStringSubmatch(versionID); len(m) == 3 {
			maj, _ := strconvAtoi(m[1])
			min, _ := strconvAtoi(m[2])
			return maj*100 + min
		}
	case "cpp":
		if m := reGcc.FindStringSubmatch(versionID); len(m) == 2 {
			v, _ := strconvAtoi(m[1])
			return v
		}
	case "java":
		if m := reTemurin.FindStringSubmatch(versionID); len(m) == 2 {
			v, _ := strconvAtoi(m[1])
			return v
		}
	case "python":
		if m := rePython.FindStringSubmatch(versionID); len(m) == 3 {
			maj, _ := strconvAtoi(m[1])
			min, _ := strconvAtoi(m[2])
			return maj*100 + min
		}
	}
	return 0
}

func strconvAtoi(s string) (int, bool) {
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}