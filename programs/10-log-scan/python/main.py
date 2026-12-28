#!/usr/bin/env python3
import json, os, sys, bisect

PROGRAM = "10-log-scan"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"lines": 5000, "topk": 10}, "bench": {"lines": 200000, "topk": 10}}
HERE = os.path.dirname(os.path.abspath(__file__))
FIX_VERIFY = os.path.join(HERE, "..", "fixtures", "access-tiny.log")
METHODS = ("GET", "POST", "PUT", "DELETE")

def gen_log_line(i: int) -> str:
    r = i % 20
    if r < 17:
        v = r
    elif r == 17:
        v = 0
    else:
        v = r - 17
    item = r
    status = 404 if i % 17 == 0 else 200
    return f"2024-06-01T12:00:{i % 60:02d}Z {METHODS[i % 4]} /api/v{v}/item/{item} {status} {1024 + (i % 200)} {(11 + 37 * i) % 500}"

def fnv1a64_u64(h, x):
    h = (h ^ (x & MASK64)) & MASK64
    for shift in range(0, 64, 8):
        b = (x >> shift) & 0xFF
        h = ((h ^ b) * FNV_PRIME) & MASK64
    return h

def fnv1a64_bytes(data: bytes) -> int:
    h = FNV_OFFSET
    for b in data:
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
    if not fixture and mode == "verify":
        fixture = FIX_VERIFY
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

def p95_nearest_rank(samples):
    if not samples:
        return 0
    s = sorted(samples)
    n = len(s)
    k = max(1, (95 * n + 99) // 100)
    return s[k - 1]

def main():
    mode, fixture, cfg = parse_config(sys.argv[1:])
    limit = int(cfg["lines"])
    topk = int(cfg["topk"])
    lats = []
    counts = {}
    status200 = 0
    if mode == "bench" and not fixture:
        for i in range(limit):
            parts = gen_log_line(i).split()
            path = parts[2]
            status = int(parts[3])
            lat = int(parts[5])
            lats.append(lat)
            if status == 200:
                status200 += 1
            counts[path] = counts.get(path, 0) + 1
    else:
        with open(fixture, "r", encoding="utf-8") as f:
            for i, line in enumerate(f):
                if i >= limit:
                    break
                parts = line.strip().split()
                if len(parts) < 6:
                    continue
                path = parts[2]
                status = int(parts[3])
                lat = int(parts[5])
                lats.append(lat)
                if status == 200:
                    status200 += 1
                counts[path] = counts.get(path, 0) + 1
    top = sorted(counts.items(), key=lambda x: (-x[1], x[0]))[:topk]
    p95 = p95_nearest_rank(lats)
    h = FNV_OFFSET
    h = fnv1a64_u64(h, len(lats))
    h = fnv1a64_u64(h, status200)
    h = fnv1a64_u64(h, p95)
    for path, c in top:
        h = fnv1a64_bytes(path.encode())
        h = fnv1a64_u64(h, c)
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} lines={len(lats)} status200={status200} p95_ms={p95} checksum={csum}")

if __name__ == "__main__":
    main()
