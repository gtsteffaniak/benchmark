package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

const program = "09-csv-aggregation"
const version = 1

const fnvOffset uint64 = 0xcbf29ce484222325
const fnvPrime uint64 = 0x100000001b3

func fnv1a64U64(h, x uint64) uint64 {
	h ^= x
	for shift := 0; shift < 64; shift += 8 {
		b := byte((x >> shift) & 0xff)
		h ^= uint64(b)
		h *= fnvPrime
	}
	return h
}

func fnv1a64Str(h uint64, s string) uint64 {
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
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
			fixture = filepath.Join("..", "fixtures", "data-tiny.csv")
		} else {
			fixture = filepath.Join("..", "fixtures", "data-full.csv")
		}
	}
	_ = json.Unmarshal // keep import if workload unused
	return mode, fixture
}

func main() {
	mode, fixture := parseConfig(os.Args[1:])
	f, err := os.Open(fixture)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()
	r := csv.NewReader(f)
	rows, err := r.ReadAll()
	if err != nil {
		os.Exit(1)
	}
	sums := map[string]int{}
	counts := map[string]int{}
	dataRows := 0
	if len(rows) > 0 {
		for _, row := range rows[1:] {
			dataRows++
			cat := row[0]
			val, _ := strconv.Atoi(row[1])
			sums[cat] += val
			counts[cat]++
		}
	}
	keys := make([]string, 0, len(sums))
	for k := range sums {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := fnvOffset
	for _, cat := range keys {
		h = fnv1a64Str(h, cat)
		h = fnv1a64U64(h, uint64(sums[cat]))
		h = fnv1a64U64(h, uint64(counts[cat]))
	}
	fmt.Printf("RESULT version=%d program=%s mode=%s rows=%d groups=%d checksum=%016x\n",
		version, program, mode, dataRows, len(keys), h)
}