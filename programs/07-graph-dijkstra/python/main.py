#!/usr/bin/env python3
import heapq
import json
import os
import sys

PROGRAM = "07-graph-dijkstra"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"nodes": 2000}, "bench": {"nodes": 100000}}
HERE = os.path.dirname(os.path.abspath(__file__))
FIX_VERIFY = os.path.join(HERE, "..", "fixtures", "graph-tiny.edges")
FIX_BENCH = os.path.join(HERE, "..", "fixtures", "graph-full.edges")


def fnv1a64_u64(h: int, x: int) -> int:
    h = (h ^ (x & MASK64)) & MASK64
    for shift in range(0, 64, 8):
        b = (x >> shift) & 0xFF
        h = ((h ^ b) * FNV_PRIME) & MASK64
    return h


def parse_config(argv):
    mode = "verify"
    fixture = os.environ.get("BENCH_FIXTURE", "")
    for a in argv:
        if a.startswith("--mode="):
            mode = a.split("=", 1)[1]
        elif not a.startswith("-") and not fixture:
            fixture = a
    if mode not in ("verify", "bench"):
        mode = "verify"
    cfg = dict(DEFAULTS[mode])
    wl = os.environ.get("BENCH_WORKLOAD", "")
    if wl:
        try:
            ov = json.loads(wl)
            if isinstance(ov, dict):
                cfg.update(ov)
        except json.JSONDecodeError:
            pass
    return mode, fixture, cfg


def lcg(seed):
    state = seed & MASK64

    def next_int():
        nonlocal state
        state = (state * 6364136223846793005 + 1442695040888963407) & MASK64
        return state

    return next_int


def build_graph(nodes):
    adj = [[] for _ in range(nodes)]
    rnd = lcg(nodes)
    edges = 0
    for u in range(nodes):
        k = 3 + (rnd() % 4)
        for _ in range(k):
            v = (u + 1 + (rnd() % (nodes - 1))) % nodes
            w = 1 + (rnd() % 1000)
            adj[u].append((v, w))
            edges += 1
    return adj, edges


def dijkstra(adj, src):
    n = len(adj)
    dist = [10**18] * n
    dist[src] = 0
    pq = [(0, src)]
    while pq:
        d, u = heapq.heappop(pq)
        if d != dist[u]:
            continue
        for v, w in adj[u]:
            nd = d + w
            if nd < dist[v]:
                dist[v] = nd
                heapq.heappush(pq, (nd, v))
    return dist


def main():
    mode, fixture, cfg = parse_config(sys.argv[1:])
    nodes = int(cfg["nodes"])
    adj, edges = build_graph(nodes)
    dist = dijkstra(adj, 0)
    reachable = sum(1 for d in dist if d < 10**17)
    h = FNV_OFFSET
    for i, d in enumerate(dist):
        if d < 10**17:
            h = fnv1a64_u64(h, (i << 32) ^ d)
    csum = f"{h:016x}"
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} "
        f"nodes={nodes} edges={edges} reachable={reachable} checksum={csum}"
    )


if __name__ == "__main__":
    main()