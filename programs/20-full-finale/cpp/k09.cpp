#include "fixture.hpp"
#include "fnv.hpp"
#include "kernels.hpp"
#include <algorithm>
#include <string>
#include <unordered_map>
#include <vector>

namespace {

std::vector<std::string> parse_csv_line(const std::string &line) {
    std::vector<std::string> fields;
    std::string cur;
    bool in_quotes = false;
    for (size_t i = 0; i < line.size(); i++) {
        char c = line[i];
        if (in_quotes) {
            if (c == '"') {
                if (i + 1 < line.size() && line[i + 1] == '"') {
                    cur.push_back('"');
                    i++;
                } else {
                    in_quotes = false;
                }
            } else {
                cur.push_back(c);
            }
        } else if (c == '"') {
            in_quotes = true;
        } else if (c == ',') {
            fields.push_back(cur);
            cur.clear();
        } else {
            cur.push_back(c);
        }
    }
    fields.push_back(cur);
    return fields;
}

} // namespace

uint64_t k09_checksum() {
    std::ifstream in = open_fixture("../../09-csv-aggregation/fixtures/data-tiny.csv");
    std::unordered_map<std::string, int64_t> sums, counts;
    std::string line;
    bool first = true;
    while (std::getline(in, line)) {
        if (!line.empty() && line.back() == '\r') line.pop_back();
        if (first) { first = false; continue; }
        if (line.empty()) continue;
        auto row = parse_csv_line(line);
        if (row.size() < 2) continue;
        const std::string &cat = row[0];
        int64_t val = 0;
        try { val = std::stoll(row[1]); } catch (...) { val = 0; }
        sums[cat] += val;
        counts[cat] += 1;
    }
    std::vector<std::string> keys;
    keys.reserve(sums.size());
    for (const auto &kv : sums) keys.push_back(kv.first);
    std::sort(keys.begin(), keys.end());
    uint64_t h = FNV_OFFSET;
    for (const auto &cat : keys) {
        h = fnv_append(h, cat);
        h = fnv_u64(h, (uint64_t)sums[cat]);
        h = fnv_u64(h, (uint64_t)counts[cat]);
    }
    return h;
}
