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

struct Node {
    val: i32,
    left: Option<Box<Node>>,
    right: Option<Box<Node>>,
}

fn make_tree(depth: i32, val: i32) -> Option<Box<Node>> {
    if depth <= 0 {
        return None;
    }
    Some(Box::new(Node {
        val,
        left: make_tree(depth - 1, val * 2 + 1),
        right: make_tree(depth - 1, val * 2 + 2),
    }))
}

fn walk(n: &Option<Box<Node>>, mut h: u64) -> (u64, i32) {
    match n {
        None => (h, 0),
        Some(nd) => {
            h = fnv1a64_u64(h, nd.val as u64);
            let (h2, l) = walk(&nd.left, h);
            let (h3, r) = walk(&nd.right, h2);
            (h3, 1 + l + r)
        }
    }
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
    let mut depth: i32 = if mode == "bench" { 18 } else { 12 };
    if let Some(v) = workload_i64("depth") {
        depth = v as i32;
    }
    let root = make_tree(depth, 0);
    let (h, nodes) = walk(&root, FNV_OFFSET);
    println!(
        "RESULT version=1 program=03-binary-trees mode={} depth={} nodes={} checksum={:016x}",
        mode, depth, nodes, h
    );
}
