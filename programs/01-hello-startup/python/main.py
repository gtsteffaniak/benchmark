#!/usr/bin/env python3
import json
import os
import sys

PROGRAM = "01-hello-startup"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"greeting": "benchmark-hello-v1"}, "bench": {"greeting": "benchmark-hello-v1"}}


def fnv1a64(data: bytes) -> int:
    h = FNV_OFFSET
    for b in data:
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


def main():
    mode, cfg = parse_config(sys.argv[1:])
    line = cfg["greeting"]
    print(line)
    csum = f"{fnv1a64(line.encode('utf-8')):016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} lines=1 checksum={csum}")


if __name__ == "__main__":
    main()