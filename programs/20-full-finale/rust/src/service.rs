use crate::kernels;
use crate::metrics;
use crate::scheduler::Scheduler;
use crate::storage::{Engine, Lru};
use crate::workerpool::Pool;
use std::env;

pub struct Config {
    pub mode: String,
    pub workers: usize,
    pub stages: usize,
}

pub fn parse_config(args: &[String]) -> Config {
    let mut cfg = Config {
        mode: "verify".to_string(),
        workers: 8,
        stages: 3,
    };
    for a in args {
        if let Some(m) = a.strip_prefix("--mode=") {
            cfg.mode = m.to_string();
        }
    }
    if cfg.mode == "bench" {
        cfg.workers = 16;
        cfg.stages = 5;
    }
    if let Ok(w) = env::var("FINALE_WORKERS") {
        if let Ok(n) = w.parse::<usize>() {
            if n > 0 {
                cfg.workers = n;
            }
        }
    }
    cfg
}

pub fn wal_seed(mode: &str) -> &'static [u8] {
    if mode == "bench" {
        b"wal-bench-seed-v1-padding-0123456789abcdef"
    } else {
        b"wal-verify-seed"
    }
}

pub fn run(cfg: &Config) -> (usize, usize, usize, u64) {
    let db = Engine::new();
    db.replay(wal_seed(&cfg.mode));
    let mut cache = Lru::new(128);
    for i in 0..256 {
        cache.put(&format!("k{i}"), i);
    }
    let sched = Scheduler::new(cfg.stages);
    let catalog = kernels::catalog();
    let jobs_n = catalog.len();
    let pool = Pool::new(cfg.workers);
    let mut jobs: Vec<Box<dyn Fn() -> (i32, u64) + Send + Sync>> = Vec::new();
    // Pool expects concrete Fn; rebuild as boxed via generic adapter below.
    let _ = jobs;
    let mut wp_jobs = Vec::new();
    for (id, run) in catalog {
        sched.enqueue(id);
        wp_jobs.push(move || {
            let h = run();
            (id, h)
        });
    }
    let results = pool.run(wp_jobs);
    for r in &results {
        db.record(r.id, r.hash);
        sched.mark_done(r.id);
    }
    metrics::emit(&cache, &db, &sched);
    let checksum = kernels::fold(results);
    (jobs_n, cfg.workers, cfg.stages, checksum)
}
