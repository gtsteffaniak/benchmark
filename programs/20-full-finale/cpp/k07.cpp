#include "fnv.hpp"
#include "kernels.hpp"
#include <functional>
#include <queue>
#include <utility>
#include <vector>

namespace {

const int64_t INF = 1000000000000000000LL;

uint64_t lcg(uint64_t &state) {
    state = state * 6364136223846793005ULL + 1442695040888963407ULL;
    return state;
}

} // namespace

uint64_t k07_checksum() {
    constexpr int nodes = 2000;
    std::vector<std::vector<std::pair<int, int>>> adj(nodes);
    uint64_t state = (uint64_t)nodes;
    for (int u = 0; u < nodes; u++) {
        int k = 3 + (int)(lcg(state) % 4);
        for (int i = 0; i < k; i++) {
            int v = (u + 1 + (int)(lcg(state) % (uint64_t)(nodes - 1))) % nodes;
            int w = 1 + (int)(lcg(state) % 1000);
            adj[u].push_back({v, w});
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

    uint64_t h = FNV_OFFSET;
    for (int i = 0; i < nodes; i++) {
        if (dist[i] < INF) {
            h = fnv_u64(h, ((uint64_t)(uint32_t)i << 32) | (uint64_t)(uint32_t)dist[i]);
        }
    }
    return h;
}
