#!/usr/bin/env python3
import json
import os
import sys

PROGRAM = "04-primes-sieve"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"limit": 1000000}, "bench": {"limit": 50000000}}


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


def sieve(limit):
    if limit < 2:
        return 0, FNV_OFFSET
    flags = bytearray(b"\x01") * limit
    flags[0] = 0
    flags[1] = 0
    h = FNV_OFFSET
    count = 0
    i = 2
    while i < limit:
        if flags[i]:
            count += 1
            h = fnv1a64_u64(h, i)
            step = i
            j = i + step
            while j < limit:
                flags[j] = 0
                j += step
        i += 1
    return count, h


def main():
    mode, cfg = parse_config(sys.argv[1:])
    limit = int(cfg["limit"])
    primes, h = sieve(limit)
    csum = f"{h:016x}"
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} "
        f"limit={limit} primes={primes} checksum={csum}"
    )


if __name__ == "__main__":
    main()