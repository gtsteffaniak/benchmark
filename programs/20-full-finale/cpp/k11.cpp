#include "fixture.hpp"
#include "fnv.hpp"
#include "kernels.hpp"
#include <sstream>
#include <string>
#include <unordered_map>
#include <vector>

namespace {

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

} // namespace

uint64_t k11_checksum() {
    constexpr int capacity = 256;
    constexpr int limit = 50000;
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
                h = fnv_str(ev);
            }
        } else if (op == "GET") {
            std::string k, v;
            if (!(iss >> k)) return;
            if (cache.get(k, v)) {
                hits++;
                h = fnv_str(v);
            }
        }
    };
    std::ifstream in = open_fixture("../../11-lru-cache-sim/fixtures/ops-tiny.txt");
    std::string line;
    for (int i = 0; std::getline(in, line) && i < limit; i++) applyLine(line);
    h = fnv_str(cache.order());
    h = fnv_u64(h, hits);
    return fnv_u64(h, evictions);
}
