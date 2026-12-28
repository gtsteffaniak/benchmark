use std::collections::HashMap;
use std::env;
use std::fs::File;
use std::io::{BufRead, BufReader};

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

fn fnv1a64_str(mut h: u64, s: &str) -> u64 {
    for &b in s.as_bytes() {
        h ^= b as u64;
        h = h.wrapping_mul(FNV_PRIME);
    }
    h
}

fn parse_csv_line(line: &str) -> Vec<String> {
    let mut fields = Vec::new();
    let mut cur = String::new();
    let mut chars = line.chars().peekable();
    let mut in_quotes = false;
    while let Some(c) = chars.next() {
        if in_quotes {
            if c == '"' {
                if chars.peek() == Some(&'"') {
                    chars.next();
                    cur.push('"');
                } else {
                    in_quotes = false;
                }
            } else {
                cur.push(c);
            }
        } else if c == '"' {
            in_quotes = true;
        } else if c == ',' {
            fields.push(cur);
            cur = String::new();
        } else {
            cur.push(c);
        }
    }
    fields.push(cur);
    fields
}

fn workload_parse_ok() {
    let _ = env::var("BENCH_WORKLOAD");
}

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let mut mode = "verify".to_string();
    let mut fixture = env::var("BENCH_FIXTURE").unwrap_or_default();
    for a in &args {
        if let Some(m) = a.strip_prefix("--mode=") {
            mode = m.to_string();
        } else if !a.is_empty() && !a.starts_with('-') && fixture.is_empty() {
            fixture = a.clone();
        }
    }
    if mode != "verify" && mode != "bench" {
        mode = "verify".to_string();
    }
    if fixture.is_empty() {
        fixture = if mode == "verify" {
            "../fixtures/data-tiny.csv".to_string()
        } else {
            "../fixtures/data-full.csv".to_string()
        };
    }
    workload_parse_ok();

    let file = File::open(&fixture).unwrap_or_else(|e| {
        eprintln!("open: {}", e);
        std::process::exit(1);
    });
    let reader = BufReader::new(file);
    let mut sums: HashMap<String, i64> = HashMap::new();
    let mut counts: HashMap<String, i64> = HashMap::new();
    let mut data_rows = 0i32;
    let mut first = true;
    for line in reader.lines() {
        let mut line = match line {
            Ok(l) => l,
            Err(_) => break,
        };
        if line.ends_with('\r') {
            line.pop();
        }
        if first {
            first = false;
            continue;
        }
        if line.is_empty() {
            continue;
        }
        let row = parse_csv_line(&line);
        if row.len() < 2 {
            continue;
        }
        data_rows += 1;
        let cat = row[0].clone();
        let val: i64 = row[1].parse().unwrap_or(0);
        *sums.entry(cat.clone()).or_insert(0) += val;
        *counts.entry(cat).or_insert(0) += 1;
    }
    let mut keys: Vec<String> = sums.keys().cloned().collect();
    keys.sort();
    let mut h = FNV_OFFSET;
    for cat in &keys {
        h = fnv1a64_str(h, cat);
        h = fnv1a64_u64(h, sums[cat] as u64);
        h = fnv1a64_u64(h, counts[cat] as u64);
    }
    println!(
        "RESULT version=1 program=09-csv-aggregation mode={} rows={} groups={} checksum={:016x}",
        mode,
        data_rows,
        keys.len(),
        h
    );
}
