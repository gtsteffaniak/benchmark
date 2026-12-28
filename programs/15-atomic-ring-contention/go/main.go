package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

const program = "15-atomic-ring-contention"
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

func parseConfig(args []string) (string, int, int, int, int) {
	mode := "verify"
	transfers, producers, consumers, capacity := 100000, 2, 2, 1024
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	if mode == "bench" {
		transfers, producers, consumers, capacity = 5000000, 4, 4, 4096
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["transfers"]; ok {
				if f, ok := v.(float64); ok {
					transfers = int(f)
				}
			}
			if v, ok := ov["producers"]; ok {
				if f, ok := v.(float64); ok {
					producers = int(f)
				}
			}
			if v, ok := ov["consumers"]; ok {
				if f, ok := v.(float64); ok {
					consumers = int(f)
				}
			}
			if v, ok := ov["capacity"]; ok {
				if f, ok := v.(float64); ok {
					capacity = int(f)
				}
			}
		}
	}
	return mode, transfers, producers, consumers, capacity
}

type ringBuf struct {
	mu   sync.Mutex
	data []int
	cap  int
}

func (r *ringBuf) tryPush(v int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.data) >= r.cap {
		return false
	}
	r.data = append(r.data, v)
	return true
}

func (r *ringBuf) tryPop() (int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.data) == 0 {
		return 0, false
	}
	v := r.data[0]
	r.data = r.data[1:]
	return v, true
}

func main() {
	mode, transfers, producers, consumers, capacity := parseConfig(os.Args[1:])
	ring := &ringBuf{cap: capacity}
	var collected []int
	var colMu sync.Mutex
	var wg sync.WaitGroup
	produce := func(n int) {
		defer wg.Done()
		for i := 0; i < n; i++ {
			val := i*17 + 3
			for !ring.tryPush(val) {
				time.Sleep(10 * time.Microsecond)
			}
		}
	}
	consume := func(n int) {
		defer wg.Done()
		got := 0
		for got < n {
			item, ok := ring.tryPop()
			if !ok {
				time.Sleep(10 * time.Microsecond)
				continue
			}
			got++
			colMu.Lock()
			collected = append(collected, item)
			colMu.Unlock()
		}
	}
	perP := transfers / producers
	perC := transfers / consumers
	for i := 0; i < producers; i++ {
		n := perP
		if i < transfers%producers {
			n++
		}
		wg.Add(1)
		go produce(n)
	}
	for i := 0; i < consumers; i++ {
		n := perC
		if i < transfers%consumers {
			n++
		}
		wg.Add(1)
		go consume(n)
	}
	wg.Wait()
	sort.Ints(collected)
	h := fnvOffset
	for _, item := range collected {
		h = fnv1a64U64(h, uint64(item))
	}
	fmt.Printf("RESULT version=%d program=%s mode=%s transfers=%d producers=%d consumers=%d checksum=%016x\n",
		version, program, mode, transfers, producers, consumers, h)
}