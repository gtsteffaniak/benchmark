#include "fnv.hpp"
#include "kernels.hpp"
#include <vector>

uint64_t k06_checksum() {
    constexpr int n = 64;
    std::vector<std::vector<int64_t>> a(n, std::vector<int64_t>(n));
    std::vector<std::vector<int64_t>> b(n, std::vector<int64_t>(n));
    std::vector<std::vector<int64_t>> c(n, std::vector<int64_t>(n, 0));
    for (int i = 0; i < n; i++) {
        for (int j = 0; j < n; j++) {
            a[i][j] = (i * 3 + j) % 9973;
            b[i][j] = (i * 7 + j) % 9973;
        }
    }
    for (int i = 0; i < n; i++) {
        for (int k = 0; k < n; k++) {
            int64_t aik = a[i][k];
            if (aik == 0) continue;
            for (int j = 0; j < n; j++) c[i][j] += aik * b[k][j];
        }
    }
    uint64_t h = FNV_OFFSET;
    int64_t sum = 0;
    for (int i = 0; i < n; i++) {
        for (int j = 0; j < n; j++) {
            int64_t v = c[i][j];
            sum += v;
            if ((i + j) % 11 == 0) h = fnv_u64(h, (uint64_t)v);
        }
    }
    return fnv_u64(h, (uint64_t)sum);
}
