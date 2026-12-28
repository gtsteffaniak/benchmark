package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const program = "02-cli-arg-parser"
const version = 1


const fnvOffset uint64 = 0xcbf29ce484222325
const fnvPrime uint64 = 0x100000001b3

func fnv1a64Bytes(h uint64, data []byte) uint64 {
	for _, b := range data {
		h ^= uint64(b)
		h *= fnvPrime
	}
	return h
}

func fnv1a64U64(h, x uint64) uint64 {
	h ^= x
	for shift := 0; shift < 64; shift += 8 {
		b := byte((x >> shift) & 0xff)
		h ^= uint64(b)
		h *= fnvPrime
	}
	return h
}


func parseConfig(args []string) (mode, fixture string, limit int) {
	mode = "verify"
	fixture = os.Getenv("BENCH_FIXTURE")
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
	limit = 200
	if mode == "bench" {
		limit = 50000
	}
	if fixture == "" {
		if mode == "verify" {
			fixture = filepath.Join("..", "fixtures", "argv-tiny.txt")
		} else {
			fixture = filepath.Join("..", "fixtures", "argv-full.txt")
		}
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["vectors"]; ok {
				switch t := v.(type) {
				case float64:
					limit = int(t)
				case json.Number:
					limit, _ = strconv.Atoi(t.String())
				}
			}
		}
	}
	return
}

func parseArgv(args []string) (flags, pos int) {
	for i := 0; i < len(args); {
		a := args[i]
		switch {
		case a == "--verbose":
			flags++
			i++
		case a == "-n":
			flags += 2
			i += 2
		case len(a) > 7 && a[:7] == "--mode=":
			i++
		case len(a) > 0 && a[0] == '-':
			flags += 4
			i++
		default:
			pos++
			i++
		}
	}
	return
}

func main() {
	mode, fixture, limit := parseConfig(os.Args[1:])
	f, err := os.Open(fixture)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open fixture: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()
	h := fnvOffset
	totalFlags, totalPos := 0, 0
	sc := bufio.NewScanner(f)
	for i := 0; sc.Scan() && i < limit; i++ {
		var obj struct{ Argv []string `json:"argv"` }
		if err := json.Unmarshal(sc.Bytes(), &obj); err != nil {
			continue
		}
		fl, po := parseArgv(obj.Argv)
		totalFlags += fl
		totalPos += po
		h = fnv1a64U64(h, uint64(fl))
		h = fnv1a64U64(h, uint64(po))
	}
	csum := fmt.Sprintf("%016x", h)
	fmt.Printf("RESULT version=%d program=%s mode=%s vectors=%d flags=%d positionals=%d checksum=%s\n",
		version, program, mode, limit, totalFlags, totalPos, csum)
}
