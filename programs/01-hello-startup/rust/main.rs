use std::env;

const FNV_OFFSET: u64 = 0xcbf29ce484222325;
const FNV_PRIME: u64 = 0x100000001b3;

fn fnv1a64_bytes(data: &[u8]) -> u64 {
    let mut h = FNV_OFFSET;
    for &b in data {
        h ^= b as u64;
        h = h.wrapping_mul(FNV_PRIME);
    }
    h
}

fn skip_ws(s: &[u8], mut i: usize) -> usize {
    while i < s.len() && matches!(s[i], b' ' | b'\t' | b'\n' | b'\r') {
        i += 1;
    }
    i
}

fn parse_json_string(s: &[u8], mut i: usize) -> Option<(String, usize)> {
    if i >= s.len() || s[i] != b'"' {
        return None;
    }
    i += 1;
    let mut out = String::new();
    while i < s.len() {
        let c = s[i];
        if c == b'"' {
            return Some((out, i + 1));
        }
        if c == b'\\' {
            i += 1;
            if i >= s.len() {
                return None;
            }
            match s[i] {
                b'"' => out.push('"'),
                b'\\' => out.push('\\'),
                b'/' => out.push('/'),
                b'b' => out.push('\u{0008}'),
                b'f' => out.push('\u{000c}'),
                b'n' => out.push('\n'),
                b'r' => out.push('\r'),
                b't' => out.push('\t'),
                b'u' => {
                    if i + 4 >= s.len() {
                        return None;
                    }
                    let hex = std::str::from_utf8(&s[i + 1..i + 5]).ok()?;
                    let cp = u32::from_str_radix(hex, 16).ok()?;
                    out.push(char::from_u32(cp)?);
                    i += 4;
                }
                _ => return None,
            }
            i += 1;
            continue;
        }
        out.push(c as char);
        i += 1;
    }
    None
}

fn workload_greeting() -> Option<String> {
    let raw = env::var("BENCH_WORKLOAD").ok()?;
    if raw.is_empty() {
        return None;
    }
    let s = raw.as_bytes();
    let mut i = skip_ws(s, 0);
    if i >= s.len() || s[i] != b'{' {
        return None;
    }
    i += 1;
    loop {
        i = skip_ws(s, i);
        if i < s.len() && s[i] == b'}' {
            return None;
        }
        let (key, ni) = parse_json_string(s, i)?;
        i = skip_ws(s, ni);
        if i >= s.len() || s[i] != b':' {
            return None;
        }
        i = skip_ws(s, i + 1);
        if key == "greeting" {
            if i < s.len() && s[i] == b'"' {
                let (val, _) = parse_json_string(s, i)?;
                return Some(val);
            }
            return None;
        }
        // skip a simple value
        if i < s.len() && s[i] == b'"' {
            let (_, ni) = parse_json_string(s, i)?;
            i = ni;
        } else {
            while i < s.len() && s[i] != b',' && s[i] != b'}' {
                i += 1;
            }
        }
        i = skip_ws(s, i);
        if i < s.len() && s[i] == b',' {
            i += 1;
            continue;
        }
        return None;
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
    let mut greeting = "benchmark-hello-v1".to_string();
    if let Some(g) = workload_greeting() {
        greeting = g;
    }
    println!("{}", greeting);
    let csum = fnv1a64_bytes(greeting.as_bytes());
    println!(
        "RESULT version=1 program=01-hello-startup mode={} lines=1 checksum={:016x}",
        mode, csum
    );
}
