use std::env;
use std::sync::{Arc, Mutex};
use std::thread;

const PROGRAM: &str = "14-parallel-merge-sort";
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

fn gen(n: usize) -> Vec<u64> {
    let mut x: u64 = 0xdeadbeef;
    let mut arr = Vec::with_capacity(n);
    for _ in 0..n {
        x = x.wrapping_mul(6364136223846793005).wrapping_add(1);
        arr.push(x);
    }
    arr
}

fn merge(a: &[u64], b: &[u64]) -> Vec<u64> {
    let mut out = Vec::with_capacity(a.len() + b.len());
    let (mut i, mut j) = (0usize, 0usize);
    while i < a.len() && j < b.len() {
        if a[i] <= b[j] {
            out.push(a[i]);
            i += 1;
        } else {
            out.push(b[j]);
            j += 1;
        }
    }
    out.extend_from_slice(&a[i..]);
    out.extend_from_slice(&b[j..]);
    out
}

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let mut mode = "verify".to_string();
    for a in &args {
        if let Some(m) = a.strip_prefix("--mode=") { mode = m.to_string(); }
    }
    if mode != "verify" && mode != "bench" { mode = "verify".into(); }
    let mut n = if mode == "bench" { 5_000_000 } else { 100_000 };
    let mut w = 4usize;
    if let Some(v) = workload_usize("count") { n = v; }
    if let Some(v) = workload_usize("workers") { w = v; }

    let data = gen(n);
    let step = (n + w - 1) / w;
    let mut parts: Vec<Vec<u64>> = Vec::new();
    let mut i = 0;
    while i < n {
        let end = (i + step).min(n);
        parts.push(data[i..end].to_vec());
        i = end;
    }
    let parts = Arc::new(Mutex::new(parts));
    let np = {
        let g = parts.lock().unwrap();
        g.len()
    };
    let mut handles = Vec::new();
    for pi in 0..np {
        let c = Arc::clone(&parts);
        handles.push(thread::spawn(move || {
            let mut g = c.lock().unwrap();
            g[pi].sort_unstable();
        }));
    }
    for h in handles {
        h.join().unwrap();
    }
    let mut cur = parts.lock().unwrap().clone();

    while cur.len() > 1 {
        let mut nxt = Vec::new();
        let mut j = 0;
        while j < cur.len() {
            if j + 1 < cur.len() {
                nxt.push(merge(&cur[j], &cur[j + 1]));
                j += 2;
            } else {
                nxt.push(cur[j].clone());
                j += 1;
            }
        }
        cur = nxt;
    }
    let sorted = &cur[0];
    for k in 1..sorted.len() {
        if sorted[k - 1] > sorted[k] { std::process::exit(2); }
    }
    let mut h = FNV_OFFSET;
    let stride = (sorted.len() / 1000).max(1);
    let mut j = 0;
    while j < sorted.len() {
        h = fnv1a64_u64(h, sorted[j]);
        j += stride;
    }
    h = fnv1a64_u64(h, sorted.len() as u64);
    println!("RESULT version={} program={} mode={} count={} workers={} checksum={:016x}", VERSION, PROGRAM, mode, n, w, h);
}