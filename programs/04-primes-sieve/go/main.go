package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const program = "04-primes-sieve"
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

func parseConfig(args []string) (string, int) {
	mode := "verify"
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	limit := 1000000
	if mode == "bench" {
		limit = 50000000
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["limit"]; ok {
				switch t := v.(type) {
				case float64:
					limit = int(t)
				case json.Number:
					limit, _ = strconv.Atoi(t.String())
				}
			}
		}
	}
	return mode, limit
}

func sieve(limit int) (int, uint64) {
	if limit < 2 {
		return 0, fnvOffset
	}
	flags := make([]byte, limit)
	for i := range flags {
		flags[i] = 1
	}
	flags[0], flags[1] = 0, 0
	h := fnvOffset
	count := 0
	for i := 2; i < limit; i++ {
		if flags[i] == 0 {
			continue
		}
		count++
		h = fnv1a64U64(h, uint64(i))
		for j := i + i; j < limit; j += i {
			flags[j] = 0
		}
	}
	return count, h
}

func main() {
	mode, limit := parseConfig(os.Args[1:])
	primes, h := sieve(limit)
	fmt.Printf("RESULT version=%d program=%s mode=%s limit=%d primes=%d checksum=%016x\n",
		version, program, mode, limit, primes, h)
}