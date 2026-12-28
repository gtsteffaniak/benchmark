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
    for (int shift = 0; shift < 64; shift += 8) {
        h ^= (x >> shift) & 0xff;
        h *= FNV_PRIME;
    }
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

struct Lru {
    int cap;
    std::vector<std::string> keys;
    std::unordered_map<std::string, std::string> m;
    explicit Lru(int c) : cap(c) {}
    bool get(const std::string &k, std::string &out) {
        auto it = m.find(k);
        if (it == m.end()) return false;
        out = it->second;
        for (size_t i = 0; i < keys.size(); i++) {
            if (keys[i] == k) {
                keys.erase(keys.begin() + (long)i);
                break;
            }
        }
        keys.push_back(k);
        return true;
    }
    bool put(const std::string &k, const std::string &v, std::string &evicted) {
        if (m.count(k)) {
            m[k] = v;
            for (size_t i = 0; i < keys.size(); i++) {
                if (keys[i] == k) {
                    keys.erase(keys.begin() + (long)i);
                    break;
                }
            }
            keys.push_back(k);
            return false;
        }
        m[k] = v;
        keys.push_back(k);
        if ((int)keys.size() > cap) {
            evicted = keys.front();
            keys.erase(keys.begin());
            m.erase(evicted);
            return true;
        }
        return false;
    }
    std::string order() const {
        std::string o;
        for (size_t i = 0; i < keys.size(); i++) {
            if (i) o += ',';
            o += keys[i];
        }
        return o;
    }
};

int main(int argc, char **argv) {
    std::string mode = "verify";
    std::string fixture;
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
        else if (!a.empty() && a[0] != '-') fixture = a;
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int capacity = 256;
    int limit = mode == "bench" ? 2000000 : 50000;
    if (const char *fx = std::getenv("BENCH_FIXTURE"); fx) fixture = fx;
    bool useBenchGen = (mode == "bench" && fixture.empty());
    if (fixture.empty() && mode == "verify") fixture = "../fixtures/ops-tiny.txt";
    (void)std::getenv("BENCH_WORKLOAD");

    auto genOpLine = [](int op) -> std::string {
        if (op % 3 == 0) return "PUT k" + std::to_string(op) + " " + std::to_string(op);
        return "GET k" + std::to_string((op * 7) % 512);
    };
    Lru cache(capacity);
    int hits = 0, evictions = 0;
    uint64_t h = FNV_OFFSET;
    auto applyLine = [&](const std::string &line) {
        std::istringstream iss(line);
        std::string op;
        if (!(iss >> op)) return;
        if (op == "PUT") {
            std::string k, v;
            if (!(iss >> k >> v)) return;
            std::string ev;
            if (cache.put(k, v, ev)) {
                evictions++;
                h = fnv1a64_bytes(ev);
            }
        } else if (op == "GET") {
            std::string k, v;
            if (!(iss >> k)) return;
            if (cache.get(k, v)) {
                hits++;
                h = fnv1a64_bytes(v);
            }
        }
    };
    if (useBenchGen) {
        for (int i = 0; i < limit; i++) applyLine(genOpLine(i));
    } else {
        std::ifstream in(fixture);
        std::string line;
        for (int i = 0; std::getline(in, line) && i < limit; i++) applyLine(line);
    }
    h = fnv1a64_bytes(cache.order());
    h = fnv1a64_u64(h, hits);
    h = fnv1a64_u64(h, evictions);
    std::printf("RESULT version=1 program=11-lru-cache-sim mode=%s ops=%d hits=%d evictions=%d checksum=%016llx\n",
                mode.c_str(), limit, hits, evictions, (unsigned long long)h);
}