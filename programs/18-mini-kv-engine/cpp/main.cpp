#include <algorithm>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <sstream>
#include <string>
#include <unordered_map>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) h ^= (x >> shift) & 0xff, h *= FNV_PRIME;
    return h;
}

static uint64_t fnv1a64_bytes(const std::string &s) {
    uint64_t h = FNV_OFFSET;
    for (unsigned char b : s) {
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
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
    int limit = mode == "bench" ? 500000 : 10000;
    if (const char *fx = std::getenv("BENCH_FIXTURE"); fx) fixture = fx;
    bool useBenchGen = (mode == "bench" && fixture.empty());
    if (fixture.empty() && mode == "verify") fixture = "../fixtures/wal-tiny.txt";
    (void)std::getenv("BENCH_WORKLOAD");

    auto genWalLine = [](int op) -> std::string {
        int r = op % 3;
        if (r == 0) return "PUT key" + std::to_string(op) + " " + std::to_string(op);
        if (r == 1) return "GET key" + std::to_string(op);
        return "DEL key" + std::to_string(op);
    };
    std::unordered_map<std::string, std::string> store;
    uint64_t h = FNV_OFFSET;
    auto applyLine = [&](const std::string &line) {
        std::istringstream iss(line);
        std::string op;
        if (!(iss >> op)) return;
        if (op == "PUT") {
            std::string k, v;
            if (iss >> k >> v) store[k] = v;
        } else if (op == "GET") {
            std::string k;
            if (iss >> k) {
                auto it = store.find(k);
                std::string val = it == store.end() ? "" : it->second;
                h = fnv1a64_bytes(val);
            }
        } else if (op == "DEL") {
            std::string k;
            if (iss >> k) store.erase(k);
        }
    };
    if (useBenchGen) {
        for (int i = 0; i < limit; i++) applyLine(genWalLine(i));
    } else {
        std::ifstream in(fixture);
        std::string line;
        for (int i = 0; std::getline(in, line) && i < limit; i++) applyLine(line);
    }
    if (store.size() > 1024) {
        std::vector<std::string> keys;
        keys.reserve(store.size());
        for (auto &kv : store) keys.push_back(kv.first);
        std::sort(keys.begin(), keys.end());
        for (size_t j = 0; j + 512 < keys.size(); j++) store.erase(keys[j]);
    }
    std::vector<std::string> keys;
    for (auto &kv : store) keys.push_back(kv.first);
    std::sort(keys.begin(), keys.end());
    std::string order;
    for (size_t j = 0; j < keys.size(); j++) {
        if (j) order += ',';
        order += keys[j];
    }
    h = fnv1a64_bytes(order);
    h = fnv1a64_u64(h, store.size());
    std::printf("RESULT version=1 program=18-mini-kv-engine mode=%s ops=%d keys=%zu checksum=%016llx\n", mode.c_str(),
                limit, store.size(), (unsigned long long)h);
}