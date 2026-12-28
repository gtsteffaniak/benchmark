package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"
)

const program = "13-concurrent-http-server"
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

var resp = []byte("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok")

func parseConfig(args []string) (string, int, int) {
	mode := "verify"
	clients, requests := 8, 200
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	if mode == "bench" {
		clients, requests = 32, 4000
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["clients"]; ok {
				if f, ok := v.(float64); ok {
					clients = int(f)
				}
			}
			if v, ok := ov["requests"]; ok {
				if f, ok := v.(float64); ok {
					requests = int(f)
				}
			}
		}
	}
	return mode, clients, requests
}

func handleConn(c net.Conn) {
	defer c.Close()
	buf := make([]byte, 4096)
	_, _ = c.Read(buf)
	_, _ = c.Write(resp)
}

func clientTask(addr string, count int) (int, uint64) {
	h := fnvOffset
	ok := 0
	for i := 0; i < count; i++ {
		s, err := net.DialTimeout("tcp", addr, 5*time.Second)
		if err != nil {
			continue
		}
		_, _ = s.Write([]byte("GET /bench HTTP/1.1\r\nHost: localhost\r\n\r\n"))
		data := make([]byte, 256)
		n, _ := s.Read(data)
		s.Close()
		data = data[:n]
		if bytesContains(data, []byte("ok")) {
			ok++
		}
		h = fnv1a64Bytes(data)
	}
	return ok, h
}

func bytesContains(b, sub []byte) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i+len(sub) <= len(b); i++ {
		match := true
		for j := range sub {
			if b[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func main() {
	mode, clients, requests := parseConfig(os.Args[1:])
	per := requests / clients
	extra := requests % clients
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintf(os.Stderr, "listen: %v\n", err)
		os.Exit(1)
	}
	addr := ln.Addr().String()
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			_ = ln.(*net.TCPListener).SetDeadline(time.Now().Add(500 * time.Millisecond))
			c, err := ln.Accept()
			if err != nil {
				continue
			}
			go handleConn(c)
		}
	}()
	type res struct{ ok int; hh uint64 }
	results := make([]res, clients)
	var wg sync.WaitGroup
	for i := 0; i < clients; i++ {
		nreq := per
		if i < extra {
			nreq++
		}
		wg.Add(1)
		go func(i, nreq int) {
			defer wg.Done()
			ok, hh := clientTask(addr, nreq)
			results[i] = res{ok, hh}
		}(i, nreq)
	}
	wg.Wait()
	close(stop)
	ln.Close()
	totalOK := 0
	h := fnvOffset
	for _, r := range results {
		totalOK += r.ok
		h = fnv1a64U64(h, uint64(r.ok))
		h ^= r.hh
	}
	fmt.Printf("RESULT version=%d program=%s mode=%s clients=%d requests=%d ok=%d checksum=%016x\n",
		version, program, mode, clients, requests, totalOK, h)
}

var _ = io.Discard