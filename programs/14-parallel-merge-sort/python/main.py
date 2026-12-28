#!/usr/bin/env python3
import json, os, sys, threading
PROGRAM = "14-parallel-merge-sort"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"count": 100000, "workers": 4}, "bench": {"count": 5000000, "workers": 4}}

def fnv1a64_u64(h, x):
    h = (h ^ (x & MASK64)) & MASK64
    for shift in range(0, 64, 8):
        b = (x >> shift) & 0xFF
        h = ((h ^ b) * FNV_PRIME) & MASK64
    return h

def parse_config(argv):
    mode = "verify"
    for a in argv:
        if a.startswith("--mode="):
            mode = a.split("=", 1)[1]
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
    return mode, cfg

def gen(n):
    x = 0xDEADBEEF
    arr = []
    for _ in range(n):
        x = (x * 6364136223846793005 + 1) & MASK64
        arr.append(x)
    return arr

def merge(a, b):
    out = []
    i = j = 0
    while i < len(a) and j < len(b):
        if a[i] <= b[j]:
            out.append(a[i]); i += 1
        else:
            out.append(b[j]); j += 1
    out.extend(a[i:]); out.extend(b[j:])
    return out

def sort_chunk(chunk):
    return sorted(chunk)

def main():
    mode, cfg = parse_config(sys.argv[1:])
    n = int(cfg["count"])
    w = int(cfg["workers"])
    data = gen(n)
    step = (n + w - 1) // w
    chunks = [data[i:min(n, i + step)] for i in range(0, n, step)]
    parts = [None] * len(chunks)
    threads = []
    for i, ch in enumerate(chunks):
        t = threading.Thread(target=lambda i=i, ch=ch: parts.__setitem__(i, sort_chunk(ch)))
        t.start(); threads.append(t)
    for t in threads:
        t.join()
    cur = parts
    while len(cur) > 1:
        nxt = []
        for i in range(0, len(cur), 2):
            if i + 1 < len(cur):
                nxt.append(merge(cur[i], cur[i + 1]))
            else:
                nxt.append(cur[i])
        cur = nxt
    sorted_data = cur[0]
    for i in range(1, len(sorted_data)):
        if sorted_data[i - 1] > sorted_data[i]:
            raise SystemExit(2)
    h = FNV_OFFSET
    for v in sorted_data[::max(1, len(sorted_data) // 1000)]:
        h = fnv1a64_u64(h, v)
    h = fnv1a64_u64(h, len(sorted_data))
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} count={n} workers={w} checksum={csum}")

if __name__ == "__main__":
    main()
