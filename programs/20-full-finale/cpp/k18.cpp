#include "fixture.hpp"
#include "fnv.hpp"
#include "kernels.hpp"
#include <algorithm>
#include <sstream>
#include <string>
#include <unordered_map>
#include <vector>

uint64_t k18_checksum() {
    constexpr int limit = 10000;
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
                h = fnv_str(val);
            }
        } else if (op == "DEL") {
            std::string k;
            if (iss >> k) store.erase(k);
        }
    };
    std::ifstream in = open_fixture("../../18-mini-kv-engine/fixtures/wal-tiny.txt");
    std::string line;
    for (int i = 0; std::getline(in, line) && i < limit; i++) applyLine(line);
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
    h = fnv_str(order);
    return fnv_u64(h, store.size());
}
