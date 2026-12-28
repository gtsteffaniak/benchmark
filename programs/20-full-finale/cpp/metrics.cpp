#include "metrics.hpp"
#include "fnv.hpp"
uint64_t metrics_emit(const Lru &cache, Engine &db, Scheduler &sched) {
    uint64_t h = FNV_OFFSET;
    h = fnv_u64(h, (uint64_t)cache.sum());
    h = fnv_u64(h, db.stats());
    h = fnv_u64(h, (uint64_t)sched.depth());
    h = fnv_u64(h, (uint64_t)sched.stages());
    return h;
}
