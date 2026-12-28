package finale;

import java.nio.charset.StandardCharsets;
import java.util.List;

public final class Service {
    public static final class Config {
        public String mode = "verify";
        public int workers = 8;
        public int stages = 3;
    }

    public static final class Outcome {
        public int jobs;
        public int workers;
        public int stages;
        public long checksum;
    }

    private Service() {}

    public static Config parseConfig(String[] args) {
        Config cfg = new Config();
        for (String a : args) {
            if (a.startsWith("--mode=")) cfg.mode = a.substring(7);
        }
        if ("bench".equals(cfg.mode)) {
            cfg.workers = 16;
            cfg.stages = 5;
        }
        String w = System.getenv("FINALE_WORKERS");
        if (w != null && !w.isEmpty()) {
            try {
                int n = Integer.parseInt(w);
                if (n > 0) cfg.workers = n;
            } catch (NumberFormatException ignored) {
            }
        }
        return cfg;
    }

    public static byte[] walSeed(String mode) {
        String s = "bench".equals(mode)
                ? "wal-bench-seed-v1-padding-0123456789abcdef"
                : "wal-verify-seed";
        return s.getBytes(StandardCharsets.UTF_8);
    }

    public static Outcome run(Config cfg) throws Exception {
        Engine db = new Engine();
        db.replay(walSeed(cfg.mode));
        Lru cache = new Lru(128);
        for (int i = 0; i < 256; i++) cache.put("k" + i, i);
        Scheduler sched = new Scheduler(cfg.stages);
        List<WorkerPool.Job> jobs = Kernels.catalog(db, sched);
        WorkerPool pool = new WorkerPool(cfg.workers);
        List<WorkerPool.Result> results = pool.run(jobs);
        Metrics.emit(cache, db, sched);
        Outcome out = new Outcome();
        out.jobs = jobs.size();
        out.workers = cfg.workers;
        out.stages = cfg.stages;
        out.checksum = Kernels.fold(results);
        return out;
    }
}
