#pragma once
#include <cstdint>
#include <cstddef>
static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;
uint64_t fnv_u64(uint64_t h, uint64_t x);
uint64_t fnv_bytes(const uint8_t *data, size_t n);
