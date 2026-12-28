#!/usr/bin/env python3
import json
import math
import os
import sys

PROGRAM = "05-nbody"
VERSION = 1
FNV_OFFSET = 0xCBF29CE484222325
FNV_PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF
DEFAULTS = {
    "verify": {"bodies": 5, "steps": 100000},
    "bench": {"bodies": 5, "steps": 10000000},
}
DT = 0.01
G = 6.67430e-11


def fnv1a64_u64(h: int, x: int) -> int:
    # xor float bits
    import struct

    bits = struct.unpack("<Q", struct.pack("<d", x))[0]
    h = (h ^ bits) & MASK64
    for shift in range(0, 64, 8):
        b = (bits >> shift) & 0xFF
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


def init_bodies(n):
    pos = []
    vel = []
    mass = []
    for i in range(n):
        mass.append(1.0 + i * 0.3)
        pos.append([i * 1.5, i * 0.7, i * -0.2])
        vel.append([0.1 * i, -0.05 * i, 0.02])
    return pos, vel, mass


def energy(pos, vel, mass):
    e = 0.0
    n = len(mass)
    for i in range(n):
        v2 = vel[i][0] ** 2 + vel[i][1] ** 2 + vel[i][2] ** 2
        e += 0.5 * mass[i] * v2
    for i in range(n):
        for j in range(i + 1, n):
            dx = pos[j][0] - pos[i][0]
            dy = pos[j][1] - pos[i][1]
            dz = pos[j][2] - pos[i][2]
            dist = math.sqrt(dx * dx + dy * dy + dz * dz + 1e-9)
            e -= G * mass[i] * mass[j] / dist
    return e


def step(pos, vel, mass):
    n = len(mass)
    ax = [0.0] * n
    ay = [0.0] * n
    az = [0.0] * n
    for i in range(n):
        for j in range(n):
            if i == j:
                continue
            dx = pos[j][0] - pos[i][0]
            dy = pos[j][1] - pos[i][1]
            dz = pos[j][2] - pos[i][2]
            dist2 = dx * dx + dy * dy + dz * dz + 1e-9
            dist = math.sqrt(dist2)
            f = G * mass[j] / (dist2 * dist)
            ax[i] += f * dx
            ay[i] += f * dy
            az[i] += f * dz
    for i in range(n):
        vel[i][0] += ax[i] * DT
        vel[i][1] += ay[i] * DT
        vel[i][2] += az[i] * DT
        pos[i][0] += vel[i][0] * DT
        pos[i][1] += vel[i][1] * DT
        pos[i][2] += vel[i][2] * DT


def main():
    mode, cfg = parse_config(sys.argv[1:])
    bodies = int(cfg["bodies"])
    steps = int(cfg["steps"])
    pos, vel, mass = init_bodies(bodies)
    h = FNV_OFFSET
    for s in range(steps):
        if s % 1000 == 0:
            e = energy(pos, vel, mass)
            h = fnv1a64_u64(h, e)
        step(pos, vel, mass)
    e = energy(pos, vel, mass)
    h = fnv1a64_u64(h, e)
    csum = f"{h:016x}"
    print(
        f"RESULT version={VERSION} program={PROGRAM} mode={mode} "
        f"bodies={bodies} steps={steps} energy_checksum={csum}"
    )


if __name__ == "__main__":
    main()