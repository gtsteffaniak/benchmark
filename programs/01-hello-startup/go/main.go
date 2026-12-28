package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const program = "01-hello-startup"
const version = 1

const fnvOffset = uint64(0xcbf29ce484222325)
const fnvPrime = uint64(0x100000001b3)

func fnv1a64(data []byte) uint64 {
	h := fnvOffset
	for _, b := range data {
		h ^= uint64(b)
		h *= fnvPrime
	}
	return h
}

func parseConfig(args []string) (string, string) {
	mode := "verify"
	if v := os.Getenv("BENCH_WORKLOAD"); v != "" {
		_ = v
	}
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	greeting := "benchmark-hello-v1"
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if g, ok := ov["greeting"].(string); ok {
				greeting = g
			}
		}
	}
	return mode, greeting
}

func main() {
	mode, line := parseConfig(os.Args[1:])
	fmt.Println(line)
	csum := fmt.Sprintf("%016x", fnv1a64([]byte(line)))
	fmt.Printf("RESULT version=%d program=%s mode=%s lines=1 checksum=%s\n", version, program, mode, csum)
}
