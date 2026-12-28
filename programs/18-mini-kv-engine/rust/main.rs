use std::collections::HashMap;
use std::env;
use std::fs::File;
use std::io::{BufRead, BufReader};

const PROGRAM: &str = "18-mini-kv-engine";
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

fn fnv1a64_bytes(data: &[u8]) -> u64 {
    let mut h = FNV_OFFSET;
    for &b in data {
        h ^= b as u64;
        h = h.wrapping_mul(FNV_PRIME);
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

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let mut mode = "verify".to_string();
    let mut fixture = env::var("BENCH_FIXTURE").unwrap_or_default();
    for a in &args {
        if let Some(m) = a.strip_prefix("--mode=") {
            mode = m.to_string();
        } else if !a.starts_with('-') && fixture.is_empty() {
            fixture = a.clone();
        }
    }
    if mode != "verify" && mode != "bench" {
        mode = "verify".into();
    }
    let mut limit = if mode == "bench" { 500_000 } else { 10_000 };
    let use_bench_gen = mode == "bench" && fixture.is_empty();
    if fixture.is_empty() && mode == "verify" {
        fixture = "../fixtures/wal-tiny.txt".into();
    }
    if let Some(v) = workload_usize("ops") {
        limit = v;
    }

    let mut store: HashMap<String, String> = HashMap::new();
    let mut h = FNV_OFFSET;
    let mut apply = |line: String| {
        let parts: Vec<&str> = line.split_whitespace().collect();
        if parts.is_empty() {
            return;
        }
        match parts[0] {
            "PUT" if parts.len() >= 3 => {
                store.insert(parts[1].to_string(), parts[2].to_string());
            }
            "GET" if parts.len() >= 2 => {
                let val = store.get(parts[1]).cloned().unwrap_or_default();
                h = fnv1a64_bytes(val.as_bytes());
            }
            "DEL" if parts.len() >= 2 => {
                store.remove(parts[1]);
            }
            _ => {}
        }
    };
    if use_bench_gen {
        for op in 0..limit {
            let line = match op % 3 {
                0 => format!("PUT key{op} {op}"),
                1 => format!("GET key{op}"),
                _ => format!("DEL key{op}"),
            };
            apply(line);
        }
    } else {
        let f = File::open(&fixture).expect("open");
        let reader = BufReader::new(f);
        for (i, line) in reader.lines().flatten().enumerate() {
            if i >= limit {
                break;
            }
            apply(line);
        }
    }
    if store.len() > 1024 {
        let mut keys: Vec<String> = store.keys().cloned().collect();
        keys.sort();
        for k in keys.iter().take(keys.len().saturating_sub(512)) {
            store.remove(k);
        }
    }
    let mut keys: Vec<String> = store.keys().cloned().collect();
    keys.sort();
    let order = keys.join(",");
    h = fnv1a64_bytes(order.as_bytes());
    h = fnv1a64_u64(h, store.len() as u64);
    println!(
        "RESULT version={} program={} mode={} ops={} keys={} checksum={:016x}",
        VERSION, PROGRAM, mode, limit, store.len(), h
    );
}