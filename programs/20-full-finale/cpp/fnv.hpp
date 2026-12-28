#pragma once
#include <cstdint>
#include <cstddef>
#include <string_view>
static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;
uint64_t fnv_u64(uint64_t h, uint64_t x);
uint64_t fnv_bytes(const uint8_t *data, size_t n);
inline uint64_t fnv_append(uint64_t h, std::string_view s) {
    for (unsigned char b : s) {
        h ^= b;
        h *= FNV_PRIME;
    }
    return h;
}
inline uint64_t fnv_str(std::string_view s) { return fnv_append(FNV_OFFSET, s); }
