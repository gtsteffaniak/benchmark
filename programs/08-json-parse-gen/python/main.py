#!/usr/bin/env python3
import json
import os
import sys

PROGRAM = "08-json-parse-gen"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
HERE = os.path.dirname(os.path.abspath(__file__))
FIX_VERIFY = os.path.join(HERE, "..", "fixtures", "doc-tiny.json")
FIX_BENCH = os.path.join(HERE, "..", "fixtures", "doc-full.json")


def fnv1a64(data: bytes) -> int:
    h = FNV_OFFSET
    for b in data:
        h = ((h ^ b) * FNV_PRIME) & MASK64
    return h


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
    if not fixture:
        fixture = FIX_VERIFY if mode == "verify" else FIX_BENCH
    wl = os.environ.get("BENCH_WORKLOAD", "")
    if wl:
        try:
            json.loads(wl)
        except json.JSONDecodeError:
            pass
    return mode, fixture


def transform(v):
    if isinstance(v, dict):
        out = {}
        for k in sorted(v.keys()):
            out[k] = transform(v[k])
        return out
    if isinstance(v, list):
        return [transform(x) for x in v]
    if isinstance(v, bool):
        return v
    if isinstance(v, int):
        return v + 1
    if isinstance(v, float):
        return v
    if isinstance(v, str):
        return v[::-1]
    return v


def count_objects(v):
    if isinstance(v, dict):
        return 1 + sum(count_objects(x) for x in v.values())
    if isinstance(v, list):
        return sum(count_objects(x) for x in v)
    return 0


def main():
    mode, fixture = parse_config(sys.argv[1:])
    with open(fixture, "r", encoding="utf-8") as f:
        data = json.load(f)
    out = transform(data)
    encoded = json.dumps(out, separators=(",", ":"), sort_keys=True).encode("utf-8")
    objs = count_objects(out)
    h = fnv1a64(encoded)
    csum = f"{h:016x}"
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} "
        f"objects={objs} checksum={csum}"
    )


if __name__ == "__main__":
    main()