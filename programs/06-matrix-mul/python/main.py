#!/usr/bin/env python3
import json
import os
import sys

PROGRAM = "06-matrix-mul"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"size": 64}, "bench": {"size": 600}}


def fnv1a64_u64(h: int, x: int) -> int:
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


def gen(n, seed):
    return [[(i * seed + j) % 9973 for j in range(n)] for i in range(n)]


def mul(a, b, n):
    c = [[0] * n for _ in range(n)]
    for i in range(n):
        for k in range(n):
            aik = a[i][k]
            if aik == 0:
                continue
            row = c[i]
            brow = b[k]
            for j in range(n):
                row[j] += aik * brow[j]
    return c


def main():
    mode, cfg = parse_config(sys.argv[1:])
    n = int(cfg["size"])
    a = gen(n, 3)
    b = gen(n, 7)
    c = mul(a, b, n)
    h = FNV_OFFSET
    s = 0
    for i in range(n):
        for j in range(n):
            v = c[i][j]
            s += v
            if (i + j) % 11 == 0:
                h = fnv1a64_u64(h, v & MASK64)
    h = fnv1a64_u64(h, s & MASK64)
    csum = f"{h:016x}"
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} size={n} checksum={csum}"
    )


if __name__ == "__main__":
    main()