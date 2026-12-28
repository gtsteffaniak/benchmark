import threading
import zlib

from finale.fnv import u64


class Lru:
    def __init__(self, cap: int):
        self.cap = cap
        self.order = []
        self.data = {}

    def put(self, k, v) -> None:
        if k not in self.data:
            self.order.append(k)
        self.data[k] = v
        while len(self.order) > self.cap:
            deleted = self.order.pop(0)
            self.data.pop(deleted, None)

    def sum(self) -> int:
        return sum(self.data.values())


def _compress_lz(data: bytes) -> bytes:
    if len(data) < 4:
        return data
    n = len(data)
    out = bytearray([(n >> 24) & 0xFF, (n >> 16) & 0xFF, (n >> 8) & 0xFF, n & 0xFF])
    i = 0
    while i < n:
        best_off = 0
        best_len = 0
        off = 1
        while off <= 255 and i - off >= 0:
            ln = 0
            while i + ln < n and data[i - off + ln] == data[i + ln] and ln < 255:
                ln += 1
            if ln > best_len:
                best_len = ln
                best_off = off
            off += 1
        if best_len >= 3:
            out.extend((0, best_off, best_len))
            i += best_len
        else:
            out.append(data[i])
            i += 1
    return bytes(out)


class Engine:
    def __init__(self):
        self._mu = threading.Lock()
        self.wal = b""
        self.keys = {}
        self._stats = 0

    def replay(self, seed: bytes) -> None:
        with self._mu:
            self.wal = _compress_lz(seed)
            self._stats = zlib.crc32(self.wal) & 0xFFFFFFFF

    def record(self, job: int, hash_: int) -> None:
        with self._mu:
            self.keys[job] = hash_
            self._stats = u64(self._stats, hash_)

    def stats(self) -> int:
        with self._mu:
            return self._stats
