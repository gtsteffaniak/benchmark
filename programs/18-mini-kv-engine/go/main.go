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

const program = "18-mini-kv-engine"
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

func parseConfig(args []string) (string, string, int, bool) {
	mode := "verify"
	fixture := os.Getenv("BENCH_FIXTURE")
	limit := 10000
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
	if mode == "bench" {
		limit = 500000
	}
	useBenchGen := mode == "bench" && fixture == ""
	if fixture == "" && mode == "verify" {
		fixture = filepath.Join("..", "fixtures", "wal-tiny.txt")
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["ops"]; ok {
				if f, ok := v.(float64); ok {
					limit = int(f)
				}
			}
		}
	}
	return mode, fixture, limit, useBenchGen
}

func genWalLine(op int) string {
	switch op % 3 {
	case 0:
		return fmt.Sprintf("PUT key%d %d", op, op)
	case 1:
		return fmt.Sprintf("GET key%d", op)
	default:
		return fmt.Sprintf("DEL key%d", op)
	}
}

func splitFields(s string) []string {
	return strings.Fields(strings.TrimSpace(s))
}

func main() {
	mode, fixture, limit, useBenchGen := parseConfig(os.Args[1:])
	store := map[string]string{}
	h := fnvOffset
	apply := func(line string) {
		parts := splitFields(line)
		if len(parts) == 0 {
			return
		}
		switch parts[0] {
		case "PUT":
			if len(parts) >= 3 {
				store[parts[1]] = parts[2]
			}
		case "GET":
			if len(parts) >= 2 {
				val := store[parts[1]]
				h = fnv1a64Bytes([]byte(val))
			}
		case "DEL":
			if len(parts) >= 2 {
				delete(store, parts[1])
			}
		}
	}
	if useBenchGen {
		for i := 0; i < limit; i++ {
			apply(genWalLine(i))
		}
	} else {
		f, err := os.Open(fixture)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for i := 0; sc.Scan() && i < limit; i++ {
			apply(sc.Text())
		}
	}
	if len(store) > 1024 {
		keys := make([]string, 0, len(store))
		for k := range store {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys[:len(keys)-512] {
			delete(store, k)
		}
	}
	keys := make([]string, 0, len(store))
	for k := range store {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	order := strings.Join(keys, ",")
	h = fnv1a64Bytes([]byte(order))
	h = fnv1a64U64(h, uint64(len(store)))
	fmt.Printf("RESULT version=%d program=%s mode=%s ops=%d keys=%d checksum=%016x\n",
		version, program, mode, limit, len(store), h)
}

var _ = strconv.Itoa