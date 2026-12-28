package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const program = "16-file-indexer-search"
const version = 1

const fnvOffset uint64 = 0xcbf29ce484222325
const fnvPrime uint64 = 0x100000001b3

func fnv1a64U64(h, x uint64) uint64 {
	h ^= x & 0xffffffffffffffff
	for shift := 0; shift < 64; shift += 8 {
		b := (x >> shift) & 0xff
		h ^= b
		h *= fnvPrime
	}
	return h
}

func fnv1a64Bytes(data []byte) uint64 {
	h := fnvOffset
	for _, b := range data {
		h ^= uint64(b)
		h *= fnvPrime
	}
	return h
}

func parseConfig(args []string) (string, string, string, int, int, bool) {
	mode := "verify"
	corpus := os.Getenv("BENCH_FIXTURE")
	maxFiles, maxQ := 50, 25
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	useBenchGen := mode == "bench" && corpus == ""
	var qpath string
	corp := corpus
	if useBenchGen {
		if mode == "bench" {
			maxFiles, maxQ = 2000, 500
		}
	} else {
		if mode == "bench" {
			maxFiles, maxQ = 2000, 500
		}
		corp = filepath.Join("..", "fixtures", "corpus-tiny")
		qpath = filepath.Join("..", "fixtures", "queries-tiny.txt")
		if corpus != "" {
			corp = corpus
		}
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["files"]; ok {
				if f, ok := v.(float64); ok {
					maxFiles = int(f)
				}
			}
			if v, ok := ov["queries"]; ok {
				if f, ok := v.(float64); ok {
					maxQ = int(f)
				}
			}
		}
	}
	return mode, corp, qpath, maxFiles, maxQ, useBenchGen
}

func genCorpusDoc(docID int) string {
	var b strings.Builder
	for j := 0; j < 40; j++ {
		if j > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "term%d", (docID+j)%2000)
	}
	return b.String()
}

func genQuery(qID int) string {
	return fmt.Sprintf("term%d", qID%2000)
}

func tokenize(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func main() {
	mode, corpus, qpath, maxFiles, maxQ, useBenchGen := parseConfig(os.Args[1:])
	index := map[string]int{}
	fileCount := 0
	if useBenchGen {
		for docID := 0; docID < maxFiles; docID++ {
			for _, tok := range tokenize(genCorpusDoc(docID)) {
				index[tok]++
			}
		}
		fileCount = maxFiles
	} else {
		entries, err := os.ReadDir(corpus)
		if err != nil {
			fmt.Fprintf(os.Stderr, "readdir: %v\n", err)
			os.Exit(1)
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		if len(names) > maxFiles {
			names = names[:maxFiles]
		}
		for _, fn := range names {
			path := filepath.Join(corpus, fn)
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			for _, tok := range tokenize(string(data)) {
				index[tok]++
			}
		}
		fileCount = len(names)
	}
	h := fnvOffset
	if useBenchGen {
		for qi := 0; qi < maxQ; qi++ {
			q := strings.ToLower(genQuery(qi))
			score := 0
			for _, t := range strings.Fields(q) {
				score += index[t]
			}
			h = fnv1a64Bytes([]byte(q))
			h = fnv1a64U64(h, uint64(score))
		}
	} else {
		qf, err := os.Open(qpath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open queries: %v\n", err)
			os.Exit(1)
		}
		defer qf.Close()
		sc := bufio.NewScanner(qf)
		for i := 0; sc.Scan() && i < maxQ; i++ {
			q := strings.ToLower(strings.TrimSpace(sc.Text()))
			score := 0
			for _, t := range strings.Fields(q) {
				score += index[t]
			}
			h = fnv1a64Bytes([]byte(q))
			h = fnv1a64U64(h, uint64(score))
		}
	}
	fmt.Printf("RESULT version=%d program=%s mode=%s files=%d queries=%d checksum=%016x\n",
		version, program, mode, fileCount, maxQ, h)
}

var _ = strconv.Itoa