OFFSET = 0xCBF29CE484222325
PRIME = 0x100000001B3
MASK64 = 0xFFFFFFFFFFFFFFFF


def u64(h: int, x: int) -> int:
    h = (h ^ (x & MASK64)) & MASK64
    for shift in range(0, 64, 8):
        b = (x >> shift) & 0xFF
        h = ((h ^ b) * PRIME) & MASK64
    return h
