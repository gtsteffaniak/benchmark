#include "fixture.hpp"
#include "fnv.hpp"
#include "kernels.hpp"
#include <algorithm>
#include <map>
#include <sstream>
#include <string>
#include <utility>
#include <vector>

namespace {

int p95(const std::vector<int> &samples) {
    if (samples.empty()) return 0;
    std::vector<int> s = samples;
    std::sort(s.begin(), s.end());
    size_t n = s.size();
    size_t k = (95 * n + 99) / 100;
    if (k < 1) k = 1;
    return s[k - 1];
}

} // namespace

uint64_t k10_checksum() {
    constexpr int limit = 5000;
    constexpr size_t topk = 10;
    std::vector<int> lats;
    std::map<std::string, int> counts;
    int status200 = 0;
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
    std::ifstream in = open_fixture("../../10-log-scan/fixtures/access-tiny.log");
    std::string line;
    for (int i = 0; std::getline(in, line) && i < limit; i++) process(line);
    std::vector<std::pair<int, std::string>> top;
    for (auto &kv : counts) top.push_back({-kv.second, kv.first});
    std::sort(top.begin(), top.end());
    if (top.size() > topk) top.resize(topk);
    int p95v = p95(lats);
    uint64_t h = FNV_OFFSET;
    h = fnv_u64(h, lats.size());
    h = fnv_u64(h, (uint64_t)status200);
    h = fnv_u64(h, (uint64_t)p95v);
    for (auto &e : top) {
        // Restarting from the offset basis per path matches the 10-log-scan checksum.
        h = fnv_str(e.second);
        h = fnv_u64(h, (uint64_t)(-e.first));
    }
    return h;
}
