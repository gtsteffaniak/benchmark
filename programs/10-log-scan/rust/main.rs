use std::collections::HashMap;
use std::env;
use std::fs::File;
use std::io::{BufRead, BufReader};

const PROGRAM: &str = "10-log-scan";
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
    let rest = raw[idx + pat.len()..].trim_start();
    let rest = rest.strip_prefix(':')?.trim_start();
    let mut end = 0;
    let bytes = rest.as_bytes();
    while end < bytes.len() && bytes[end].is_ascii_digit() {
        end += 1;
    }
  if end == 0 {
        return None;
    }
    rest[..end].parse().ok()
}

fn parse_config(args: &[String]) -> (String, String, usize, usize) {
    let mut mode = "verify".to_string();
    let mut fixture = env::var("BENCH_FIXTURE").unwrap_or_default();
    for a in args {
        if let Some(m) = a.strip_prefix("--mode=") {
            mode = m.to_string();
        } else if !a.starts_with('-') && fixture.is_empty() {
            fixture = a.clone();
        }
    }
    if mode != "verify" && mode != "bench" {
        mode = "verify".to_string();
    }
    let (mut lines, topk) = if mode == "bench" { (200000usize, 10usize) } else { (5000, 10) };
    if fixture.is_empty() && mode == "verify" {
        fixture = "../fixtures/access-tiny.log".to_string();
    }
    if let Some(v) = workload_usize("lines") {
        lines = v;
    }
    if let Some(v) = workload_usize("topk") {
        let _ = v;
    }
    (mode, fixture, lines, topk)
}

fn gen_log_line(i: usize) -> String {
    let r = i % 20;
    let v = if r == 17 {
        0
    } else if r > 17 {
        r - 17
    } else {
        r
    };
    let methods = ["GET", "POST", "PUT", "DELETE"];
    let status = if i % 17 == 0 { 404 } else { 200 };
    format!(
        "2024-06-01T12:00:{:02}Z {} /api/v{v}/item/{r} {status} {} {}",
        i % 60,
        methods[i % 4],
        1024 + (i % 200),
        (11 + 37 * i) % 500
    )
}

fn p95_nearest_rank(samples: &[i64]) -> i64 {
    if samples.is_empty() {
        return 0;
    }
    let mut s = samples.to_vec();
    s.sort_unstable();
    let n = s.len();
    let k = (95 * n + 99) / 100;
    let k = if k < 1 { 1 } else { k };
    s[k - 1]
}

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let (mode, fixture, limit, topk) = parse_config(&args);
    let use_bench_gen = mode == "bench" && fixture.is_empty();
    let mut lats = Vec::new();
    let mut counts: HashMap<String, usize> = HashMap::new();
    let mut status200 = 0usize;
    let mut ingest = |line: String| {
        let parts: Vec<&str> = line.split_whitespace().collect();
        if parts.len() < 6 {
            return;
        }
        let path = parts[2].to_string();
        let status: i64 = parts[3].parse().unwrap_or(0);
        let lat: i64 = parts[5].parse().unwrap_or(0);
        lats.push(lat);
        if status == 200 {
            status200 += 1;
        }
        *counts.entry(path).or_insert(0) += 1;
    };
    if use_bench_gen {
        for i in 0..limit {
            ingest(gen_log_line(i));
        }
    } else {
        let f = File::open(&fixture).expect("open fixture");
        let reader = BufReader::new(f);
        for (i, line) in reader.lines().flatten().enumerate() {
            if i >= limit {
                break;
            }
            ingest(line);
        }
    }
    let mut top: Vec<(String, usize)> = counts.into_iter().collect();
    top.sort_by(|a, b| b.1.cmp(&a.1).then_with(|| a.0.cmp(&b.0)));
    if top.len() > topk {
        top.truncate(topk);
    }
    let p95 = p95_nearest_rank(&lats);
    let mut h = FNV_OFFSET;
    h = fnv1a64_u64(h, lats.len() as u64);
    h = fnv1a64_u64(h, status200 as u64);
    h = fnv1a64_u64(h, p95 as u64);
    for (path, c) in top {
        h = fnv1a64_bytes(path.as_bytes());
        h = fnv1a64_u64(h, c as u64);
    }
    println!(
        "RESULT version={} program={} mode={} lines={} status200={} p95_ms={} checksum={:016x}",
        VERSION, PROGRAM, mode, lats.len(), status200, p95, h
    );
}