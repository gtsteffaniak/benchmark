package finale;

public final class Metrics {
    private Metrics() {}

    public static long emit(Lru cache, Engine db, Scheduler sched) {
        long h = Fnv.OFFSET;
        h = Fnv.u64(h, cache.sum());
        h = Fnv.u64(h, db.stats());
        h = Fnv.u64(h, sched.depth());
        h = Fnv.u64(h, sched.stages());
        return h;
    }
}
