#!/usr/bin/env python3
import json, os, sys, socket, threading, time
PROGRAM = "13-concurrent-http-server"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"clients": 8, "requests": 200}, "bench": {"clients": 32, "requests": 4000}}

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

RESP = b"HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok"

def handle(conn):
    try:
        conn.recv(4096)
        conn.sendall(RESP)
    finally:
        conn.close()

def client_task(host, port, count, results, idx):
    h = FNV_OFFSET
    ok = 0
    for i in range(count):
        s = socket.create_connection((host, port), timeout=5)
        s.sendall(b"GET /bench HTTP/1.1\r\nHost: localhost\r\n\r\n")
        data = s.recv(256)
        s.close()
        if b"ok" in data:
            ok += 1
        h = fnv1a64_bytes(data)
    results[idx] = (ok, h)

def main():
    mode, cfg = parse_config(sys.argv[1:])
    clients = int(cfg["clients"])
    requests = int(cfg["requests"])
    per = requests // clients
    extra = requests % clients
    srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    srv.bind(("127.0.0.1", 0))
    srv.listen(128)
    host, port = srv.getsockname()
    stop = threading.Event()

    def accept_loop():
        while not stop.is_set():
            try:
                srv.settimeout(0.5)
                c, _ = srv.accept()
            except socket.timeout:
                continue
            threading.Thread(target=handle, args=(c,), daemon=True).start()

    threading.Thread(target=accept_loop, daemon=True).start()
    results = [None] * clients
    threads = []
    for i in range(clients):
        nreq = per + (1 if i < extra else 0)
        t = threading.Thread(target=client_task, args=(host, port, nreq, results, i))
        t.start()
        threads.append(t)
    for t in threads:
        t.join()
    stop.set()
    srv.close()
    total_ok = sum(r[0] for r in results)
    h = FNV_OFFSET
    for r in results:
        h = fnv1a64_u64(h, r[0])
        h = (h ^ r[1]) & MASK64
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} clients={clients} requests={requests} ok={total_ok} checksum={csum}")

if __name__ == "__main__":
    main()
