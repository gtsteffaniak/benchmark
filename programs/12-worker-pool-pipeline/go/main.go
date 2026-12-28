package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
)

const program = "12-worker-pool-pipeline"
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

func parseConfig(args []string) (string, int, int, int) {
	mode := "verify"
	items, workers, qsize := 10000, 4, 64
	if mode == "bench" {
		items = 200000
	}
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	if mode == "bench" {
		items = 200000
	} else {
		items = 10000
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["items"]; ok {
				if f, ok := v.(float64); ok {
					items = int(f)
				}
			}
			if v, ok := ov["workers"]; ok {
				if f, ok := v.(float64); ok {
					workers = int(f)
				}
			}
			if v, ok := ov["queue"]; ok {
				if f, ok := v.(float64); ok {
					qsize = int(f)
				}
			}
		}
	}
	return mode, items, workers, qsize
}

func work(x int) int {
	v := x
	v = ((v * 1103515245) + 12345) & 0x7fffffff
	v ^= v >> 16
	return v
}

func main() {
	mode, n, workersN, qsize := parseConfig(os.Args[1:])
	type job struct {
		idx, val int
	}
	jobs := make(chan job, qsize)
	out := make([]int, n)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := 0; w < workersN; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				r := work(item.val)
				mu.Lock()
				out[item.idx] = r
				mu.Unlock()
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- job{i, i*31 + 7}
	}
	close(jobs)
	wg.Wait()
	for i := 0; i < n; i++ {
		if out[i] != work(i*31+7) {
			os.Exit(2)
		}
	}
	h := fnvOffset
	for i := 0; i < n; i++ {
		h = fnv1a64U64(h, uint64(out[i]))
	}
	fmt.Printf("RESULT version=%d program=%s mode=%s items=%d workers=%d checksum=%016x\n",
		version, program, mode, n, workersN, h)
}

var _ = strconv.Itoa