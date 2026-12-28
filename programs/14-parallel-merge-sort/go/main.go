package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
)

const program = "14-parallel-merge-sort"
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

func parseConfig(args []string) (string, int, int) {
	mode := "verify"
	count, workers := 100000, 4
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	if mode == "bench" {
		count = 5000000
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["count"]; ok {
				if f, ok := v.(float64); ok {
					count = int(f)
				}
			}
			if v, ok := ov["workers"]; ok {
				if f, ok := v.(float64); ok {
					workers = int(f)
				}
			}
		}
	}
	return mode, count, workers
}

func gen(n int) []uint64 {
	x := uint64(0xdeadbeef)
	arr := make([]uint64, n)
	for i := 0; i < n; i++ {
		x = x*6364136223846793005 + 1
		arr[i] = x
	}
	return arr
}

func merge(a, b []uint64) []uint64 {
	out := make([]uint64, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out
}

func main() {
	mode, n, w := parseConfig(os.Args[1:])
	data := gen(n)
	step := (n + w - 1) / w
	parts := make([][]uint64, 0)
	for i := 0; i < n; i += step {
		end := i + step
		if end > n {
			end = n
		}
		parts = append(parts, append([]uint64(nil), data[i:end]...))
	}
	var wg sync.WaitGroup
	for pi := range parts {
		wg.Add(1)
		go func(pi int) {
			defer wg.Done()
			sort.Slice(parts[pi], func(a, b int) bool { return parts[pi][a] < parts[pi][b] })
		}(pi)
	}
	wg.Wait()
	cur := parts
	for len(cur) > 1 {
		var nxt [][]uint64
		for i := 0; i < len(cur); i += 2 {
			if i+1 < len(cur) {
				nxt = append(nxt, merge(cur[i], cur[i+1]))
			} else {
				nxt = append(nxt, cur[i])
			}
		}
		cur = nxt
	}
	sortedData := cur[0]
	for i := 1; i < len(sortedData); i++ {
		if sortedData[i-1] > sortedData[i] {
			os.Exit(2)
		}
	}
	h := fnvOffset
	stride := len(sortedData) / 1000
	if stride < 1 {
		stride = 1
	}
	for i := 0; i < len(sortedData); i += stride {
		h = fnv1a64U64(h, sortedData[i])
	}
	h = fnv1a64U64(h, uint64(len(sortedData)))
	fmt.Printf("RESULT version=%d program=%s mode=%s count=%d workers=%d checksum=%016x\n",
		version, program, mode, n, w, h)
}