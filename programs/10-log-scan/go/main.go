package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

const program = "10-log-scan"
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

func parseConfig(args []string) (string, string, int, int, bool) {
	mode := "verify"
	fixture := os.Getenv("BENCH_FIXTURE")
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
	lines, topk := 5000, 10
	if mode == "bench" {
		lines = 200000
	}
	useBenchGen := mode == "bench" && fixture == ""
	if fixture == "" && mode == "verify" {
		fixture = filepath.Join("..", "fixtures", "access-tiny.log")
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["lines"]; ok {
				switch t := v.(type) {
				case float64:
					lines = int(t)
				case json.Number:
					lines, _ = strconv.Atoi(t.String())
				}
			}
			if v, ok := ov["topk"]; ok {
				switch t := v.(type) {
				case float64:
					topk = int(t)
				case json.Number:
					topk, _ = strconv.Atoi(t.String())
				}
			}
		}
	}
	return mode, fixture, lines, topk, useBenchGen
}

var methods = []string{"GET", "POST", "PUT", "DELETE"}

func genLogLine(i int) string {
	r := i % 20
	v := r
	if r == 17 {
		v = 0
	} else if r > 17 {
		v = r - 17
	}
	status := 200
	if i%17 == 0 {
		status = 404
	}
	return fmt.Sprintf("2024-06-01T12:00:%02dZ %s /api/v%d/item/%d %d %d %d",
		i%60, methods[i%4], v, r, status, 1024+(i%200), (11+37*i)%500)
}

func processLogLine(parts []string, lats *[]int, counts *map[string]int, status200 *int) {
	if len(parts) < 6 {
		return
	}
	path := parts[2]
	status, _ := strconv.Atoi(parts[3])
	lat, _ := strconv.Atoi(parts[5])
	*lats = append(*lats, lat)
	if status == 200 {
		*status200++
	}
	(*counts)[path]++
}

func p95NearestRank(samples []int) int {
	if len(samples) == 0 {
		return 0
	}
	s := append([]int(nil), samples...)
	sort.Ints(s)
	n := len(s)
	k := max(1, (95*n+99)/100)
	return s[k-1]
}

func main() {
	mode, fixture, limit, topk, useBenchGen := parseConfig(os.Args[1:])
	var lats []int
	counts := map[string]int{}
	status200 := 0
	if useBenchGen {
		for i := 0; i < limit; i++ {
			processLogLine(splitFields(genLogLine(i)), &lats, &counts, &status200)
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
			processLogLine(splitFields(sc.Text()), &lats, &counts, &status200)
		}
	}
	type kv struct {
		k string
		v int
	}
	top := make([]kv, 0, len(counts))
	for k, v := range counts {
		top = append(top, kv{k, v})
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].v != top[j].v {
			return top[i].v > top[j].v
		}
		return top[i].k < top[j].k
	})
	if len(top) > topk {
		top = top[:topk]
	}
	p95 := p95NearestRank(lats)
	h := fnvOffset
	h = fnv1a64U64(h, uint64(len(lats)))
	h = fnv1a64U64(h, uint64(status200))
	h = fnv1a64U64(h, uint64(p95))
	for _, e := range top {
		h = fnv1a64Bytes([]byte(e.k))
		h = fnv1a64U64(h, uint64(e.v))
	}
	fmt.Printf("RESULT version=%d program=%s mode=%s lines=%d status200=%d p95_ms=%d checksum=%016x\n",
		version, program, mode, len(lats), status200, p95, h)
}

func splitFields(s string) []string {
	return splitWS(trimSpace(s))
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 {
		c := s[len(s)-1]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			s = s[:len(s)-1]
		} else {
			break
		}
	}
	return s
}

func splitWS(s string) []string {
	var out []string
	for len(s) > 0 {
		i := 0
		for i < len(s) && s[i] != ' ' && s[i] != '\t' {
			i++
		}
		if i > 0 {
			out = append(out, s[:i])
		}
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		s = s[i:]
	}
	return out
}