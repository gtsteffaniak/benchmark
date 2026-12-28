#!/usr/bin/env python3
import csv
import json
import os
import sys

PROGRAM = "09-csv-aggregation"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
HERE = os.path.dirname(os.path.abspath(__file__))
FIX_VERIFY = os.path.join(HERE, "..", "fixtures", "data-tiny.csv")
FIX_BENCH = os.path.join(HERE, "..", "fixtures", "data-full.csv")


def fnv1a64_u64(h: int, x: int) -> int:
    h = (h ^ (x & MASK64)) & MASK64
    for shift in range(0, 64, 8):
        b = (x >> shift) & 0xFF
        h = ((h ^ b) * FNV_PRIME) & MASK64
    return h


def fnv1a64_str(h: int, s: str) -> int:
    for b in s.encode("utf-8"):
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


def main():
    mode, fixture = parse_config(sys.argv[1:])
    sums = {}
    counts = {}
    rows = 0
    with open(fixture, "r", encoding="utf-8", newline="") as f:
        reader = csv.DictReader(f)
        for row in reader:
            rows += 1
            cat = row["category"]
            val = int(row["value"])
            sums[cat] = sums.get(cat, 0) + val
            counts[cat] = counts.get(cat, 0) + 1
    h = FNV_OFFSET
    groups = 0
    for cat in sorted(sums.keys()):
        groups += 1
        h = fnv1a64_str(h, cat)
        h = fnv1a64_u64(h, sums[cat])
        h = fnv1a64_u64(h, counts[cat])
    csum = f"{h:016x}"
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} "
        f"rows={rows} groups={groups} checksum={csum}"
    )


if __name__ == "__main__":
    main()