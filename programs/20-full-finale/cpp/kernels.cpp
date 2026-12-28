#include "kernels_api.hpp"
#include "fnv.hpp"
#include "kernels.hpp"
#include <algorithm>

std::vector<std::pair<int, uint64_t (*)()>> kernel_catalog() {
    return {
        {1, k01_checksum},  {2, k02_checksum},  {3, k03_checksum},  {4, k04_checksum},
        {5, k05_checksum},  {6, k06_checksum},  {7, k07_checksum},  {8, k08_checksum},
        {9, k09_checksum},  {10, k10_checksum}, {11, k11_checksum}, {12, k12_checksum},
        {13, k13_checksum}, {14, k14_checksum}, {15, k15_checksum}, {16, k16_checksum},
        {17, k17_checksum}, {18, k18_checksum}, {19, k19_checksum},
    };
}

uint64_t kernel_fold(std::vector<ResultItem> results) {
    std::sort(results.begin(), results.end(), [](const ResultItem &a, const ResultItem &b) {
        return a.id < b.id;
    });
    uint64_t h = FNV_OFFSET;
    for (const auto &r : results) {
        h = fnv_u64(h, (uint64_t)r.id);
        h = fnv_u64(h, r.hash);
    }
    return h;
}
