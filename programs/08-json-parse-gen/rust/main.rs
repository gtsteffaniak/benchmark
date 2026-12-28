use std::env;
use std::fs;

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

#[derive(Clone)]
enum Json {
    Null,
    Bool(bool),
    Num(f64),
    Int(i64),
    Str(String),
    Arr(Vec<Json>),
    Obj(Vec<(String, Json)>),
}

struct Parser<'a> {
    s: &'a [u8],
    i: usize,
}

impl<'a> Parser<'a> {
    fn new(s: &'a [u8]) -> Self {
        Parser { s, i: 0 }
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
        let mut out: Vec<u8> = Vec::new();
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
                        let mut cp = u32::from_str_radix(hex, 16).ok()?;
                        self.i += 4;
                        if (0xD800..=0xDBFF).contains(&cp) {
                            if self.i + 6 < self.s.len()
                                && self.s[self.i + 1] == b'\\'
                                && self.s[self.i + 2] == b'u'
                            {
                                let hex2 =
                                    std::str::from_utf8(&self.s[self.i + 3..self.i + 7]).ok()?;
                                let low = u32::from_str_radix(hex2, 16).ok()?;
                                if (0xDC00..=0xDFFF).contains(&low) {
                                    cp = 0x10000 + ((cp - 0xD800) << 10) + (low - 0xDC00);
                                    self.i += 6;
                                }
                            }
                        }
                        let ch = char::from_u32(cp).unwrap_or('\u{FFFD}');
                        let mut buf = [0u8; 4];
                        out.extend_from_slice(ch.encode_utf8(&mut buf).as_bytes());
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

    fn parse_number(&mut self) -> Option<Json> {
        let start = self.i;
        if self.i < self.s.len() && self.s[self.i] == b'-' {
            self.i += 1;
        }
        if self.i >= self.s.len() || !self.s[self.i].is_ascii_digit() {
            return None;
        }
        if self.s[self.i] == b'0' {
            self.i += 1;
        } else {
            while self.i < self.s.len() && self.s[self.i].is_ascii_digit() {
                self.i += 1;
            }
        }
        if self.i < self.s.len() && self.s[self.i] == b'.' {
            self.i += 1;
            if self.i >= self.s.len() || !self.s[self.i].is_ascii_digit() {
                return None;
            }
            while self.i < self.s.len() && self.s[self.i].is_ascii_digit() {
                self.i += 1;
            }
        }
        if self.i < self.s.len() && (self.s[self.i] == b'e' || self.s[self.i] == b'E') {
            self.i += 1;
            if self.i < self.s.len() && (self.s[self.i] == b'+' || self.s[self.i] == b'-') {
                self.i += 1;
            }
            if self.i >= self.s.len() || !self.s[self.i].is_ascii_digit() {
                return None;
            }
            while self.i < self.s.len() && self.s[self.i].is_ascii_digit() {
                self.i += 1;
            }
        }
        let txt = std::str::from_utf8(&self.s[start..self.i]).ok()?;
        let v: f64 = txt.parse().ok()?;
        Some(Json::Num(v))
    }

    fn parse_value(&mut self) -> Option<Json> {
        self.skip_ws();
        if self.i >= self.s.len() {
            return None;
        }
        match self.s[self.i] {
            b'n' => {
                if self.s.get(self.i..self.i + 4) == Some(b"null") {
                    self.i += 4;
                    Some(Json::Null)
                } else {
                    None
                }
            }
            b't' => {
                if self.s.get(self.i..self.i + 4) == Some(b"true") {
                    self.i += 4;
                    Some(Json::Bool(true))
                } else {
                    None
                }
            }
            b'f' => {
                if self.s.get(self.i..self.i + 5) == Some(b"false") {
                    self.i += 5;
                    Some(Json::Bool(false))
                } else {
                    None
                }
            }
            b'"' => self.parse_string().map(Json::Str),
            b'[' => {
                self.i += 1;
                let mut arr = Vec::new();
                self.skip_ws();
                if self.i < self.s.len() && self.s[self.i] == b']' {
                    self.i += 1;
                    return Some(Json::Arr(arr));
                }
                loop {
                    arr.push(self.parse_value()?);
                    self.skip_ws();
                    if self.i < self.s.len() && self.s[self.i] == b',' {
                        self.i += 1;
                        continue;
                    }
                    if self.i < self.s.len() && self.s[self.i] == b']' {
                        self.i += 1;
                        return Some(Json::Arr(arr));
                    }
                    return None;
                }
            }
            b'{' => {
                self.i += 1;
                let mut obj = Vec::new();
                self.skip_ws();
                if self.i < self.s.len() && self.s[self.i] == b'}' {
                    self.i += 1;
                    return Some(Json::Obj(obj));
                }
                loop {
                    self.skip_ws();
                    let key = self.parse_string()?;
                    self.skip_ws();
                    if self.i >= self.s.len() || self.s[self.i] != b':' {
                        return None;
                    }
                    self.i += 1;
                    let val = self.parse_value()?;
                    obj.push((key, val));
                    self.skip_ws();
                    if self.i < self.s.len() && self.s[self.i] == b',' {
                        self.i += 1;
                        continue;
                    }
                    if self.i < self.s.len() && self.s[self.i] == b'}' {
                        self.i += 1;
                        return Some(Json::Obj(obj));
                    }
                    return None;
                }
            }
            b'-' | b'0'..=b'9' => self.parse_number(),
            _ => None,
        }
    }
}

fn reverse_string(s: &str) -> String {
    s.chars().rev().collect()
}

fn transform(v: Json) -> Json {
    match v {
        Json::Obj(pairs) => {
            let mut out: Vec<(String, Json)> = pairs
                .into_iter()
                .map(|(k, val)| (k, transform(val)))
                .collect();
            out.sort_by(|a, b| a.0.cmp(&b.0));
            Json::Obj(out)
        }
        Json::Arr(items) => Json::Arr(items.into_iter().map(transform).collect()),
        Json::Num(t) => {
            if t == (t as i64) as f64 {
                Json::Int((t as i64) + 1)
            } else {
                Json::Num(t)
            }
        }
        Json::Int(t) => Json::Int(t + 1),
        Json::Str(s) => Json::Str(reverse_string(&s)),
        other => other,
    }
}

fn count_objects(v: &Json) -> i32 {
    match v {
        Json::Obj(pairs) => 1 + pairs.iter().map(|(_, x)| count_objects(x)).sum::<i32>(),
        Json::Arr(items) => items.iter().map(count_objects).sum(),
        _ => 0,
    }
}

fn write_escaped(out: &mut Vec<u8>, s: &str) {
    out.push(b'"');
    for ch in s.chars() {
        match ch {
            '"' => out.extend_from_slice(b"\\\""),
            '\\' => out.extend_from_slice(b"\\\\"),
            '\u{0008}' => out.extend_from_slice(b"\\b"),
            '\u{000c}' => out.extend_from_slice(b"\\f"),
            '\n' => out.extend_from_slice(b"\\n"),
            '\r' => out.extend_from_slice(b"\\r"),
            '\t' => out.extend_from_slice(b"\\t"),
            '<' => out.extend_from_slice(b"\\u003c"),
            '>' => out.extend_from_slice(b"\\u003e"),
            '&' => out.extend_from_slice(b"\\u0026"),
            '\u{2028}' => out.extend_from_slice(b"\\u2028"),
            '\u{2029}' => out.extend_from_slice(b"\\u2029"),
            c if (c as u32) < 0x20 => {
                let esc = format!("\\u{:04x}", c as u32);
                out.extend_from_slice(esc.as_bytes());
            }
            c => {
                let mut buf = [0u8; 4];
                out.extend_from_slice(c.encode_utf8(&mut buf).as_bytes());
            }
        }
    }
    out.push(b'"');
}

fn write_float(out: &mut Vec<u8>, f: f64) {
    let abs = f.abs();
    let s = if abs != 0.0 && (abs < 1e-6 || abs >= 1e21) {
        let mut t = format!("{:e}", f);
        // Go prints e-09 as e-09? encoding/json cleans e-09 -> e-9
        if let Some(pos) = t.find('e') {
            let (a, b) = t.split_at(pos);
            let mut exp = b[1..].to_string();
            if exp.starts_with('+') {
                exp.remove(0);
            }
            if exp.starts_with("-0") && exp.len() > 2 {
                exp = format!("-{}", &exp[2..]);
            } else if exp.starts_with('0') && exp.len() > 1 {
                exp = exp[1..].to_string();
            }
            t = format!("{}e{}", a, exp);
        }
        t
    } else {
        let t = format!("{}", f);
        t
    };
    out.extend_from_slice(s.as_bytes());
}

fn serialize(v: &Json, out: &mut Vec<u8>) {
    match v {
        Json::Null => out.extend_from_slice(b"null"),
        Json::Bool(true) => out.extend_from_slice(b"true"),
        Json::Bool(false) => out.extend_from_slice(b"false"),
        Json::Int(n) => out.extend_from_slice(n.to_string().as_bytes()),
        Json::Num(f) => {
            if *f == (*f as i64) as f64 && f.is_finite() {
                out.extend_from_slice((*f as i64).to_string().as_bytes());
            } else {
                write_float(out, *f);
            }
        }
        Json::Str(s) => write_escaped(out, s),
        Json::Arr(items) => {
            out.push(b'[');
            for (i, x) in items.iter().enumerate() {
                if i > 0 {
                    out.push(b',');
                }
                serialize(x, out);
            }
            out.push(b']');
        }
        Json::Obj(pairs) => {
            let mut keys: Vec<&(String, Json)> = pairs.iter().collect();
            keys.sort_by(|a, b| a.0.cmp(&b.0));
            out.push(b'{');
            for (i, (k, val)) in keys.iter().enumerate() {
                if i > 0 {
                    out.push(b',');
                }
                write_escaped(out, k);
                out.push(b':');
                serialize(val, out);
            }
            out.push(b'}');
        }
    }
}

fn workload_parse_ok() {
    if let Ok(raw) = env::var("BENCH_WORKLOAD") {
        if !raw.is_empty() {
            let mut p = Parser::new(raw.as_bytes());
            let _ = p.parse_value();
        }
    }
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
            "../fixtures/doc-tiny.json".to_string()
        } else {
            "../fixtures/doc-full.json".to_string()
        };
    }
    workload_parse_ok();

    let raw = fs::read(&fixture).unwrap_or_else(|e| {
        eprintln!("read: {}", e);
        std::process::exit(1);
    });
    let mut p = Parser::new(&raw);
    let data = p.parse_value().unwrap_or_else(|| {
        eprintln!("json: parse error");
        std::process::exit(1);
    });
    let out = transform(data);
    let mut encoded = Vec::new();
    serialize(&out, &mut encoded);
    // normalize: parse and re-serialize like Go
    let mut p2 = Parser::new(&encoded);
    let norm = p2.parse_value().unwrap_or(Json::Null);
    encoded.clear();
    serialize(&norm, &mut encoded);
    let objs = count_objects(&out);
    let h = fnv1a64_bytes(&encoded);
    println!(
        "RESULT version=1 program=08-json-parse-gen mode={} objects={} checksum={:016x}",
        mode, objs, h
    );
}
