use std::cmp::Reverse;
use std::collections::BinaryHeap;
use std::env;

const FNV_OFFSET: u64 = 0xcbf29ce484222325;
const FNV_PRIME: u64 = 0x100000001b3;
const INF: i64 = 1_000_000_000_000_000_000;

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

fn lcg(state: &mut u64) -> u64 {
    *state = state.wrapping_mul(6364136223846793005).wrapping_add(1442695040888963407);
    *state
}

fn build_graph(nodes: usize) -> (Vec<Vec<(usize, i64)>>, i32) {
    let mut adj = vec![Vec::new(); nodes];
    let mut state = nodes as u64;
    let mut edges = 0i32;
    for u in 0..nodes {
        let k = 3 + (lcg(&mut state) % 4) as usize;
        for _ in 0..k {
            let v = (u + 1 + (lcg(&mut state) % ((nodes as u64) - 1)) as usize) % nodes;
            let w = 1 + (lcg(&mut state) % 1000) as i64;
            adj[u].push((v, w));
            edges += 1;
        }
    }
    (adj, edges)
}

fn dijkstra(adj: &[Vec<(usize, i64)>], src: usize) -> Vec<i64> {
    let n = adj.len();
    let mut dist = vec![INF; n];
    dist[src] = 0;
    let mut heap = BinaryHeap::new();
    heap.push(Reverse((0i64, src)));
    while let Some(Reverse((d, u))) = heap.pop() {
        if d != dist[u] {
            continue;
        }
        for &(v, w) in &adj[u] {
            let nd = d + w;
            if nd < dist[v] {
                dist[v] = nd;
                heap.push(Reverse((nd, v)));
            }
        }
    }
    dist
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
    let mut nodes: i64 = if mode == "bench" { 100000 } else { 2000 };
    if let Some(v) = workload_i64("nodes") {
        nodes = v;
    }
    let (adj, edges) = build_graph(nodes as usize);
    let dist = dijkstra(&adj, 0);
    let mut reach = 0i32;
    let mut h = FNV_OFFSET;
    for (i, &d) in dist.iter().enumerate() {
        if d < INF {
            reach += 1;
            h = fnv1a64_u64(h, ((i as u64) << 32) | (d as u64));
        }
    }
    println!(
        "RESULT version=1 program=07-graph-dijkstra mode={} nodes={} edges={} reachable={} checksum={:016x}",
        mode, nodes, edges, reach, h
    );
}
