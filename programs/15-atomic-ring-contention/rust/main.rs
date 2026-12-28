use std::env;
use std::sync::{Arc, Mutex};
use std::thread;
use std::time::Duration;

const PROGRAM: &str = "15-atomic-ring-contention";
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

struct Ring {
    inner: Mutex<Vec<i32>>,
    cap: usize,
}

impl Ring {
    fn try_push(&self, v: i32) -> bool {
        let mut g = self.inner.lock().unwrap();
        if g.len() >= self.cap {
            return false;
        }
        g.push(v);
        true
    }
    fn try_pop(&self) -> Option<i32> {
        let mut g = self.inner.lock().unwrap();
        if g.is_empty() {
            return None;
        }
        Some(g.remove(0))
    }
}

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let mut mode = "verify".to_string();
    for a in &args {
        if let Some(m) = a.strip_prefix("--mode=") { mode = m.to_string(); }
    }
    if mode != "verify" && mode != "bench" { mode = "verify".into(); }
    let (mut transfers, mut producers, mut consumers, mut capacity) =
        if mode == "bench" { (5_000_000, 4, 4, 4096) } else { (100_000, 2, 2, 1024) };
    if let Some(v) = workload_usize("transfers") { transfers = v; }
    if let Some(v) = workload_usize("producers") { producers = v; }
    if let Some(v) = workload_usize("consumers") { consumers = v; }
    if let Some(v) = workload_usize("capacity") { capacity = v; }

    let ring = Arc::new(Ring {
        inner: Mutex::new(Vec::new()),
        cap: capacity,
    });
    let collected = Arc::new(Mutex::new(Vec::new()));
    let mut handles = Vec::new();
    for pi in 0..producers {
        let n = transfers / producers + if pi < transfers % producers { 1 } else { 0 };
        let r = Arc::clone(&ring);
        handles.push(thread::spawn(move || {
            for i in 0..n {
                let val = (i as i32) * 17 + 3;
                while !r.try_push(val) {
                    thread::sleep(Duration::from_micros(10));
                }
            }
        }));
    }
    for ci in 0..consumers {
        let n = transfers / consumers + if ci < transfers % consumers { 1 } else { 0 };
        let r = Arc::clone(&ring);
        let col = Arc::clone(&collected);
        handles.push(thread::spawn(move || {
            let mut got = 0;
            while got < n {
                if let Some(item) = r.try_pop() {
                    got += 1;
                    col.lock().unwrap().push(item);
                } else {
                    thread::sleep(Duration::from_micros(10));
                }
            }
        }));
    }
    for h in handles { h.join().unwrap(); }
    let mut items = collected.lock().unwrap().clone();
    items.sort_unstable();
    let mut h = FNV_OFFSET;
    for item in items {
        h = fnv1a64_u64(h, item as u64);
    }
    println!(
        "RESULT version={} program={} mode={} transfers={} producers={} consumers={} checksum={:016x}",
        VERSION, PROGRAM, mode, transfers, producers, consumers, h
    );
}