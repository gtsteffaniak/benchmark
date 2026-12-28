package main

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
)

const program = "17-lz77-compress"
const version = 1

const fnvOffset uint64 = 0xcbf29ce484222325
const fnvPrime uint64 = 0x100000001b3

const window = 4096
const look = 16

func fnv1a64U64(h, x uint64) uint64 {
	h ^= x & 0xffffffffffffffff
	for shift := 0; shift < 64; shift += 8 {
		b := (x >> shift) & 0xff
		h ^= b
		h *= fnvPrime
	}
	return h
}

func parseConfig(args []string) (string, string, int, bool) {
	mode := "verify"
	fixture := os.Getenv("BENCH_FIXTURE")
	maxb := 524288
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
		maxb = 20971520
	}
	useBenchGen := mode == "bench" && fixture == ""
	if fixture == "" && mode == "verify" {
		fixture = filepath.Join("..", "fixtures", "payload-tiny.bin")
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["max_bytes"]; ok {
				if f, ok := v.(float64); ok {
					maxb = int(f)
				}
			}
		}
	}
	return mode, fixture, maxb, useBenchGen
}

func genPayload(n int) []byte {
	v := byte(0x11)
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = v
		v = byte((int(v) + 131) & 0xff)
	}
	return out
}

func compress(data []byte) []byte {
	out := make([]byte, 0, len(data))
	i := 0
	for i < len(data) {
		bestLen := 0
		bestDist := 0
		start := i - window
		if start < 0 {
			start = 0
		}
		for j := start; j < i; j++ {
			length := 0
			for length < look && i+length < len(data) && data[j+length] == data[i+length] {
				length++
			}
			if length > bestLen {
				bestLen = length
				bestDist = i - j
			}
		}
		if bestLen >= 3 {
			out = append(out, byte((bestDist>>8)&0xff), byte(bestDist&0xff), byte(bestLen))
			i += bestLen
		} else {
			out = append(out, 0, data[i])
			i++
		}
	}
	return out
}

func decompress(comp []byte, origLen int) []byte {
	out := make([]byte, 0, origLen)
	i := 0
	for i < len(comp) && len(out) < origLen {
		if comp[i] == 0 {
			out = append(out, comp[i+1])
			i += 2
		} else {
			dist := (int(comp[i]) << 8) | int(comp[i+1])
			ln := int(comp[i+2])
			i += 3
			pos := len(out) - dist
			for k := 0; k < ln; k++ {
				out = append(out, out[pos])
				pos++
			}
		}
	}
	return out
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	mode, fixture, maxb, useBenchGen := parseConfig(os.Args[1:])
	var data []byte
	if useBenchGen {
		data = genPayload(maxb)
	} else {
		f, err := os.Open(fixture)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open: %v\n", err)
			os.Exit(1)
		}
		data = make([]byte, maxb)
		n, _ := f.Read(data)
		data = data[:n]
		f.Close()
	}
	comp := compress(data)
	back := decompress(comp, len(data))
	if !bytesEqual(back, data) {
		os.Exit(2)
	}
	crc := crc32.ChecksumIEEE(data)
	ratio := (len(comp) * 1_000_000) / max(1, len(data))
	h := fnvOffset
	h = fnv1a64U64(h, uint64(len(data)))
	h = fnv1a64U64(h, uint64(len(comp)))
	h = fnv1a64U64(h, uint64(crc))
	fmt.Printf("RESULT version=%d program=%s mode=%s bytes=%d ratio_ppm=%d crc32=%08x checksum=%016x\n",
		version, program, mode, len(data), ratio, crc, h)
}