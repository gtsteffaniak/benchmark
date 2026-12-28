package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const program = "08-json-parse-gen"
const version = 1

const fnvOffset uint64 = 0xcbf29ce484222325
const fnvPrime uint64 = 0x100000001b3

func fnv1a64Bytes(data []byte) uint64 {
	h := fnvOffset
	for _, b := range data {
		h ^= uint64(b)
		h *= fnvPrime
	}
	return h
}

func parseConfig(args []string) (string, string) {
	mode := "verify"
	fixture := os.Getenv("BENCH_FIXTURE")
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		} else if len(a) > 0 && a[0] != '-' && fixture == "" {
			fixture = a
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	if fixture == "" {
		if mode == "verify" {
			fixture = filepath.Join("..", "fixtures", "doc-tiny.json")
		} else {
			fixture = filepath.Join("..", "fixtures", "doc-full.json")
		}
	}
	return mode, fixture
}

func transform(v any) any {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make(map[string]any, len(t))
		for _, k := range keys {
			out[k] = transform(t[k])
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = transform(x)
		}
		return out
	case float64:
		if t == float64(int64(t)) {
			return int(t) + 1
		}
		return t
	case string:
		r := []rune(t)
		for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
			r[i], r[j] = r[j], r[i]
		}
		return string(r)
	default:
		return t
	}
}

func countObjects(v any) int {
	switch t := v.(type) {
	case map[string]any:
		n := 1
		for _, x := range t {
			n += countObjects(x)
		}
		return n
	case []any:
		n := 0
		for _, x := range t {
			n += countObjects(x)
		}
		return n
	default:
		return 0
	}
}

func main() {
	mode, fixture := parseConfig(os.Args[1:])
	raw, err := os.ReadFile(fixture)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read: %v\n", err)
		os.Exit(1)
	}
	var data any
	if err := json.Unmarshal(raw, &data); err != nil {
		fmt.Fprintf(os.Stderr, "json: %v\n", err)
		os.Exit(1)
	}
	out := transform(data)
	encoded, err := json.Marshal(out)
	if err != nil {
		os.Exit(1)
	}
	// normalize: Go marshal sorts map keys already but re-marshal for consistency
	var norm any
	_ = json.Unmarshal(encoded, &norm)
	encoded, _ = json.Marshal(norm)
	objs := countObjects(out)
	h := fnv1a64Bytes(encoded)
	fmt.Printf("RESULT version=%d program=%s mode=%s objects=%d checksum=%016x\n",
		version, program, mode, objs, h)
}