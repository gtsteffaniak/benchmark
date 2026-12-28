#!/usr/bin/env python3
import json, os, sys
PROGRAM = "16-file-indexer-search"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"files": 50, "queries": 25}, "bench": {"files": 2000, "queries": 500}}
HERE = os.path.dirname(os.path.abspath(__file__))
CORPUS_VERIFY = os.path.join(HERE, "..", "fixtures", "corpus-tiny")
QUERIES_VERIFY = os.path.join(HERE, "..", "fixtures", "queries-tiny.txt")

def gen_corpus_doc(doc_id: int) -> str:
    return " ".join(f"term{(doc_id + j) % 2000}" for j in range(40))

def gen_query(q_id: int) -> str:
    return f"term{q_id % 2000}"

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
    corpus = os.environ.get("BENCH_FIXTURE", "")
    for a in argv:
        if a.startswith("--mode="):
            mode = a.split("=", 1)[1]
    if mode not in ("verify", "bench"):
        mode = "verify"
    if mode == "bench":
        corp, qpath = "", ""
    else:
        corp, qpath = CORPUS_VERIFY, QUERIES_VERIFY
    if corpus:
        corp = corpus
    cfg = dict(DEFAULTS[mode])
    wl = os.environ.get("BENCH_WORKLOAD", "")
    if wl:
        try:
            ov = json.loads(wl)
            if isinstance(ov, dict):
                cfg.update(ov)
        except json.JSONDecodeError:
            pass
    return mode, corp, qpath, cfg

def tokenize(text):
    return text.lower().split()

def main():
    mode, corpus, qpath, cfg = parse_config(sys.argv[1:])
    max_files = int(cfg["files"])
    max_q = int(cfg["queries"])
    index = {}
    if mode == "bench" and not corpus:
        for doc_id in range(max_files):
            for tok in tokenize(gen_corpus_doc(doc_id)):
                index.setdefault(tok, 0)
                index[tok] += 1
        file_count = max_files
        h = FNV_OFFSET
        for qi in range(max_q):
            q = gen_query(qi).lower()
            score = sum(index.get(t, 0) for t in q.split())
            h = fnv1a64_bytes(q.encode())
            h = fnv1a64_u64(h, score)
    else:
        files = sorted(os.listdir(corpus))[:max_files]
        for fn in files:
            path = os.path.join(corpus, fn)
            with open(path, "r", encoding="utf-8") as f:
                for tok in tokenize(f.read()):
                    index.setdefault(tok, 0)
                    index[tok] += 1
        file_count = len(files)
        h = FNV_OFFSET
        with open(qpath, "r", encoding="utf-8") as f:
            for i, line in enumerate(f):
                if i >= max_q:
                    break
                q = line.strip().lower()
                score = sum(index.get(t, 0) for t in q.split())
                h = fnv1a64_bytes(q.encode())
                h = fnv1a64_u64(h, score)
    csum = f"{h:016x}"
    print(f"RESULT version={VERSION} program={PROGRAM} mode={mode} files={file_count} queries={max_q} checksum={csum}")

if __name__ == "__main__":
    main()
