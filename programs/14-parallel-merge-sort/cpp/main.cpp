#include <algorithm>
#include <cstdint>
#include <string>
#include <cstdio>
#include <cstdlib>
#include <thread>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) h ^= (x >> shift) & 0xff, h *= FNV_PRIME;
    return h;
}

static std::vector<uint64_t> gen(int n) {
    uint64_t x = 0xdeadbeefULL;
    std::vector<uint64_t> arr(n);
    for (int i = 0; i < n; i++) {
        x = x * 6364136223846793005ULL + 1;
        arr[i] = x;
    }
    return arr;
}

static std::vector<uint64_t> merge(const std::vector<uint64_t> &a, const std::vector<uint64_t> &b) {
    std::vector<uint64_t> out;
    out.reserve(a.size() + b.size());
    size_t i = 0, j = 0;
    while (i < a.size() && j < b.size()) {
        if (a[i] <= b[j]) out.push_back(a[i++]);
        else out.push_back(b[j++]);
    }
    while (i < a.size()) out.push_back(a[i++]);
    while (j < b.size()) out.push_back(b[j++]);
    return out;
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int n = mode == "bench" ? 5000000 : 100000;
    int w = 4;
    (void)std::getenv("BENCH_WORKLOAD");
    auto data = gen(n);
    int step = (n + w - 1) / w;
    std::vector<std::vector<uint64_t>> parts;
    for (int i = 0; i < n; i += step) {
        int end = std::min(n, i + step);
        parts.emplace_back(data.begin() + i, data.begin() + end);
    }
    std::vector<std::thread> workers;
    for (size_t pi = 0; pi < parts.size(); pi++) {
        workers.emplace_back([&parts, pi] { std::sort(parts[pi].begin(), parts[pi].end()); });
    }
    for (auto &t : workers) t.join();
    std::vector<std::vector<uint64_t>> cur = std::move(parts);
    while (cur.size() > 1) {
        std::vector<std::vector<uint64_t>> nxt;
        for (size_t i = 0; i < cur.size(); i += 2) {
            if (i + 1 < cur.size()) nxt.push_back(merge(cur[i], cur[i + 1]));
            else nxt.push_back(std::move(cur[i]));
        }
        cur = std::move(nxt);
    }
    auto &sorted = cur[0];
    for (size_t k = 1; k < sorted.size(); k++)
        if (sorted[k - 1] > sorted[k]) return 2;
    uint64_t h = FNV_OFFSET;
    size_t stride = std::max<size_t>(1, sorted.size() / 1000);
    for (size_t i = 0; i < sorted.size(); i += stride) h = fnv1a64_u64(h, sorted[i]);
    h = fnv1a64_u64(h, sorted.size());
    std::printf("RESULT version=1 program=14-parallel-merge-sort mode=%s count=%d workers=%d checksum=%016llx\n", mode.c_str(),
                n, w, (unsigned long long)h);
}