#!/usr/bin/env python3
import json, os, sys, zlib
PROGRAM = "17-lz77-compress"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"max_bytes": 524288}, "bench": {"max_bytes": 20971520}}
HERE = os.path.dirname(os.path.abspath(__file__))
FIX_VERIFY = os.path.join(HERE, "..", "fixtures", "payload-tiny.bin")

def gen_payload(n: int) -> bytes:
    v = 0x11
    out = bytearray()
    for _ in range(n):
        out.append(v)
        v = (v + 131) & 0xFF
    return bytes(out)

def fnv1a64_u64(h, x):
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

WINDOW = 4096
LOOK = 16

def compress(data: bytes) -> bytes:
    out = bytearray()
    i = 0
    while i < len(data):
        best_len = 0
        best_dist = 0
        start = max(0, i - WINDOW)
        for j in range(start, i):
            length = 0
            while length < LOOK and i + length < len(data) and data[j + length] == data[i + length]:
                length += 1
            if length > best_len:
                best_len = length
                best_dist = i - j
        if best_len >= 3:
            out.extend(bytes([(best_dist >> 8) & 0xFF, best_dist & 0xFF, best_len]))
            i += best_len
        else:
            out.append(0)
            out.append(data[i])
            i += 1
    return bytes(out)

def decompress(comp: bytes, orig_len: int) -> bytes:
    out = bytearray()
    i = 0
    while i < len(comp) and len(out) < orig_len:
        if comp[i] == 0:
            out.append(comp[i + 1]); i += 2
        else:
            dist = (comp[i] << 8) | comp[i + 1]
            ln = comp[i + 2]
            i += 3
            pos = len(out) - dist
            for _ in range(ln):
                out.append(out[pos])
                pos += 1
    return bytes(out)

def main():
    mode, fixture, cfg = parse_config(sys.argv[1:])
    maxb = int(cfg["max_bytes"])
    if mode == "bench" and not fixture:
        data = gen_payload(maxb)
    else:
        with open(fixture, "rb") as f:
            data = f.read(maxb)
    comp = compress(data)
    back = decompress(comp, len(data))
    if back != data:
        raise SystemExit(2)
    crc = zlib.crc32(data) & 0xFFFFFFFF
    ratio = int((len(comp) * 1_000_000) // max(1, len(data)))
    h = FNV_OFFSET
    h = fnv1a64_u64(h, len(data))
    h = fnv1a64_u64(h, len(comp))
    h = fnv1a64_u64(h, crc)
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} bytes={len(data)} ratio_ppm={ratio} crc32={crc:08x} checksum={csum}")

if __name__ == "__main__":
    main()
