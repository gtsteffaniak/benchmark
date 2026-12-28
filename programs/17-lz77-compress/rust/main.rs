use std::env;
use std::fs::File;
use std::io::Read;

const PROGRAM: &str = "17-lz77-compress";
const VERSION: u32 = 1;
const FNV_OFFSET: u64 = 0xcbf29ce484222325;
const FNV_PRIME: u64 = 0x100000001b3;
const WINDOW: usize = 4096;
const LOOK: usize = 16;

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

fn compress(data: &[u8]) -> Vec<u8> {
    let mut out = Vec::new();
    let mut i = 0usize;
    while i < data.len() {
        let mut best_len = 0usize;
        let mut best_dist = 0usize;
        let start = i.saturating_sub(WINDOW);
        for j in start..i {
            let mut length = 0usize;
            while length < LOOK && i + length < data.len() && data[j + length] == data[i + length] {
                length += 1;
            }
            if length > best_len {
                best_len = length;
                best_dist = i - j;
            }
        }
        if best_len >= 3 {
            out.push(((best_dist >> 8) & 0xff) as u8);
            out.push((best_dist & 0xff) as u8);
            out.push(best_len as u8);
            i += best_len;
        } else {
            out.push(0);
            out.push(data[i]);
            i += 1;
        }
    }
    out
}

fn decompress(comp: &[u8], orig_len: usize) -> Vec<u8> {
    let mut out = Vec::with_capacity(orig_len);
    let mut i = 0usize;
    while i < comp.len() && out.len() < orig_len {
        if comp[i] == 0 {
            out.push(comp[i + 1]);
            i += 2;
        } else {
            let dist = ((comp[i] as usize) << 8) | comp[i + 1] as usize;
            let ln = comp[i + 2] as usize;
            i += 3;
            let mut pos = out.len() - dist;
            for _ in 0..ln {
                out.push(out[pos]);
                pos += 1;
            }
        }
    }
    out
}

fn crc32_ieee(data: &[u8]) -> u32 {
    let mut crc = 0xffff_ffffu32;
    for &b in data {
        crc ^= b as u32;
        for _ in 0..8 {
            if crc & 1 != 0 {
                crc = (crc >> 1) ^ 0xedb8_8320;
            } else {
                crc >>= 1;
            }
        }
    }
    !crc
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
    let mut maxb = if mode == "bench" { 20_971_520 } else { 524_288 };
    let use_bench_gen = mode == "bench" && fixture.is_empty();
    if fixture.is_empty() && mode == "verify" {
        fixture = "../fixtures/payload-tiny.bin".into();
    }
    if let Some(v) = workload_usize("max_bytes") {
        maxb = v;
    }
    let data = if use_bench_gen {
        let mut v = 0x11u8;
        let mut out = vec![0u8; maxb];
        for b in &mut out {
            *b = v;
            v = v.wrapping_add(131);
        }
        out
    } else {
        let mut f = File::open(&fixture).expect("open");
        let mut data = vec![0u8; maxb];
        let n = f.read(&mut data).unwrap_or(0);
        data.truncate(n);
        data
    };
    let comp = compress(&data);
    let back = decompress(&comp, data.len());
    if back != data {
        std::process::exit(2);
    }
    let crc = crc32_ieee(&data);
    let ratio = (comp.len() * 1_000_000) / data.len().max(1);
    let mut h = FNV_OFFSET;
    h = fnv1a64_u64(h, data.len() as u64);
    h = fnv1a64_u64(h, comp.len() as u64);
    h = fnv1a64_u64(h, crc as u64);
    println!(
        "RESULT version={} program={} mode={} bytes={} ratio_ppm={} crc32={:08x} checksum={:016x}",
        VERSION, PROGRAM, mode, data.len(), ratio, crc, h
    );
}