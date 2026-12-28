package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const program = "11-lru-cache-sim"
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
	capacity, limit := 256, 50000
	if mode == "bench" {
		limit = 2000000
	}
	useBenchGen := mode == "bench" && fixture == ""
	if fixture == "" && mode == "verify" {
		fixture = filepath.Join("..", "fixtures", "ops-tiny.txt")
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["capacity"]; ok {
				if f, ok := v.(float64); ok {
					capacity = int(f)
				}
			}
			if v, ok := ov["ops"]; ok {
				if f, ok := v.(float64); ok {
					limit = int(f)
				}
			}
		}
	}
	return mode, fixture, capacity, limit, useBenchGen
}

func genOpLine(op int) string {
	if op%3 == 0 {
		return fmt.Sprintf("PUT k%d %d", op, op)
	}
	return fmt.Sprintf("GET k%d", (op*7)%512)
}

type lruCache struct {
	cap  int
	keys []string
	m    map[string]string
}

func newLRU(cap int) *lruCache {
	return &lruCache{cap: cap, m: make(map[string]string)}
}

func (c *lruCache) get(k string) (string, bool) {
	v, ok := c.m[k]
	if !ok {
		return "", false
	}
	for i, key := range c.keys {
		if key == k {
			c.keys = append(c.keys[:i], c.keys[i+1:]...)
			break
		}
	}
	c.keys = append(c.keys, k)
	return v, true
}

func (c *lruCache) put(k, v string) (evicted string, didEvict bool) {
	if _, ok := c.m[k]; ok {
		c.m[k] = v
		for i, key := range c.keys {
			if key == k {
				c.keys = append(c.keys[:i], c.keys[i+1:]...)
				break
			}
		}
		c.keys = append(c.keys, k)
		return "", false
	}
	c.m[k] = v
	c.keys = append(c.keys, k)
	if len(c.keys) > c.cap {
		ev := c.keys[0]
		c.keys = c.keys[1:]
		delete(c.m, ev)
		return ev, true
	}
	return "", false
}

func (c *lruCache) order() string {
	return joinComma(c.keys)
}

func joinComma(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	s := ss[0]
	for i := 1; i < len(ss); i++ {
		s += "," + ss[i]
	}
	return s
}

func main() {
	mode, fixture, cap, limit, useBenchGen := parseConfig(os.Args[1:])
	cache := newLRU(cap)
	hits, evictions := 0, 0
	h := fnvOffset
	apply := func(line string) {
		fields := splitFields(line)
		if len(fields) == 0 {
			return
		}
		switch fields[0] {
		case "PUT":
			if len(fields) < 3 {
				return
			}
			if ev, ok := cache.put(fields[1], fields[2]); ok {
				evictions++
				h = fnv1a64Bytes([]byte(ev))
			}
		case "GET":
			if len(fields) < 2 {
				return
			}
			if v, ok := cache.get(fields[1]); ok {
				hits++
				h = fnv1a64Bytes([]byte(v))
			}
		}
	}
	if useBenchGen {
		for i := 0; i < limit; i++ {
			apply(genOpLine(i))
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
			apply(sc.Text())
		}
	}
	order := cache.order()
	h = fnv1a64Bytes([]byte(order))
	h = fnv1a64U64(h, uint64(hits))
	h = fnv1a64U64(h, uint64(evictions))
	fmt.Printf("RESULT version=%d program=%s mode=%s ops=%d hits=%d evictions=%d checksum=%016x\n",
		version, program, mode, limit, hits, evictions, h)
}

func splitFields(s string) []string {
	s = trimSpace(s)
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

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}

var _ = strconv.Itoa