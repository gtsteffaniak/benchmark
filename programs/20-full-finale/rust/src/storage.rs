use crate::fnv;
use std::collections::HashMap;
use std::sync::Mutex;

pub struct Lru {
    cap: usize,
    order: Vec<String>,
    data: HashMap<String, i32>,
}

impl Lru {
    pub fn new(cap: usize) -> Self {
        Lru {
            cap,
            order: Vec::new(),
            data: HashMap::new(),
        }
    }

    pub fn put(&mut self, k: &str, v: i32) {
        if !self.data.contains_key(k) {
            self.order.push(k.to_string());
        }
        self.data.insert(k.to_string(), v);
        while self.order.len() > self.cap {
            let del = self.order.remove(0);
            self.data.remove(&del);
        }
    }

    pub fn sum(&self) -> i64 {
        self.data.values().map(|v| *v as i64).sum()
    }
}

pub struct Engine {
    inner: Mutex<EngineInner>,
}

struct EngineInner {
    wal: Vec<u8>,
    keys: HashMap<i32, u64>,
    stats: u64,
}

impl Engine {
    pub fn new() -> Self {
        Engine {
            inner: Mutex::new(EngineInner {
                wal: Vec::new(),
                keys: HashMap::new(),
                stats: 0,
            }),
        }
    }

    pub fn replay(&self, seed: &[u8]) {
        let mut g = self.inner.lock().unwrap();
        g.wal = compress_lz(seed);
        g.stats = crc32_ieee(&g.wal) as u64;
    }

    pub fn record(&self, job: i32, hash: u64) {
        let mut g = self.inner.lock().unwrap();
        g.keys.insert(job, hash);
        g.stats = fnv::u64(g.stats, hash);
    }

    pub fn stats(&self) -> u64 {
        self.inner.lock().unwrap().stats
    }
}

fn crc32_ieee(data: &[u8]) -> u32 {
    let mut crc: u32 = 0xffffffff;
    for &b in data {
        crc ^= b as u32;
        for _ in 0..8 {
            let mask = (!(crc & 1)).wrapping_add(1);
            crc = (crc >> 1) ^ (0xedb88320 & mask);
        }
    }
    !crc
}

fn compress_lz(input: &[u8]) -> Vec<u8> {
    if input.len() < 4 {
        return input.to_vec();
    }
    let n = input.len();
    let mut out = Vec::with_capacity(n + 4);
    out.push(((n >> 24) & 0xff) as u8);
    out.push(((n >> 16) & 0xff) as u8);
    out.push(((n >> 8) & 0xff) as u8);
    out.push((n & 0xff) as u8);
    let mut i = 0;
    while i < n {
        let mut best_off = 0usize;
        let mut best_len = 0usize;
        let mut off = 1usize;
        while off <= 255 && i >= off {
            let mut ln = 0usize;
            while i + ln < n && input[i - off + ln] == input[i + ln] && ln < 255 {
                ln += 1;
            }
            if ln > best_len {
                best_len = ln;
                best_off = off;
            }
            off += 1;
        }
        if best_len >= 3 {
            out.push(0);
            out.push(best_off as u8);
            out.push(best_len as u8);
            i += best_len;
        } else {
            out.push(input[i]);
            i += 1;
        }
    }
    out
}
