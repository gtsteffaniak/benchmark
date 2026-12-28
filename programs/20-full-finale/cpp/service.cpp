#include "service.hpp"
#include "compute.hpp"
#include "kernels_api.hpp"
#include "metrics.hpp"
#include "scheduler.hpp"
#include "storage.hpp"
#include "workerpool.hpp"
#include <cstdlib>
#include <functional>

Config parse_config(const std::vector<std::string> &args) {
    Config cfg{"verify", 8, 3};
    for (const auto &a : args) {
        if (a.rfind("--mode=", 0) == 0) cfg.mode = a.substr(7);
    }
    if (cfg.mode == "bench") {
        cfg.workers = 16;
        cfg.stages = 5;
    }
    if (const char *w = std::getenv("FINALE_WORKERS")) {
        int n = std::atoi(w);
        if (n > 0) cfg.workers = n;
    }
    return cfg;
}

std::vector<uint8_t> wal_seed(const std::string &mode) {
    const char *s = mode == "bench" ? "wal-bench-seed-v1-padding-0123456789abcdef" : "wal-verify-seed";
    return std::vector<uint8_t>(s, s + std::char_traits<char>::length(s));
}

void service_run(const Config &cfg, int &jobs, int &workers, int &stages, uint64_t &checksum) {
    Engine db;
    db.replay(wal_seed(cfg.mode));
    Lru cache(128);
    for (int i = 0; i < 256; i++) cache.put("k" + std::to_string(i), i);
    Scheduler sched(cfg.stages);
    auto catalog = kernel_catalog();
    jobs = (int)catalog.size();
    workers = cfg.workers;
    stages = cfg.stages;
    Pool pool(cfg.workers);
    std::vector<std::function<std::pair<int,uint64_t>()>> wp;
    for (auto &spec : catalog) {
        int id = spec.first;
        auto fn = spec.second;
        sched.enqueue(id);
        wp.push_back([id, fn, &db]() {
            uint64_t h = fn();
            db.record(id, h);
            return std::make_pair(id, h);
        });
    }
    auto results = pool.run(wp);
    metrics_emit(cache, db, sched);
    checksum = kernel_fold(results);
}
