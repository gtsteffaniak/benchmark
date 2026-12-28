#include "fnv.hpp"
#include "kernels.hpp"
#include <vector>

uint64_t k04_checksum() {
    constexpr int64_t limit = 1000000;
    uint64_t h = FNV_OFFSET;
    std::vector<char> flags((size_t)limit, 1);
    flags[0] = 0;
    flags[1] = 0;
    for (int64_t i = 2; i < limit; i++) {
        if (!flags[(size_t)i]) continue;
        h = fnv_u64(h, (uint64_t)i);
        for (int64_t j = i + i; j < limit; j += i) flags[(size_t)j] = 0;
    }
    return h;
}
