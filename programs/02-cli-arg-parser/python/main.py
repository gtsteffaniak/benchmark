#!/usr/bin/env python3
import json
import os
import sys

PROGRAM = "02-cli-arg-parser"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"vectors": 200}, "bench": {"vectors": 50000}}
HERE = os.path.dirname(os.path.abspath(__file__))
FIX_VERIFY = os.path.join(HERE, "..", "fixtures", "argv-tiny.txt")
FIX_BENCH = os.path.join(HERE, "..", "fixtures", "argv-full.txt")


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


def parse_argv(args):
    flags = 0
    pos = 0
    i = 0
    while i < len(args):
        a = args[i]
        if a == "--verbose":
            flags += 1
            i += 1
        elif a == "-n":
            flags += 2
            i += 2
        elif a.startswith("--mode="):
            i += 1
        elif a.startswith("-"):
            flags += 4
            i += 1
        else:
            pos += 1
            i += 1
    return flags, pos


def main():
    mode, fixture, cfg = parse_config(sys.argv[1:])
    limit = int(cfg["vectors"])
    total_flags = 0
    total_pos = 0
    h = FNV_OFFSET
    with open(fixture, "r", encoding="utf-8") as f:
        for i, line in enumerate(f):
            if i >= limit:
                break
            obj = json.loads(line)
            args = obj["argv"]
            fl, po = parse_argv(args)
            total_flags += fl
            total_pos += po
            h = fnv1a64_u64(h, fl)
            h = fnv1a64_u64(h, po)
    csum = f"{h:016x}"
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} "
        f"vectors={limit} flags={total_flags} positionals={total_pos} checksum={csum}"
    )


if __name__ == "__main__":
    main()