#!/usr/bin/env python3
import json, os, sys
from collections import OrderedDict
PROGRAM = "11-lru-cache-sim"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"ops": 50000, "capacity": 256}, "bench": {"ops": 2000000, "capacity": 256}}
HERE = os.path.dirname(os.path.abspath(__file__))
FIX_VERIFY = os.path.join(HERE, "..", "fixtures", "ops-tiny.txt")

def gen_op_line(op: int) -> str:
    if op % 3 == 0:
        return f"PUT k{op} {op}"
    return f"GET k{(op * 7) % 512}"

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

def main():
    mode, fixture, cfg = parse_config(sys.argv[1:])
    cap = int(cfg["capacity"])
    limit = int(cfg["ops"])
    cache = OrderedDict()
    hits = evictions = 0
    h = FNV_OFFSET
    def apply_line(line: str) -> None:
        nonlocal hits, evictions, h
        parts = line.strip().split()
        if not parts:
            return
        if parts[0] == "PUT" and len(parts) >= 3:
            k, v = parts[1], parts[2]
            if k in cache:
                cache.move_to_end(k)
            cache[k] = v
            if len(cache) > cap:
                ev_key, _ = cache.popitem(last=False)
                evictions += 1
                h = fnv1a64_bytes(ev_key.encode())
        elif parts[0] == "GET" and len(parts) >= 2:
            k = parts[1]
            if k in cache:
                hits += 1
                cache.move_to_end(k)
                h = fnv1a64_bytes(cache[k].encode())

    if mode == "bench" and not fixture:
        for i in range(limit):
            apply_line(gen_op_line(i))
    else:
        with open(fixture, "r", encoding="utf-8") as f:
            for i, line in enumerate(f):
                if i >= limit:
                    break
                apply_line(line)
    order = ",".join(cache.keys())
    h = fnv1a64_bytes(order.encode())
    h = fnv1a64_u64(h, hits)
    h = fnv1a64_u64(h, evictions)
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} ops={limit} hits={hits} evictions={evictions} checksum={csum}")

if __name__ == "__main__":
    main()
