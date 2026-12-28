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

struct Parser<'a> {
    s: &'a [u8],
    i: usize,
}

impl<'a> Parser<'a> {
    fn new(s: &'a str) -> Self {
        Parser {
            s: s.as_bytes(),
            i: 0,
        }
    }

    fn skip_ws(&mut self) {
        while self.i < self.s.len() && matches!(self.s[self.i], b' ' | b'\t' | b'\n' | b'\r') {
            self.i += 1;
        }
    }

    fn parse_string(&mut self) -> Option<String> {
        if self.i >= self.s.len() || self.s[self.i] != b'"' {
            return None;
        }
        self.i += 1;
        let mut out = Vec::new();
        while self.i < self.s.len() {
            let c = self.s[self.i];
            if c == b'"' {
                self.i += 1;
                return String::from_utf8(out).ok();
            }
            if c == b'\\' {
                self.i += 1;
                if self.i >= self.s.len() {
                    return None;
                }
                match self.s[self.i] {
                    b'"' => out.push(b'"'),
                    b'\\' => out.push(b'\\'),
                    b'/' => out.push(b'/'),
                    b'b' => out.push(0x08),
                    b'f' => out.push(0x0c),
                    b'n' => out.push(b'\n'),
                    b'r' => out.push(b'\r'),
                    b't' => out.push(b'\t'),
                    b'u' => {
                        if self.i + 4 >= self.s.len() {
                            return None;
                        }
                        let hex = std::str::from_utf8(&self.s[self.i + 1..self.i + 5]).ok()?;
                        let cp = u32::from_str_radix(hex, 16).ok()?;
                        let ch = char::from_u32(cp)?;
                        let mut buf = [0u8; 4];
                        out.extend_from_slice(ch.encode_utf8(&mut buf).as_bytes());
                        self.i += 4;
                    }
                    _ => return None,
                }
                self.i += 1;
                continue;
            }
            out.push(c);
            self.i += 1;
        }
        None
    }

    fn parse_argv_line(&mut self) -> Option<Vec<String>> {
        self.skip_ws();
        if self.i >= self.s.len() || self.s[self.i] != b'{' {
            return None;
        }
        self.i += 1;
        let mut argv: Option<Vec<String>> = None;
        loop {
            self.skip_ws();
            if self.i < self.s.len() && self.s[self.i] == b'}' {
                self.i += 1;
                return argv;
            }
            let key = self.parse_string()?;
            self.skip_ws();
            if self.i >= self.s.len() || self.s[self.i] != b':' {
                return None;
            }
            self.i += 1;
            self.skip_ws();
            if key == "argv" {
                if self.i >= self.s.len() || self.s[self.i] != b'[' {
                    return None;
                }
                self.i += 1;
                let mut items = Vec::new();
                loop {
                    self.skip_ws();
                    if self.i < self.s.len() && self.s[self.i] == b']' {
                        self.i += 1;
                        break;
                    }
                    items.push(self.parse_string()?);
                    self.skip_ws();
                    if self.i < self.s.len() && self.s[self.i] == b',' {
                        self.i += 1;
                        continue;
                    }
                    if self.i < self.s.len() && self.s[self.i] == b']' {
                        self.i += 1;
                        break;
                    }
                    return None;
                }
                argv = Some(items);
            } else {
                self.skip_value()?;
            }
            self.skip_ws();
            if self.i < self.s.len() && self.s[self.i] == b',' {
                self.i += 1;
                continue;
            }
            if self.i < self.s.len() && self.s[self.i] == b'}' {
                self.i += 1;
                return argv;
            }
            return None;
        }
    }

