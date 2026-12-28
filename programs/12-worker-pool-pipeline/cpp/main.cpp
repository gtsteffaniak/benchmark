#include <algorithm>
#include <cstdint>
#include <cstdio>
#include <future>
#include <string>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) {
        h ^= (x >> shift) & 0xff;
        h *= FNV_PRIME;
    }
    return h;
}

static int work(int x) {
    int v = x;
    v = (v * 1103515245 + 12345) & 0x7fffffff;
    v ^= v >> 16;
    return v;
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int n = mode == "bench" ? 200000 : 10000;
    int workers_n = 4;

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
    for (int v : out) h = fnv1a64_u64(h, (uint64_t)(uint32_t)v);
    std::printf("RESULT version=1 program=12-worker-pool-pipeline mode=%s items=%d workers=%d checksum=%016llx\n",
                mode.c_str(), n, workers_n, (unsigned long long)h);
}