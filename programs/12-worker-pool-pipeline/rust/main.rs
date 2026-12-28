use std::env;
use std::sync::{Arc, Mutex};
use std::thread;

const PROGRAM: &str = "12-worker-pool-pipeline";
const VERSION: u32 = 1;
const FNV_OFFSET: u64 = 0xcbf29ce484222325;
const FNV_PRIME: u64 = 0x100000001b3;

fn fnv1a64_u64(mut h: u64, x: u64) -> u64 {
    h ^= x;
    let mut shift = 0;
    while shift < 64 {
        h ^= ((x >> shift) & 0xff) as u64;
        h = h.wrapping_mul(FNV_PRIME);
        shift += 8;
    }
    h
}

fn workload_usize(key: &str) -> Option<usize> {
    let raw = env::var("BENCH_WORKLOAD").ok()?;
    let pat = format!("\"{}\"", key);
    let idx = raw.find(&pat)?;
    let rest = raw[idx + pat.len()..].trim_start().strip_prefix(':')?.trim_start();
    let end = rest.as_bytes().iter().take_while(|b| b.is_ascii_digit()).count();
    if end == 0 { return None; }
    rest[..end].parse().ok()
}

fn work(x: i32) -> i32 {
    let mut v = x;
    v = v.wrapping_mul(1103515245).wrapping_add(12345) & 0x7fff_ffff;
    v ^= v >> 16;
    v
}

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let mut mode = "verify".to_string();
    for a in &args {
        if let Some(m) = a.strip_prefix("--mode=") {
            mode = m.to_string();
        }
    }
    if mode != "verify" && mode != "bench" {
        mode = "verify".into();
    }
    let (mut n, mut workers_n, mut qsize) = if mode == "bench" { (200000, 4, 64) } else { (10000, 4, 64) };
    if let Some(v) = workload_usize("items") { n = v; }
    if let Some(v) = workload_usize("workers") { workers_n = v; }
    if let Some(v) = workload_usize("queue") { qsize = v; }
    let out = Arc::new(Mutex::new(vec![0i32; n]));
    use std::sync::mpsc::sync_channel;
    let (tx, rx) = sync_channel::<(usize, i32)>(qsize);
    let rx = Arc::new(std::sync::Mutex::new(rx));
    let mut handles = Vec::new();
    for _ in 0..workers_n {
        let rx = Arc::clone(&rx);
        let outc = Arc::clone(&out);
        handles.push(thread::spawn(move || loop {
            let job = {
                let guard = rx.lock().unwrap();
                guard.recv().ok()
            };
            let Some((idx, val)) = job else { break };
            let r = work(val);
            outc.lock().unwrap()[idx] = r;
        }));
    }
    for i in 0..n {
        tx.send((i, (i as i32) * 31 + 7)).unwrap();
    }
    drop(tx);
    for h in handles {
        h.join().unwrap();
    }
    let out = out.lock().unwrap().clone();
    for i in 0..n {
        if out[i] != work((i as i32) * 31 + 7) {
            std::process::exit(2);
        }
    }
    let mut h = FNV_OFFSET;
    for v in &out {
        h = fnv1a64_u64(h, *v as u64);
    }
    println!(
        "RESULT version={} program={} mode={} items={} workers={} checksum={:016x}",
        VERSION, PROGRAM, mode, n, workers_n, h
    );
}