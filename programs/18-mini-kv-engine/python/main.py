#!/usr/bin/env python3
import json, os, sys
PROGRAM = "18-mini-kv-engine"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"ops": 10000}, "bench": {"ops": 500000}}
HERE = os.path.dirname(os.path.abspath(__file__))
FIX_VERIFY = os.path.join(HERE, "..", "fixtures", "wal-tiny.txt")

def gen_wal_line(op: int) -> str:
    ph = op % 3
    if ph == 0:
        return f"PUT key{op} {op}"
    if ph == 1:
        return f"GET key{op}"
    return f"DEL key{op}"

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
    limit = int(cfg["ops"])
    store = {}
    h = FNV_OFFSET
    def apply_line(line: str) -> None:
        nonlocal h
        parts = line.strip().split()
        if not parts:
            return
        op = parts[0]
        if op == "PUT" and len(parts) >= 3:
            store[parts[1]] = parts[2]
        elif op == "GET" and len(parts) >= 2:
            val = store.get(parts[1], "")
            h = fnv1a64_bytes(val.encode())
        elif op == "DEL" and len(parts) >= 2:
            store.pop(parts[1], None)

    if mode == "bench" and not fixture:
        for i in range(limit):
            apply_line(gen_wal_line(i))
    else:
        with open(fixture, "r", encoding="utf-8") as f:
            for i, line in enumerate(f):
                if i >= limit:
                    break
                apply_line(line)
    if len(store) > 1024:
        for k in sorted(store.keys())[:-512]:
            store.pop(k, None)
    order = ",".join(sorted(store.keys()))
    h = fnv1a64_bytes(order.encode())
    h = fnv1a64_u64(h, len(store))
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} ops={limit} keys={len(store)} checksum={csum}")

if __name__ == "__main__":
    main()
