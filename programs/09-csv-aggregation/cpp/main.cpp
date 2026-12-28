#include <algorithm>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <string>
#include <unordered_map>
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

static uint64_t fnv1a64_str(uint64_t h, const std::string &s) {
    for (unsigned char b : s) {
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

static std::vector<std::string> parse_csv_line(const std::string &line) {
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

int main(int argc, char **argv) {
    std::string mode = "verify";
    const char *envf = std::getenv("BENCH_FIXTURE");
    std::string fixture = envf ? envf : "";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
        else if (!a.empty() && a[0] != '-' && fixture.empty()) fixture = a;
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    if (fixture.empty()) fixture = (mode == "verify") ? "../fixtures/data-tiny.csv" : "../fixtures/data-full.csv";
    (void)std::getenv("BENCH_WORKLOAD");

    std::ifstream in(fixture);
    if (!in) {
        std::fprintf(stderr, "open: %s\n", fixture.c_str());
        return 1;
    }
    std::unordered_map<std::string, int64_t> sums, counts;
    int data_rows = 0;
    std::string line;
    bool first = true;
    while (std::getline(in, line)) {
        if (!line.empty() && line.back() == '\r') line.pop_back();
        if (first) { first = false; continue; }
        if (line.empty()) continue;
        auto row = parse_csv_line(line);
        if (row.size() < 2) continue;
        data_rows++;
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
        h = fnv1a64_str(h, cat);
        h = fnv1a64_u64(h, (uint64_t)sums[cat]);
        h = fnv1a64_u64(h, (uint64_t)counts[cat]);
    }
    std::printf("RESULT version=1 program=09-csv-aggregation mode=%s rows=%d groups=%d checksum=%016llx\n",
                mode.c_str(), data_rows, (int)keys.size(), (unsigned long long)h);
    return 0;
}
