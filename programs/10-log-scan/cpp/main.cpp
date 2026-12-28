#include <algorithm>
#include <cstdint>
#include <cstdio>
#include <fstream>
#include <map>
#include <sstream>
#include <string>
#include <vector>
#include <cstdlib>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) {
        uint8_t b = (x >> shift) & 0xff;
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

static uint64_t fnv1a64_bytes_reset(const std::string &s) {
    uint64_t h = FNV_OFFSET;
    for (unsigned char b : s) {
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

static int p95(const std::vector<int> &samples) {
    if (samples.empty()) return 0;
    std::vector<int> s = samples;
    std::sort(s.begin(), s.end());
    size_t n = s.size();
    size_t k = (95 * n + 99) / 100;
    if (k < 1) k = 1;
    return s[k - 1];
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    std::string fixture;
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
        else if (!a.empty() && a[0] != '-') fixture = a;
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int limit = (mode == "bench") ? 200000 : 5000;
    int topk = 10;
    if (const char *fx = std::getenv("BENCH_FIXTURE"); fx) fixture = fx;
    const bool use_bench_gen = (mode == "bench" && fixture.empty());
    if (fixture.empty() && mode == "verify") fixture = "../fixtures/access-tiny.log";
    std::vector<int> lats;
    std::map<std::string, int> counts;
    int status200 = 0;
    static const char *methods[] = {"GET", "POST", "PUT", "DELETE"};
    auto gen_line = [&](int i) {
        int r = i % 20;
        int v = r;
        if (r == 17) v = 0;
        else if (r > 17) v = r - 17;
        int status = (i % 17 == 0) ? 404 : 200;
        char buf[128];
        std::snprintf(buf, sizeof(buf), "2024-06-01T12:00:%02dZ %s /api/v%d/item/%d %d %d %d",
                      i % 60, methods[i % 4], v, r, status, 1024 + (i % 200), (11 + 37 * i) % 500);
        return std::string(buf);
    };
    auto process = [&](const std::string &line) {
        std::istringstream iss(line);
        std::string a, b, path, st, c, lat;
        if (!(iss >> a >> b >> path >> st >> c >> lat)) return;
        int status = std::stoi(st);
        int ms = std::stoi(lat);
        lats.push_back(ms);
        if (status == 200) status200++;
        counts[path]++;
    };
    if (use_bench_gen) {
        for (int i = 0; i < limit; i++) process(gen_line(i));
    } else {
        std::ifstream in(fixture);
        std::string line;
        for (int i = 0; std::getline(in, line) && i < limit; i++) process(line);
    }
    std::vector<std::pair<int, std::string>> top;
    for (auto &kv : counts) top.push_back({-kv.second, kv.first});
    std::sort(top.begin(), top.end());
    if ((int)top.size() > topk) top.resize(topk);
    int p95v = p95(lats);
    uint64_t h = FNV_OFFSET;
    h = fnv1a64_u64(h, lats.size());
    h = fnv1a64_u64(h, (uint64_t)status200);
    h = fnv1a64_u64(h, (uint64_t)p95v);
    for (auto &e : top) {
        h = fnv1a64_bytes_reset(e.second);
        h = fnv1a64_u64(h, (uint64_t)(-e.first));
    }
    std::printf("RESULT version=1 program=10-log-scan mode=%s lines=%zu status200=%d p95_ms=%d checksum=%016llx\n",
                mode.c_str(), lats.size(), status200, p95v, (unsigned long long)h);
}