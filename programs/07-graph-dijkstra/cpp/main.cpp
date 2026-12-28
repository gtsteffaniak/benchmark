#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <queue>
#include <string>
#include <utility>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;
static const int64_t INF = 1000000000000000000LL;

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

static uint64_t lcg(uint64_t &state) {
    state = state * 6364136223846793005ULL + 1442695040888963407ULL;
    return state;
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int nodes = (mode == "bench") ? 100000 : 2000;
    int64_t ov = 0;
    if (workload_i64("nodes", ov)) nodes = (int)ov;

    std::vector<std::vector<std::pair<int, int>>> adj(nodes);
    uint64_t state = (uint64_t)nodes;
    int edges = 0;
    for (int u = 0; u < nodes; u++) {
        int k = 3 + (int)(lcg(state) % 4);
        for (int i = 0; i < k; i++) {
            int v = (u + 1 + (int)(lcg(state) % (uint64_t)(nodes - 1))) % nodes;
            int w = 1 + (int)(lcg(state) % 1000);
            adj[u].push_back({v, w});
            edges++;
        }
    }

    std::vector<int64_t> dist(nodes, INF);
    dist[0] = 0;
    using Item = std::pair<int64_t, int>;
    std::priority_queue<Item, std::vector<Item>, std::greater<Item>> pq;
    pq.push({0, 0});
    while (!pq.empty()) {
        auto [d, u] = pq.top();
        pq.pop();
        if (d != dist[u]) continue;
        for (auto [v, w] : adj[u]) {
            int64_t nd = d + w;
            if (nd < dist[v]) {
                dist[v] = nd;
                pq.push({nd, v});
            }
        }
    }

    int reach = 0;
    uint64_t h = FNV_OFFSET;
    for (int i = 0; i < nodes; i++) {
        if (dist[i] < INF) {
            reach++;
            h = fnv1a64_u64(h, ((uint64_t)(uint32_t)i << 32) | (uint64_t)(uint32_t)dist[i]);
        }
    }
    std::printf("RESULT version=1 program=07-graph-dijkstra mode=%s nodes=%d edges=%d reachable=%d checksum=%016llx\n",
                mode.c_str(), nodes, edges, reach, (unsigned long long)h);
    return 0;
}
