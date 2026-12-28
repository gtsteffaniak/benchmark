#include "fnv.hpp"
uint64_t fnv_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) {
        uint64_t b = (x >> shift) & 0xff;
        h ^= b;
        h *= FNV_PRIME;
    }
    return h;
}
uint64_t fnv_bytes(const uint8_t *data, size_t n) {
    uint64_t h = FNV_OFFSET;
    for (size_t i = 0; i < n; i++) {
        h ^= data[i];
        h *= FNV_PRIME;
    }
    return h;
}
