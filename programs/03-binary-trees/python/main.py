#!/usr/bin/env python3
import json
import os
import sys

PROGRAM = "03-binary-trees"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {"verify": {"depth": 12}, "bench": {"depth": 18}}


def fnv1a64_u64(h: int, x: int) -> int:
    h = (h ^ (x & MASK64)) & MASK64
    for shift in range(0, 64, 8):
        b = (x >> shift) & 0xFF
        h = ((h ^ b) * FNV_PRIME) & MASK64
    return h


class Node:
    __slots__ = ("left", "right", "val")

    def __init__(self, val, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def make_tree(depth, val):
    if depth <= 0:
        return None
    return Node(val, make_tree(depth - 1, val * 2 + 1), make_tree(depth - 1, val * 2 + 2))


def walk(node, h):
    if node is None:
        return h, 0
    h = fnv1a64_u64(h, node.val)
    n = 1
    h, l = walk(node.left, h)
    n += l
    h, r = walk(node.right, h)
    n += r
    return h, n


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
    depth = int(cfg["depth"])
    root = make_tree(depth, 0)
    h, nodes = walk(root, FNV_OFFSET)
    csum = f"{h:016x}"
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} "
        f"depth={depth} nodes={nodes} checksum={csum}"
    )


if __name__ == "__main__":
    main()