    fn skip_value(&mut self) -> Option<()> {
        self.skip_ws();
        if self.i >= self.s.len() {
            return None;
        }
        match self.s[self.i] {
            b'"' => {
                self.parse_string()?;
                Some(())
            }
            b'{' | b'[' => {
                let open = self.s[self.i];
                let close = if open == b'{' { b'}' } else { b']' };
                self.i += 1;
                let mut depth = 1;
                while self.i < self.s.len() && depth > 0 {
                    let c = self.s[self.i];
                    if c == b'"' {
                        self.parse_string()?;
                        continue;
                    }
                    if c == open {
                        depth += 1;
                    } else if c == close {
                        depth -= 1;
                    }
                    self.i += 1;
                }
                if depth == 0 {
                    Some(())
                } else {
                    None
                }
            }
            _ => {
                while self.i < self.s.len()
                    && !matches!(self.s[self.i], b',' | b'}' | b']' | b' ' | b'\t' | b'\n' | b'\r')
                {
                    self.i += 1;
                }
                Some(())
            }
        }
    }
}

fn workload_vectors() -> Option<i64> {
    let raw = env::var("BENCH_WORKLOAD").ok()?;
    if raw.is_empty() {
        return None;
    }
    let mut p = Parser::new(&raw);
    p.skip_ws();
    if p.i >= p.s.len() || p.s[p.i] != b'{' {
        return None;
    }
    p.i += 1;
    loop {
        p.skip_ws();
        if p.i < p.s.len() && p.s[p.i] == b'}' {
            return None;
        }
        let key = p.parse_string()?;
        p.skip_ws();
        if p.i >= p.s.len() || p.s[p.i] != b':' {
            return None;
        }
        p.i += 1;
        p.skip_ws();
        if key == "vectors" {
            let start = p.i;
            if p.i < p.s.len() && (p.s[p.i] == b'-' || p.s[p.i] == b'+') {
                p.i += 1;
            }
            while p.i < p.s.len() && p.s[p.i].is_ascii_digit() {
                p.i += 1;
            }
            if p.i < p.s.len() && p.s[p.i] == b'.' {
                p.i += 1;
                while p.i < p.s.len() && p.s[p.i].is_ascii_digit() {
                    p.i += 1;
                }
            }
            let num = std::str::from_utf8(&p.s[start..p.i]).ok()?;
            let v: f64 = num.parse().ok()?;
            return Some(v as i64);
        }
        p.skip_value()?;
        p.skip_ws();
        if p.i < p.s.len() && p.s[p.i] == b',' {
            p.i += 1;
            continue;
        }
        return None;
    }
}

fn parse_argv(args: &[String]) -> (i32, i32) {
    let mut flags = 0;
    let mut pos = 0;
    let mut i = 0;
    while i < args.len() {
        let a = &args[i];
        if a == "--verbose" {
            flags += 1;
            i += 1;
        } else if a == "-n" {
            flags += 2;
            i += 2;
        } else if a.len() > 7 && a.starts_with("--mode=") {
            i += 1;
        } else if !a.is_empty() && a.as_bytes()[0] == b'-' {
            flags += 4;
            i += 1;
        } else {
            pos += 1;
            i += 1;
        }
    }
    (flags, pos)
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
    let mut limit: i64 = if mode == "bench" { 50000 } else { 200 };
    if fixture.is_empty() {
        fixture = if mode == "verify" {
            "../fixtures/argv-tiny.txt".to_string()
        } else {
            "../fixtures/argv-full.txt".to_string()
        };
    }
    if let Some(v) = workload_vectors() {
        limit = v;
    }

    let file = File::open(&fixture).unwrap_or_else(|e| {
        eprintln!("open fixture: {}", e);
        std::process::exit(1);
    });
    let reader = BufReader::new(file);
    let mut h = FNV_OFFSET;
    let mut total_flags = 0i32;
    let mut total_pos = 0i32;
    let mut i = 0i64;
    for line in reader.lines() {
        if i >= limit {
            break;
        }
        let line = match line {
            Ok(l) => l,
            Err(_) => break,
        };
        i += 1;
        let mut p = Parser::new(&line);
        if let Some(argv) = p.parse_argv_line() {
            let (fl, po) = parse_argv(&argv);
            total_flags += fl;
            total_pos += po;
            h = fnv1a64_u64(h, fl as u64);
            h = fnv1a64_u64(h, po as u64);
        }
    }
    println!(
        "RESULT version=1 program=02-cli-arg-parser mode={} vectors={} flags={} positionals={} checksum={:016x}",
        mode, limit, total_flags, total_pos, h
    );
}
