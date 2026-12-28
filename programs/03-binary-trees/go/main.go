package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const program = "03-binary-trees"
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

type node struct {
	val        int
	left, right *node
}

func makeTree(depth, val int) *node {
	if depth <= 0 {
		return nil
	}
	return &node{val: val, left: makeTree(depth-1, val*2+1), right: makeTree(depth-1, val*2+2)}
}

func walk(n *node, h uint64) (uint64, int) {
	if n == nil {
		return h, 0
	}
	h = fnv1a64U64(h, uint64(n.val))
	hl, nl := walk(n.left, h)
	hr, nr := walk(n.right, hl)
	return hr, 1 + nl + nr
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
	depth := 12
	if mode == "bench" {
		depth = 18
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["depth"]; ok {
				switch t := v.(type) {
				case float64:
					depth = int(t)
				case json.Number:
					depth, _ = strconv.Atoi(t.String())
				}
			}
		}
	}
	return mode, depth
}

func main() {
	mode, depth := parseConfig(os.Args[1:])
	root := makeTree(depth, 0)
	h, nodes := walk(root, fnvOffset)
	fmt.Printf("RESULT version=%d program=%s mode=%s depth=%d nodes=%d checksum=%016x\n",
		version, program, mode, depth, nodes, h)
}