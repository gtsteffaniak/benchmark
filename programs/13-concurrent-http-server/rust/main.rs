use std::env;
use std::io::{Read, Write};
use std::net::{SocketAddr, TcpListener, TcpStream};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Arc;
use std::thread;
use std::time::Duration;

const PROGRAM: &str = "13-concurrent-http-server";
const VERSION: u32 = 1;
const FNV_OFFSET: u64 = 0xcbf29ce484222325;
const FNV_PRIME: u64 = 0x100000001b3;
const RESP: &[u8] = b"HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok";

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

fn handle_conn(mut stream: TcpStream) {
    let _ = stream.set_read_timeout(Some(Duration::from_secs(5)));
    let mut buf = [0u8; 4096];
    let _ = stream.read(&mut buf);
    let _ = stream.write_all(RESP);
}

fn client_task(addr: SocketAddr, count: usize) -> (usize, u64) {
    let mut h = FNV_OFFSET;
    let mut ok = 0usize;
    for _ in 0..count {
        let Ok(mut s) = TcpStream::connect_timeout(&addr, Duration::from_secs(5)) else {
            continue;
        };
        let _ = s.write_all(b"GET /bench HTTP/1.1\r\nHost: localhost\r\n\r\n");
        let mut data = [0u8; 256];
        let n = s.read(&mut data).unwrap_or(0);
        let data = &data[..n];
        if data.windows(2).any(|w| w == b"ok") {
            ok += 1;
        }
        h = fnv1a64_bytes(data);
    }
    (ok, h)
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
        mode = "verify".into();
    }
    let (mut clients, mut requests) = if mode == "bench" {
        (32, 4000)
    } else {
        (8, 200)
    };
    if let Some(v) = workload_usize("clients") {
        clients = v;
    }
    if let Some(v) = workload_usize("requests") {
        requests = v;
    }
    let per = requests / clients;
    let extra = requests % clients;

    let listener = TcpListener::bind("127.0.0.1:0").expect("listen");
    let addr = listener.local_addr().unwrap();
    listener.set_nonblocking(true).ok();
    let stop = Arc::new(AtomicBool::new(false));
    let stop_srv = Arc::clone(&stop);
    let srv = thread::spawn(move || {
        while !stop_srv.load(Ordering::Relaxed) {
            match listener.accept() {
                Ok((stream, _)) => {
                    thread::spawn(|| handle_conn(stream));
                }
                Err(_) => thread::sleep(Duration::from_millis(1)),
            }
        }
    });

    let mut handles = Vec::new();
    let mut results = vec![(0usize, 0u64); clients];
    for i in 0..clients {
        let nreq = per + if i < extra { 1 } else { 0 };
        handles.push(thread::spawn(move || client_task(addr, nreq)));
    }
    for (i, h) in handles.into_iter().enumerate() {
        results[i] = h.join().unwrap();
    }
    stop.store(true, Ordering::Relaxed);
    let _ = srv.join();

    let total_ok: usize = results.iter().map(|r| r.0).sum();
    let mut h = FNV_OFFSET;
    for (ok, hh) in results {
        h = fnv1a64_u64(h, ok as u64);
        h ^= hh;
    }
    println!(
        "RESULT version={} program={} mode={} clients={} requests={} ok={} checksum={:016x}",
        VERSION, PROGRAM, mode, clients, requests, total_ok, h
    );
}