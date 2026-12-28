package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const program = "06-matrix-mul"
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
	size := 64
	if mode == "bench" {
		size = 600
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["size"]; ok {
				switch t := v.(type) {
				case float64:
					size = int(t)
				case json.Number:
					size, _ = strconv.Atoi(t.String())
				}
			}
		}
	}
	return mode, size
}

func gen(n, seed int) [][]int {
	a := make([][]int, n)
	for i := range a {
		a[i] = make([]int, n)
		for j := range a[i] {
			a[i][j] = (i*seed + j) % 9973
		}
	}
	return a
}

func mul(a, b [][]int, n int) [][]int {
	c := make([][]int, n)
	for i := range c {
		c[i] = make([]int, n)
		for k := 0; k < n; k++ {
			aik := a[i][k]
			if aik == 0 {
				continue
			}
			for j := 0; j < n; j++ {
				c[i][j] += aik * b[k][j]
			}
		}
	}
	return c
}

func main() {
	mode, n := parseConfig(os.Args[1:])
	a := gen(n, 3)
	b := gen(n, 7)
	c := mul(a, b, n)
	h := fnvOffset
	sum := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			v := c[i][j]
			sum += v
			if (i+j)%11 == 0 {
				h = fnv1a64U64(h, uint64(uint(v)))
			}
		}
	}
	h = fnv1a64U64(h, uint64(uint(sum)))
	fmt.Printf("RESULT version=%d program=%s mode=%s size=%d checksum=%016x\n",
		version, program, mode, n, h)
}