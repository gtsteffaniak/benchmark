#include "fnv.hpp"
#include "kernels.hpp"
#include <algorithm>
#include <future>
#include <vector>

namespace {

int work(int x) {
    int v = x;
    v = (v * 1103515245 + 12345) & 0x7fffffff;
    v ^= v >> 16;
    return v;
}

} // namespace

uint64_t k12_checksum() {
    constexpr int n = 10000;
    constexpr int workers_n = 4;
    std::vector<int> out(n);
    int step = (n + workers_n - 1) / workers_n;
    std::vector<std::future<void>> tasks;
    for (int w = 0; w < workers_n; w++) {
        int start = w * step;
        int end = std::min(n, start + step);
        tasks.push_back(std::async(std::launch::async, [&, start, end] {
            for (int i = start; i < end; i++) {
                out[i] = work(i * 31 + 7);
            }
        }));
    }
    for (auto &t : tasks) t.get();
    uint64_t h = FNV_OFFSET;
    for (int v : out) h = fnv_u64(h, (uint64_t)(uint32_t)v);
    return h;
}
