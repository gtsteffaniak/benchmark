mod compute;
mod fnv;
mod kernels;
mod metrics;
mod scheduler;
mod service;
mod storage;
mod workerpool;

use std::env;

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let cfg = service::parse_config(&args);
    let _ = compute::warm_matrix(32);
    let (jobs, workers, stages, sum) = service::run(&cfg);
    println!(
        "RESULT version=1 program=20-full-finale mode={} jobs={} workers={} stages={} checksum={:016x}",
        cfg.mode, jobs, workers, stages, sum
    );
}
