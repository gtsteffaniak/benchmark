use std::env;

const FNV_OFFSET: u64 = 0xcbf29ce484222325;
const FNV_PRIME: u64 = 0x100000001b3;

fn fnv1a64_u64(mut h: u64, x: u64) -> u64 {
    h ^= x;
    let mut shift = 0;
    while shift < 64 {
        let b = ((x >> shift) & 0xff) as u8;
        h ^= b as u64;
        h = h.wrapping_mul(FNV_PRIME);
        shift += 8;
    }
    h
}

fn workload_i64(key: &str) -> Option<i64> {
    let raw = env::var("BENCH_WORKLOAD").ok()?;
    if raw.is_empty() {
        return None;
    }
    let pat = format!("\"{}\"", key);
    let idx = raw.find(&pat)?;
    let rest = raw[idx + pat.len()..].trim_start();
    let rest = rest.strip_prefix(':')?.trim_start();
    let mut end = 0;
    let bytes = rest.as_bytes();
    if end < bytes.len() && (bytes[end] == b'-' || bytes[end] == b'+') {
        end += 1;
    }
    while end < bytes.len() && (bytes[end].is_ascii_digit() || bytes[end] == b'.') {
        end += 1;
    }
    if end == 0 {
        return None;
    }
    rest[..end].parse::<f64>().ok().map(|v| v as i64)
}

fn sieve(limit: usize) -> (i32, u64) {
    if limit < 2 {
        return (0, FNV_OFFSET);
    }
    let mut flags = vec![1u8; limit];
    flags[0] = 0;
    flags[1] = 0;
    let mut h = FNV_OFFSET;
    let mut count = 0i32;
    for i in 2..limit {
        if flags[i] == 0 {
            continue;
        }
        count += 1;
        h = fnv1a64_u64(h, i as u64);
        let mut j = i + i;
        while j < limit {
            flags[j] = 0;
            j += i;
        }
    }
    (count, h)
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
        mode = "verify".to_string();
    }
    let mut limit: i64 = if mode == "bench" { 50_000_000 } else { 1_000_000 };
    if let Some(v) = workload_i64("limit") {
        limit = v;
    }
    let (primes, h) = sieve(limit as usize);
    println!(
        "RESULT version=1 program=04-primes-sieve mode={} limit={} primes={} checksum={:016x}",
        mode, limit, primes, h
    );
}
