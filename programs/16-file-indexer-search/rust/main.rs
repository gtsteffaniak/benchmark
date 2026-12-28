use std::collections::HashMap;
use std::env;
use std::fs::{read_dir, read_to_string, File};
use std::io::{BufRead, BufReader};

const PROGRAM: &str = "16-file-indexer-search";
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
    for a in &args {
        if let Some(m) = a.strip_prefix("--mode=") { mode = m.to_string(); }
    }
    if mode != "verify" && mode != "bench" { mode = "verify".into(); }
    let mut max_files = if mode == "bench" { 2000 } else { 50 };
    let mut max_q = if mode == "bench" { 500 } else { 25 };
    let corpus_env = env::var("BENCH_FIXTURE").unwrap_or_default();
    let use_bench_gen = mode == "bench" && corpus_env.is_empty();
    let corpus = if corpus_env.is_empty() && mode == "verify" {
        "../fixtures/corpus-tiny".to_string()
    } else {
        corpus_env
    };
    let qpath = if mode == "verify" {
        "../fixtures/queries-tiny.txt".to_string()
    } else {
        String::new()
    };
    if let Some(v) = workload_usize("files") { max_files = v; }
    if let Some(v) = workload_usize("queries") { max_q = v; }

    let mut index: HashMap<String, usize> = HashMap::new();
    let file_count = if use_bench_gen {
        for doc_id in 0..max_files {
            let doc = (0..40)
                .map(|j| format!("term{}", (doc_id + j) % 2000))
                .collect::<Vec<_>>()
                .join(" ");
            for tok in doc.split_whitespace() {
                *index.entry(tok.to_string()).or_insert(0) += 1;
            }
        }
        max_files
    } else {
        let mut names: Vec<String> = read_dir(&corpus)
            .unwrap()
            .filter_map(|e| e.ok())
            .filter(|e| e.path().is_file())
            .map(|e| e.file_name().to_string_lossy().into_owned())
            .collect();
        names.sort();
        if names.len() > max_files { names.truncate(max_files); }
        for name in &names {
            let path = format!("{}/{}", corpus, name);
            let data = read_to_string(&path).unwrap_or_default();
            for tok in data.to_lowercase().split_whitespace() {
                *index.entry(tok.to_string()).or_insert(0) += 1;
            }
        }
        names.len()
    };

    let mut h = FNV_OFFSET;
    if use_bench_gen {
        for qi in 0..max_q {
            let q = format!("term{}", qi % 2000).to_lowercase();
            let mut score = 0usize;
            for t in q.split_whitespace() {
                score += *index.get(t).unwrap_or(&0);
            }
            h = fnv1a64_bytes(q.as_bytes());
            h = fnv1a64_u64(h, score as u64);
        }
    } else {
        let qf = File::open(&qpath).expect("queries");
        let reader = BufReader::new(qf);
        for (i, line) in reader.lines().flatten().enumerate() {
            if i >= max_q { break; }
            let q = line.trim().to_lowercase();
            let mut score = 0usize;
            for t in q.split_whitespace() {
                score += *index.get(t).unwrap_or(&0);
            }
            h = fnv1a64_bytes(q.as_bytes());
            h = fnv1a64_u64(h, score as u64);
        }
    }
    println!(
        "RESULT version={} program={} mode={} files={} queries={} checksum={:016x}",
        VERSION, PROGRAM, mode, file_count, max_q, h
    );
}