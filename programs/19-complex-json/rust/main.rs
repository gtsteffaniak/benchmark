use std::collections::{BTreeSet, HashMap};
use std::env;
use std::fs;
use std::io::{BufRead, BufReader};

const PROGRAM: &str = "19-complex-json";
const VERSION: i32 = 1;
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
                        let cp = u32::from_str_radix(hex, 16).ok()?;
                        self.i += 4;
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

fn obj_field<'a>(obj: &'a [(String, Json)], key: &str) -> Option<&'a Json> {
    obj.iter().find(|(k, _)| k == key).map(|(_, v)| v)
}

#[derive(Clone)]
struct Record {
    id: String,
    category: String,
    active: bool,
    value: i64,
    tags: Vec<String>,
    score: f64,
}

fn parse_record(m: &[(String, Json)]) -> Option<Record> {
    let id = match obj_field(m, "id")? {
        Json::Str(s) => s.clone(),
        _ => return None,
    };
    let category = match obj_field(m, "category")? {
        Json::Str(s) => s.clone(),
        _ => return None,
    };
    let active = match obj_field(m, "active")? {
        Json::Bool(b) => *b,
        _ => return None,
    };
    let value = match obj_field(m, "value")? {
        Json::Num(n) => *n as i64,
        _ => return None,
    };
    let mut tags = Vec::new();
    if let Some(Json::Arr(arr)) = obj_field(m, "tags") {
        for t in arr {
            if let Json::Str(s) = t {
                tags.push(s.clone());
            }
        }
        tags.sort();
    }
    if let Some(meta) = obj_field(m, "meta") {
        if !matches!(meta, Json::Obj(_)) {
            return None;
        }
    }
    let score = match obj_field(m, "score")? {
        Json::Num(n) => *n,
        _ => return None,
    };
    Some(Record {
        id,
        category,
        active,
        value,
        tags,
        score,
    })
}

fn load_doc(path: &str) -> Result<Vec<Record>, String> {
    let raw = fs::read(path).map_err(|e| e.to_string())?;
    let mut p = Parser::new(&raw);
    let root = p.parse_value().ok_or_else(|| "parse".to_string())?;
    let recs_any = match &root {
        Json::Obj(obj) => match obj_field(obj, "records") {
            Some(Json::Arr(a)) => a.clone(),
            _ => return Err("missing records".to_string()),
        },
        _ => return Err("missing records".to_string()),
    };
    let mut out = Vec::new();
    for item in recs_any {
        if let Json::Obj(m) = item {
            if let Some(r) = parse_record(&m) {
                out.push(r);
            }
        }
    }
    Ok(out)
}

fn load_jsonl(path: &str) -> Result<Vec<Record>, String> {
    let f = fs::File::open(path).map_err(|e| e.to_string())?;
    let reader = BufReader::new(f);
    let mut out = Vec::new();
    for line in reader.lines() {
        let line = line.map_err(|e| e.to_string())?;
        let line = line.trim();
        if line.is_empty() {
            continue;
        }
        let mut p = Parser::new(line.as_bytes());
        let m = p.parse_value().ok_or_else(|| "parse line".to_string())?;
        if let Json::Obj(obj) = m {
            if let Some(r) = parse_record(&obj) {
                out.push(r);
            }
        }
    }
    Ok(out)
}

fn parse_config(args: &[String]) -> String {
    let mut mode = "verify".to_string();
    for a in args {
        if let Some(m) = a.strip_prefix("--mode=") {
            mode = m.to_string();
        }
    }
    if mode != "verify" && mode != "bench" {
        mode = "verify".to_string();
    }
    mode
}

fn doc_name(mode: &str) -> &'static str {
    if mode == "bench" {
        "doc-bench.json"
    } else {
        "doc-verify.json"
    }
}

fn stream_name(mode: &str) -> &'static str {
    if mode == "bench" {
        "stream-bench.jsonl"
    } else {
        "stream-verify.jsonl"
    }
}

fn reverse_runes(s: &str) -> String {
    s.chars().rev().collect()
}

fn score_milli(score: f64) -> i64 {
    if score >= 0.0 {
        (score * 10000.0 + 0.5) as i64
    } else {
        (score * 10000.0 - 0.5) as i64
    }
}

fn escape_str(s: &str) -> String {
    let mut b = String::from("\"");
    for c in s.chars() {
        match c {
            '"' => b.push_str("\\\""),
            '\\' => b.push_str("\\\\"),
            '\n' => b.push_str("\\n"),
            '\r' => b.push_str("\\r"),
            '\t' => b.push_str("\\t"),
            _ if (c as u32) < 0x20 => b.push_str(&format!("\\u{:04x}", c as u32)),
            _ => b.push(c),
        }
    }
    b.push('"');
    b
}

