use std::collections::HashMap;
use std::env;
use std::fs::File;
use std::io::{BufRead, BufReader};

const PROGRAM: &str = "11-lru-cache-sim";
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
    if end == 0 {
        return None;
    }
    rest[..end].parse().ok()
}

struct Lru {
    cap: usize,
    keys: Vec<String>,
    map: HashMap<String, String>,
}

impl Lru {
    fn new(cap: usize) -> Self {
        Self {
            cap,
            keys: Vec::new(),
            map: HashMap::new(),
        }
    }
    fn get(&mut self, k: &str) -> Option<String> {
        if !self.map.contains_key(k) {
            return None;
        }
        let v = self.map.get(k).unwrap().clone();
        if let Some(i) = self.keys.iter().position(|x| x == k) {
            self.keys.remove(i);
        }
        self.keys.push(k.to_string());
        Some(v)
    }
    fn put(&mut self, k: &str, v: &str) -> Option<String> {
        if self.map.contains_key(k) {
            self.map.insert(k.to_string(), v.to_string());
            if let Some(i) = self.keys.iter().position(|x| x == k) {
                self.keys.remove(i);
            }
            self.keys.push(k.to_string());
            return None;
        }
        self.map.insert(k.to_string(), v.to_string());
        self.keys.push(k.to_string());
        if self.keys.len() > self.cap {
            let ev = self.keys.remove(0);
            self.map.remove(&ev);
            return Some(ev);
        }
        None
    }
    fn order(&self) -> String {
        self.keys.join(",")
    }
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
    let (mut capacity, mut limit) = if mode == "bench" {
        (256, 2_000_000)
    } else {
        (256, 50_000)
    };
    let use_bench_gen = mode == "bench" && fixture.is_empty();
    if fixture.is_empty() && mode == "verify" {
        fixture = "../fixtures/ops-tiny.txt".into();
    }
    if let Some(v) = workload_usize("capacity") {
        capacity = v;
    }
    if let Some(v) = workload_usize("ops") {
        limit = v;
    }

    let mut cache = Lru::new(capacity);
    let mut hits = 0usize;
    let mut evictions = 0usize;
    let mut h = FNV_OFFSET;
    let mut apply = |line: String| {
        let fields: Vec<&str> = line.split_whitespace().collect();
        if fields.is_empty() {
            return;
        }
        match fields[0] {
            "PUT" if fields.len() >= 3 => {
                if let Some(ev) = cache.put(fields[1], fields[2]) {
                    evictions += 1;
                    h = fnv1a64_bytes(ev.as_bytes());
                }
            }
            "GET" if fields.len() >= 2 => {
                if let Some(v) = cache.get(fields[1]) {
                    hits += 1;
                    h = fnv1a64_bytes(v.as_bytes());
                }
            }
            _ => {}
        }
    };
    if use_bench_gen {
        for op in 0..limit {
            let line = if op % 3 == 0 {
                format!("PUT k{op} {op}")
            } else {
                format!("GET k{}", (op * 7) % 512)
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
    h = fnv1a64_bytes(cache.order().as_bytes());
    h = fnv1a64_u64(h, hits as u64);
    h = fnv1a64_u64(h, evictions as u64);
    println!(
        "RESULT version={} program={} mode={} ops={} hits={} evictions={} checksum={:016x}",
        VERSION, PROGRAM, mode, limit, hits, evictions, h
    );
}