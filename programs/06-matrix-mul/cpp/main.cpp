#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <string>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) {
        uint8_t b = (uint8_t)((x >> shift) & 0xff);
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

static bool workload_i64(const char *key, int64_t &out) {
    const char *raw = std::getenv("BENCH_WORKLOAD");
    if (!raw || !*raw) return false;
    std::string s(raw);
    std::string pat = std::string("\"") + key + "\"";
    size_t idx = s.find(pat);
    if (idx == std::string::npos) return false;
    size_t i = idx + pat.size();
    while (i < s.size() && (s[i] == ' ' || s[i] == '\t')) i++;
    if (i >= s.size() || s[i] != ':') return false;
    i++;
    while (i < s.size() && (s[i] == ' ' || s[i] == '\t')) i++;
    char *end = nullptr;
    double v = std::strtod(s.c_str() + i, &end);
    if (end == s.c_str() + i) return false;
    out = (int64_t)v;
    return true;
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int n = (mode == "bench") ? 600 : 64;
    int64_t ov = 0;
    if (workload_i64("size", ov)) n = (int)ov;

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
            if ((i + j) % 11 == 0) h = fnv1a64_u64(h, (uint64_t)v);
        }
    }
    h = fnv1a64_u64(h, (uint64_t)sum);
    std::printf("RESULT version=1 program=06-matrix-mul mode=%s size=%d checksum=%016llx\n",
                mode.c_str(), n, (unsigned long long)h);
    return 0;
}