fn canon_value(v: &Json) -> String {
    match v {
        Json::Null => "null".to_string(),
        Json::Bool(t) => {
            if *t {
                "true".to_string()
            } else {
                "false".to_string()
            }
        }
        Json::Num(n) => format!("{}", *n as i64),
        Json::Str(s) => escape_str(s),
        Json::Arr(t) => {
            let parts: Vec<String> = t.iter().map(canon_value).collect();
            format!("[{}]", parts.join(","))
        }
        Json::Obj(t) => {
            let mut keys: Vec<&String> = t.iter().map(|(k, _)| k).collect();
            keys.sort();
            let parts: Vec<String> = keys
                .iter()
                .map(|k| {
                    let val = t.iter().find(|(kk, _)| kk == *k).map(|(_, v)| v).unwrap();
                    format!("{}:{}", escape_str(k), canon_value(val))
                })
                .collect();
            format!("{{{}}}", parts.join(","))
        }
    }
}

struct GroupAgg {
    category: String,
    count: i32,
    sum_value: i64,
    sum_milli: i64,
    tags: Vec<String>,
}

fn build_output(records: &mut Vec<Record>) -> (String, usize) {
    records.sort_by(|a, b| a.id.cmp(&b.id));
    let doc_count = records.len();
    let active: Vec<Record> = records.iter().filter(|r| r.active).cloned().collect();
    let mut groups: HashMap<String, GroupAgg> = HashMap::new();
    for r in &active {
        let g = groups
            .entry(r.category.clone())
            .or_insert_with(|| GroupAgg {
                category: r.category.clone(),
                count: 0,
                sum_value: 0,
                sum_milli: 0,
                tags: Vec::new(),
            });
        g.count += 1;
        g.sum_value += r.value + 1;
        g.sum_milli += score_milli(r.score);
        let mut tag_set: BTreeSet<String> = g.tags.iter().cloned().collect();
        for t in &r.tags {
            tag_set.insert(t.clone());
        }
        g.tags = tag_set.into_iter().collect();
    }
    let mut cats: Vec<String> = groups.keys().cloned().collect();
    cats.sort();
    let group_count = cats.len();
    let mut group_arr = Vec::new();
    for c in &cats {
        let g = &groups[c];
        let tag_json: Vec<Json> = g.tags.iter().map(|s| Json::Str(s.clone())).collect();
        group_arr.push(Json::Obj(vec![
            ("category".to_string(), Json::Str(g.category.clone())),
            ("count".to_string(), Json::Num(g.count as f64)),
            ("sum_milli".to_string(), Json::Num(g.sum_milli as f64)),
            ("sum_value".to_string(), Json::Num(g.sum_value as f64)),
            ("tags".to_string(), Json::Arr(tag_json)),
        ]));
    }
    let root = Json::Obj(vec![
        ("docs".to_string(), Json::Num(doc_count as f64)),
        ("groups".to_string(), Json::Arr(group_arr)),
        ("active".to_string(), Json::Num(active.len() as f64)),
    ]);
    for r in &active {
        let _ = reverse_runes(&r.id);
    }
    (canon_value(&root), group_count)
}

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let mode = parse_config(&args);
    let doc_path = format!("../fixtures/{}", doc_name(&mode));
    let stream_path = format!("../fixtures/{}", stream_name(&mode));
    let mut recs = load_doc(&doc_path).unwrap_or_else(|e| {
        eprintln!("doc: {}", e);
        std::process::exit(1);
    });
    let extra = load_jsonl(&stream_path).unwrap_or_else(|e| {
        eprintln!("jsonl: {}", e);
        std::process::exit(1);
    });
    recs.extend(extra);
    let (encoded, group_count) = build_output(&mut recs);
    let out_path = std::env::temp_dir().join("complex-json-out.json");
    fs::write(&out_path, &encoded).unwrap_or_else(|_| std::process::exit(1));
    let round = fs::read_to_string(&out_path).unwrap_or_else(|_| std::process::exit(1));
    let rt = if round == encoded { 1 } else { 0 };
    let h = fnv1a64_bytes(encoded.as_bytes());
    println!(
        "RESULT version={} program={} mode={} docs={} groups={} roundtrip={} checksum={:016x}",
        VERSION,
        PROGRAM,
        mode,
        recs.len(),
        group_count,
        rt,
        h
    );
}