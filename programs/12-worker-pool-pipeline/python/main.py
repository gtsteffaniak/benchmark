#!/usr/bin/env python3
import json, os, sys, threading, queue
PROGRAM = "12-worker-pool-pipeline"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"items": 10000, "workers": 4, "queue": 64},
            "bench": {"items": 200000, "workers": 4, "queue": 64}}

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

def work(x):
    v = x
    v = ((v * 1103515245) + 12345) & 0x7FFFFFFF
    v ^= (v >> 16)
    return v

def main():
    mode, cfg = parse_config(sys.argv[1:])
    n = int(cfg["items"])
    workers_n = int(cfg["workers"])
    qsize = int(cfg["queue"])
    q = queue.Queue(maxsize=qsize)
    out = [0] * n
    lock = threading.Lock()

    def worker():
        while True:
            item = q.get()
            if item is None:
                q.task_done()
                break
            idx, val = item
            r = work(val)
            with lock:
                out[idx] = r
            q.task_done()
    threads = []
    for _ in range(workers_n):
        t = threading.Thread(target=worker)
        t.start()
        threads.append(t)
    for i in range(n):
        q.put((i, i * 31 + 7))
    for _ in threads:
        q.put(None)
    q.join()
    for t in threads:
        t.join()
    for i in range(n):
        if out[i] != work(i * 31 + 7):
            raise SystemExit(2)
    h = FNV_OFFSET
    for i in range(n):
        h = fnv1a64_u64(h, out[i])
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} items={n} workers={workers_n} checksum={csum}")

if __name__ == "__main__":
    main()
