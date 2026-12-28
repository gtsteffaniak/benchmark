package main

import (
	"container/heap"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const program = "07-graph-dijkstra"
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

type item struct {
	d, u int
}
type pq []item

func (p pq) Len() int            { return len(p) }
func (p pq) Less(i, j int) bool  { return p[i].d < p[j].d }
func (p pq) Swap(i, j int)       { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(x any)         { *p = append(*p, x.(item)) }
func (p *pq) Pop() any           { o := *p; n := len(o); v := o[n-1]; *p = o[:n-1]; return v }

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
	nodes := 2000
	if mode == "bench" {
		nodes = 100000
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["nodes"]; ok {
				switch t := v.(type) {
				case float64:
					nodes = int(t)
				case json.Number:
					nodes, _ = strconv.Atoi(t.String())
				}
			}
		}
	}
	return mode, nodes
}

func lcg(state *uint64) uint64 {
	*state = (*state)*6364136223846793005 + 1442695040888963407
	return *state
}

func buildGraph(nodes int) ([][][2]int, int) {
	adj := make([][][2]int, nodes)
	state := uint64(nodes)
	edges := 0
	for u := 0; u < nodes; u++ {
		k := 3 + int(lcg(&state)%4)
		for i := 0; i < k; i++ {
			v := (u + 1 + int(lcg(&state)%uint64(nodes-1))) % nodes
			w := 1 + int(lcg(&state)%1000)
			adj[u] = append(adj[u], [2]int{v, w})
			edges++
		}
	}
	return adj, edges
}

func dijkstra(adj [][][2]int, src int) []int {
	n := len(adj)
	const inf = int(1e18)
	dist := make([]int, n)
	for i := range dist {
		dist[i] = inf
	}
	dist[src] = 0
	h := &pq{{0, src}}
	heap.Init(h)
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		d, u := it.d, it.u
		if d != dist[u] {
			continue
		}
		for _, e := range adj[u] {
			v, w := e[0], e[1]
			nd := d + w
			if nd < dist[v] {
				dist[v] = nd
				heap.Push(h, item{nd, v})
			}
		}
	}
	return dist
}

func main() {
	mode, nodes := parseConfig(os.Args[1:])
	adj, edges := buildGraph(nodes)
	dist := dijkstra(adj, 0)
	reach := 0
	h := fnvOffset
	const inf = int(1e18)
	for i, d := range dist {
		if d < inf {
			reach++
			h = fnv1a64U64(h, uint64(uint(i))<<32|uint64(uint(d)))
		}
	}
	fmt.Printf("RESULT version=%d program=%s mode=%s nodes=%d edges=%d reachable=%d checksum=%016x\n",
		version, program, mode, nodes, edges, reach, h)
}