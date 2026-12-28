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
    int64_t limit = (mode == "bench") ? 50000000 : 1000000;
    int64_t ov = 0;
    if (workload_i64("limit", ov)) limit = ov;

    int primes = 0;
    uint64_t h = FNV_OFFSET;
    if (limit >= 2) {
        std::vector<char> flags((size_t)limit, 1);
        flags[0] = 0;
        flags[1] = 0;
        for (int64_t i = 2; i < limit; i++) {
            if (!flags[(size_t)i]) continue;
            primes++;
            h = fnv1a64_u64(h, (uint64_t)i);
            for (int64_t j = i + i; j < limit; j += i) flags[(size_t)j] = 0;
        }
    }
    std::printf("RESULT version=1 program=04-primes-sieve mode=%s limit=%lld primes=%d checksum=%016llx\n",
                mode.c_str(), (long long)limit, primes, (unsigned long long)h);
    return 0;
}
