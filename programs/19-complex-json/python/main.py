#!/usr/bin/env python3
import json
import os
import sys
import tempfile

PROGRAM = "19-complex-json"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF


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
    return mode


def fixture_dir(_mode):
    return os.path.join("..", "fixtures")


def doc_name(mode):
    return "doc-bench.json" if mode == "bench" else "doc-verify.json"


def stream_name(mode):
    return "stream-bench.jsonl" if mode == "bench" else "stream-verify.jsonl"


def reverse_runes(s: str) -> str:
    return s[::-1]


def score_milli(score: float) -> int:
    if score >= 0:
        return int(score * 10000 + 0.5)
    return int(score * 10000 - 0.5)


def parse_record(m):
    if not isinstance(m, dict):
        return None
    rid = m.get("id")
    if not isinstance(rid, str):
        return None
    cat = m.get("category")
    if not isinstance(cat, str):
        return None
    act = m.get("active")
    if not isinstance(act, bool):
        return None
    val = m.get("value")
    if isinstance(val, bool):
        return None
    if isinstance(val, int):
        value = val
    elif isinstance(val, float):
        value = int(val)
    else:
        return None
    tags = []
    if "tags" in m and isinstance(m["tags"], list):
        for t in m["tags"]:
            if isinstance(t, str):
                tags.append(t)
        tags.sort()
    if "meta" in m:
        if not isinstance(m["meta"], dict):
            return None
    score = m.get("score")
    if not isinstance(score, float):
        return None
    return {
        "id": rid,
        "category": cat,
        "active": act,
        "value": value,
        "tags": tags,
        "score": score,
    }


def load_doc(path):
    with open(path, "r", encoding="utf-8") as f:
        root = json.load(f)
    if not isinstance(root, dict):
        raise ValueError("missing records")
    recs_any = root.get("records")
    if not isinstance(recs_any, list):
        raise ValueError("missing records")
    out = []
    for item in recs_any:
        r = parse_record(item)
        if r:
            out.append(r)
    return out


def load_jsonl(path):
    out = []
    with open(path, "r", encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            m = json.loads(line)
            r = parse_record(m)
            if r:
                out.append(r)
    return out


def escape_str(s: str) -> str:
    b = ['"']
    for c in s:
        o = ord(c)
        if c == '"':
            b.append('\\"')
        elif c == "\\":
            b.append("\\\\")
        elif c == "\n":
            b.append("\\n")
        elif c == "\r":
            b.append("\\r")
        elif c == "\t":
            b.append("\\t")
        elif o < 0x20:
            b.append(f"\\u{o:04x}")
        else:
            b.append(c)
    b.append('"')
    return "".join(b)


def canon_value(v):
    if v is None:
        return "null"
    if isinstance(v, bool):
        return "true" if v else "false"
    if isinstance(v, int):
        return str(v)
    if isinstance(v, str):
        return escape_str(v)
    if isinstance(v, list):
        return "[" + ",".join(canon_value(x) for x in v) + "]"
    if isinstance(v, dict):
        keys = sorted(v.keys())
        parts = [escape_str(k) + ":" + canon_value(v[k]) for k in keys]
        return "{" + ",".join(parts) + "}"
    return "null"


def build_output(records):
    records.sort(key=lambda r: r["id"])
    active = [r for r in records if r["active"]]
    groups = {}
    for r in active:
        g = groups.get(r["category"])
        if g is None:
            g = {
                "category": r["category"],
                "count": 0,
                "sum_value": 0,
                "sum_milli": 0,
                "tags": [],
            }
            groups[r["category"]] = g
        g["count"] += 1
        g["sum_value"] += r["value"] + 1
        g["sum_milli"] += score_milli(r["score"])
        tag_set = set(g["tags"])
        for t in r["tags"]:
            tag_set.add(t)
        g["tags"] = sorted(tag_set)
    cats = sorted(groups.keys())
    group_arr = []
    for c in cats:
        g = groups[c]
        group_arr.append(
            {
                "category": g["category"],
                "count": g["count"],
                "sum_milli": g["sum_milli"],
                "sum_value": g["sum_value"],
                "tags": g["tags"],
            }
        )
    root = {"docs": len(records), "groups": group_arr, "active": len(active)}
    for r in active:
        _ = reverse_runes(r["id"])
    return canon_value(root), len(cats)


def main():
    mode = parse_config(sys.argv[1:])
    base = fixture_dir(mode)
    doc_path = os.path.join(base, doc_name(mode))
    stream_path = os.path.join(base, stream_name(mode))
    try:
        recs = load_doc(doc_path)
    except OSError as e:
        print(f"doc: {e}", file=sys.stderr)
        sys.exit(1)
    try:
        extra = load_jsonl(stream_path)
    except OSError as e:
        print(f"jsonl: {e}", file=sys.stderr)
        sys.exit(1)
    recs.extend(extra)
    encoded, group_count = build_output(recs)
    out_path = os.path.join(tempfile.gettempdir(), "complex-json-out.json")
    with open(out_path, "w", encoding="utf-8") as f:
        f.write(encoded)
    with open(out_path, "r", encoding="utf-8") as f:
        round_trip = f.read()
    rt = 1 if round_trip == encoded else 0
    h = fnv1a64_bytes(encoded.encode("utf-8"))
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} "
        f"docs={len(recs)} groups={group_count} roundtrip={rt} checksum={h:016x}"
    )


if __name__ == "__main__":
    main()