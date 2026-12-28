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

fn gen(n: usize, seed: i64) -> Vec<Vec<i64>> {
    let mut a = vec![vec![0i64; n]; n];
    for i in 0..n {
        for j in 0..n {
            a[i][j] = ((i as i64) * seed + (j as i64)) % 9973;
        }
    }
    a
}

fn mul(a: &[Vec<i64>], b: &[Vec<i64>], n: usize) -> Vec<Vec<i64>> {
    let mut c = vec![vec![0i64; n]; n];
    for i in 0..n {
        for k in 0..n {
            let aik = a[i][k];
            if aik == 0 {
                continue;
            }
            for j in 0..n {
                c[i][j] += aik * b[k][j];
            }
        }
    }
    c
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
    let mut n: i64 = if mode == "bench" { 600 } else { 64 };
    if let Some(v) = workload_i64("size") {
        n = v;
    }
    let nn = n as usize;
    let a = gen(nn, 3);
    let b = gen(nn, 7);
    let c = mul(&a, &b, nn);
    let mut h = FNV_OFFSET;
    let mut sum: i64 = 0;
    for i in 0..nn {
        for j in 0..nn {
            let v = c[i][j];
            sum += v;
            if (i + j) % 11 == 0 {
                h = fnv1a64_u64(h, v as u64);
            }
        }
    }
    h = fnv1a64_u64(h, sum as u64);
    println!(
        "RESULT version=1 program=06-matrix-mul mode={} size={} checksum={:016x}",
        mode, n, h
    );
}
