#!/usr/bin/env python3
import json, os, sys, threading
from collections import deque
PROGRAM = "15-atomic-ring-contention"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"transfers": 100000, "producers": 2, "consumers": 2, "capacity": 1024},
            "bench": {"transfers": 5000000, "producers": 4, "consumers": 4, "capacity": 4096}}

def fnv1a64_u64(h, x):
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

def main():
    mode, cfg = parse_config(sys.argv[1:])
    transfers = int(cfg["transfers"])
    producers = int(cfg["producers"])
    consumers = int(cfg["consumers"])
    capacity = int(cfg["capacity"])
    ring = deque()
    lock = threading.Lock()
    done = {"left": transfers}
    collected = []
    collock = threading.Lock()

    def produce(n):
        for i in range(n):
            val = i * 17 + 3
            while True:
                with lock:
                    if len(ring) < capacity:
                        ring.append(val)
                        break
                threading.Event().wait(0.00001)
        with lock:
            if done["left"] == 0:
                pass

    def consume(n):
        got = 0
        while got < n:
            item = None
            with lock:
                if ring:
                    item = ring.popleft()
            if item is None:
                threading.Event().wait(0.00001)
                continue
            got += 1
            with collock:
                collected.append(item)

    per_p = transfers // producers
    per_c = transfers // consumers
    threads = []
    for i in range(producers):
        t = threading.Thread(target=produce, args=(per_p + (1 if i < transfers % producers else 0),))
        t.start(); threads.append(t)
    for i in range(consumers):
        t = threading.Thread(target=consume, args=(per_c + (1 if i < transfers % consumers else 0),))
        t.start(); threads.append(t)
    for t in threads:
        t.join()
    h = FNV_OFFSET
    for item in sorted(collected):
        h = fnv1a64_u64(h, item)
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} transfers={transfers} producers={producers} consumers={consumers} checksum={csum}")

if __name__ == "__main__":
    main()
