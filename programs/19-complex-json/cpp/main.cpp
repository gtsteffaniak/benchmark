#include <algorithm>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <iostream>
#include <sstream>
#include <string>
#include <unordered_map>
#include <unordered_set>
#include <utility>
#include <filesystem>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;
static const char *PROGRAM = "19-complex-json";
static const int VERSION = 1;

static uint64_t fnv1a64_bytes(const std::string &data) {
    uint64_t h = FNV_OFFSET;
    for (unsigned char b : data) {
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

enum class JType { Null, Bool, Num, Str, Arr, Obj };

struct Json {
    JType type = JType::Null;
    bool b = false;
    double num = 0;
    std::string str;
    std::vector<Json> arr;
    std::vector<std::pair<std::string, Json>> obj;
};

struct Parser {
    const std::string &s;
    size_t i = 0;
    explicit Parser(const std::string &in) : s(in) {}

    void skip_ws() {
        while (i < s.size() && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r')) i++;
    }

    bool parse_string(std::string &out) {
        if (i >= s.size() || s[i] != '"') return false;
        i++;
        out.clear();
        while (i < s.size()) {
            unsigned char c = (unsigned char)s[i];
            if (c == '"') { i++; return true; }
            if (c == '\\') {
                i++;
                if (i >= s.size()) return false;
                char e = s[i];
                switch (e) {
                case '"': out.push_back('"'); break;
                case '\\': out.push_back('\\'); break;
                case '/': out.push_back('/'); break;
                case 'b': out.push_back('\b'); break;
                case 'f': out.push_back('\f'); break;
                case 'n': out.push_back('\n'); break;
                case 'r': out.push_back('\r'); break;
                case 't': out.push_back('\t'); break;
                case 'u': {
                    if (i + 4 >= s.size()) return false;
                    unsigned cp = 0;
                    for (int k = 1; k <= 4; k++) {
                        char h = s[i + k];
                        cp <<= 4;
                        if (h >= '0' && h <= '9') cp |= (unsigned)(h - '0');
                        else if (h >= 'a' && h <= 'f') cp |= (unsigned)(h - 'a' + 10);
                        else if (h >= 'A' && h <= 'F') cp |= (unsigned)(h - 'A' + 10);
                        else return false;
                    }
                    i += 4;
                    if (cp < 0x80) out.push_back((char)cp);
                    else if (cp < 0x800) {
                        out.push_back((char)(0xC0 | (cp >> 6)));
                        out.push_back((char)(0x80 | (cp & 0x3F)));
                    } else {
                        out.push_back((char)(0xE0 | (cp >> 12)));
                        out.push_back((char)(0x80 | ((cp >> 6) & 0x3F)));
                        out.push_back((char)(0x80 | (cp & 0x3F)));
                    }
                    break;
                }
                default: return false;
                }
                i++;
                continue;
            }
            out.push_back((char)c);
            i++;
        }
        return false;
    }

    bool parse_number(Json &out) {
        size_t start = i;
        if (i < s.size() && s[i] == '-') i++;
        if (i >= s.size() || s[i] < '0' || s[i] > '9') return false;
        if (s[i] == '0') i++;
        else while (i < s.size() && s[i] >= '0' && s[i] <= '9') i++;
        if (i < s.size() && s[i] == '.') {
            i++;
            if (i >= s.size() || s[i] < '0' || s[i] > '9') return false;
            while (i < s.size() && s[i] >= '0' && s[i] <= '9') i++;
        }
        if (i < s.size() && (s[i] == 'e' || s[i] == 'E')) {
            i++;
            if (i < s.size() && (s[i] == '+' || s[i] == '-')) i++;
            if (i >= s.size() || s[i] < '0' || s[i] > '9') return false;
            while (i < s.size() && s[i] >= '0' && s[i] <= '9') i++;
        }
        out.type = JType::Num;
        out.num = std::strtod(s.c_str() + start, nullptr);
        return true;
    }

    bool parse_value(Json &out) {
        skip_ws();
        if (i >= s.size()) return false;
        char c = s[i];
        if (c == 'n') {
            if (s.compare(i, 4, "null") == 0) { i += 4; out = Json(); out.type = JType::Null; return true; }
            return false;
        }
        if (c == 't') {
            if (s.compare(i, 4, "true") == 0) { i += 4; out = Json(); out.type = JType::Bool; out.b = true; return true; }
            return false;
        }
        if (c == 'f') {
            if (s.compare(i, 5, "false") == 0) { i += 5; out = Json(); out.type = JType::Bool; out.b = false; return true; }
            return false;
        }
        if (c == '"') {
            out = Json();
            out.type = JType::Str;
            return parse_string(out.str);
        }
        if (c == '[') {
            i++;
            out = Json();
            out.type = JType::Arr;
            skip_ws();
            if (i < s.size() && s[i] == ']') { i++; return true; }
            while (true) {
                Json v;
                if (!parse_value(v)) return false;
                out.arr.push_back(std::move(v));
                skip_ws();
                if (i < s.size() && s[i] == ',') { i++; continue; }
                if (i < s.size() && s[i] == ']') { i++; return true; }
                return false;
            }
        }
        if (c == '{') {
            i++;
            out = Json();
            out.type = JType::Obj;
            skip_ws();
            if (i < s.size() && s[i] == '}') { i++; return true; }
            while (true) {
                skip_ws();
                std::string key;
                if (!parse_string(key)) return false;
                skip_ws();
                if (i >= s.size() || s[i] != ':') return false;
                i++;
                Json v;
                if (!parse_value(v)) return false;
                out.obj.push_back({key, std::move(v)});
                skip_ws();
                if (i < s.size() && s[i] == ',') { i++; continue; }
                if (i < s.size() && s[i] == '}') { i++; return true; }
                return false;
            }
        }
        if (c == '-' || (c >= '0' && c <= '9')) return parse_number(out);
        return false;
    }
};

static const Json *obj_field(const Json &o, const std::string &key) {
    if (o.type != JType::Obj) return nullptr;
    for (const auto &p : o.obj) {
        if (p.first == key) return &p.second;
    }
    return nullptr;
}

struct Record {
    std::string id;
    std::string category;
    bool active = false;
    int64_t value = 0;
    std::vector<std::string> tags;
    double score = 0;
};

static bool parse_record(const Json &m, Record &r) {
    if (m.type != JType::Obj) return false;
    const Json *jv;
    jv = obj_field(m, "id");
    if (!jv || jv->type != JType::Str) return false;
    r.id = jv->str;
    jv = obj_field(m, "category");
    if (!jv || jv->type != JType::Str) return false;
    r.category = jv->str;
    jv = obj_field(m, "active");
    if (!jv || jv->type != JType::Bool) return false;
    r.active = jv->b;
    jv = obj_field(m, "value");
    if (!jv || jv->type != JType::Num) return false;
    r.value = (int64_t)jv->num;
    r.tags.clear();
    jv = obj_field(m, "tags");
    if (jv) {
        if (jv->type != JType::Arr) return false;
        for (const Json &t : jv->arr) {
            if (t.type == JType::Str) r.tags.push_back(t.str);
        }
        std::sort(r.tags.begin(), r.tags.end());
    }
    jv = obj_field(m, "meta");
    if (jv && jv->type != JType::Obj) return false;
    jv = obj_field(m, "score");
    if (!jv || jv->type != JType::Num) return false;
    r.score = jv->num;
    return true;
}

static bool load_doc(const std::string &path, std::vector<Record> &out) {
    std::ifstream in(path, std::ios::binary);
    if (!in) return false;
    std::stringstream ss;
    ss << in.rdbuf();
    std::string raw = ss.str();
    Parser p(raw);
    Json root;
    if (!p.parse_value(root)) return false;
    const Json *recs = obj_field(root, "records");
    if (!recs || recs->type != JType::Arr) return false;
    for (const Json &item : recs->arr) {
        Record r;
        if (parse_record(item, r)) out.push_back(std::move(r));
    }
    return true;
}

static bool load_jsonl(const std::string &path, std::vector<Record> &out) {
    std::ifstream in(path);
    if (!in) return false;
    std::string line;
    while (std::getline(in, line)) {
        size_t a = 0, b = line.size();
        while (a < b && (line[a] == ' ' || line[a] == '\t')) a++;
        while (b > a && (line[b - 1] == ' ' || line[b - 1] == '\t' || line[b - 1] == '\r')) b--;
        if (a >= b) continue;
        std::string trimmed = line.substr(a, b - a);
        Parser p(trimmed);
        Json m;
        if (!p.parse_value(m)) return false;
        Record r;
        if (parse_record(m, r)) out.push_back(std::move(r));
    }
    return true;
}

static std::string parse_config(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.size() > 7 && a.substr(0, 7) == "--mode=") mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    return mode;
}

static std::string doc_name(const std::string &mode) {
    return mode == "bench" ? "doc-bench.json" : "doc-verify.json";
}

static std::string stream_name(const std::string &mode) {
    return mode == "bench" ? "stream-bench.jsonl" : "stream-verify.jsonl";
}

static std::string reverse_runes(const std::string &s) {
    std::vector<std::string> cps;
    for (size_t i = 0; i < s.size();) {
        unsigned char c = (unsigned char)s[i];
        size_t len = 1;
        if ((c & 0x80) == 0) len = 1;
        else if ((c & 0xE0) == 0xC0) len = 2;
        else if ((c & 0xF0) == 0xE0) len = 3;
        else if ((c & 0xF8) == 0xF0) len = 4;
        if (i + len > s.size()) len = 1;
        cps.push_back(s.substr(i, len));
        i += len;
    }
    std::string out;
    for (auto it = cps.rbegin(); it != cps.rend(); ++it) out += *it;
    return out;
}

static int64_t score_milli(double score) {
    if (score >= 0) return (int64_t)(score * 10000.0 + 0.5);
    return (int64_t)(score * 10000.0 - 0.5);
}

static std::string escape_str(const std::string &s) {
    std::string b = "\"";
    for (size_t i = 0; i < s.size();) {
        unsigned char c = (unsigned char)s[i];
        if (c == '"') { b += "\\\""; i++; continue; }
        if (c == '\\') { b += "\\\\"; i++; continue; }
        if (c == '\n') { b += "\\n"; i++; continue; }
        if (c == '\r') { b += "\\r"; i++; continue; }
        if (c == '\t') { b += "\\t"; i++; continue; }
        if (c < 0x20) {
            char buf[8];
            std::snprintf(buf, sizeof(buf), "\\u%04x", (unsigned)c);
            b += buf;
            i++;
            continue;
        }
        if ((c & 0x80) == 0) { b += (char)c; i++; }
        else if ((c & 0xE0) == 0xC0 && i + 1 < s.size()) { b += s.substr(i, 2); i += 2; }
        else if ((c & 0xF0) == 0xE0 && i + 2 < s.size()) { b += s.substr(i, 3); i += 3; }
        else if ((c & 0xF8) == 0xF0 && i + 3 < s.size()) { b += s.substr(i, 4); i += 4; }
        else { b += (char)c; i++; }
    }
    b += '"';
    return b;
}

static std::string canon_value(const Json &v);

static std::string canon_value(const Json &v) {
    switch (v.type) {
    case JType::Null: return "null";
    case JType::Bool: return v.b ? "true" : "false";
    case JType::Num: {
        char buf[32];
        std::snprintf(buf, sizeof(buf), "%lld", (long long)(int64_t)v.num);
        return buf;
    }
    case JType::Str: return escape_str(v.str);
    case JType::Arr: {
        std::string out = "[";
        for (size_t i = 0; i < v.arr.size(); i++) {
            if (i) out += ",";
            out += canon_value(v.arr[i]);
        }
        out += "]";
        return out;
    }
    case JType::Obj: {
        std::vector<std::string> keys;
        keys.reserve(v.obj.size());
        for (const auto &p : v.obj) keys.push_back(p.first);
        std::sort(keys.begin(), keys.end());
        std::string out = "{";
        for (size_t i = 0; i < keys.size(); i++) {
            if (i) out += ",";
            const Json *val = nullptr;
            for (const auto &p : v.obj) {
                if (p.first == keys[i]) { val = &p.second; break; }
            }
            out += escape_str(keys[i]) + ":" + canon_value(*val);
        }
        out += "}";
        return out;
    }
    }
    return "null";
}

struct GroupAgg {
    std::string category;
    int count = 0;
    int64_t sum_value = 0;
    int64_t sum_milli = 0;
    std::vector<std::string> tags;
};

static std::pair<std::string, size_t> build_output(std::vector<Record> &records) {
    std::sort(records.begin(), records.end(), [](const Record &a, const Record &b) { return a.id < b.id; });
    size_t doc_count = records.size();
    std::vector<Record> active;
    for (const Record &r : records) {
        if (r.active) active.push_back(r);
    }
    std::unordered_map<std::string, GroupAgg> groups;
    for (const Record &r : active) {
        GroupAgg &g = groups[r.category];
        if (g.count == 0 && g.category.empty()) g.category = r.category;
        g.count++;
        g.sum_value += r.value + 1;
        g.sum_milli += score_milli(r.score);
        std::unordered_set<std::string> tag_set(g.tags.begin(), g.tags.end());
        for (const std::string &t : r.tags) tag_set.insert(t);
        g.tags.assign(tag_set.begin(), tag_set.end());
        std::sort(g.tags.begin(), g.tags.end());
    }
    std::vector<std::string> cats;
    for (const auto &p : groups) cats.push_back(p.first);
    std::sort(cats.begin(), cats.end());
    Json root;
    root.type = JType::Obj;
    Json groups_arr;
    groups_arr.type = JType::Arr;
    for (const std::string &c : cats) {
        const GroupAgg &g = groups[c];
        Json grp;
        grp.type = JType::Obj;
        Json jcat;
        jcat.type = JType::Str;
        jcat.str = g.category;
        grp.obj.push_back({"category", jcat});
        Json jcount;
        jcount.type = JType::Num;
        jcount.num = g.count;
        grp.obj.push_back({"count", jcount});
        Json jsm;
        jsm.type = JType::Num;
        jsm.num = (double)g.sum_milli;
        grp.obj.push_back({"sum_milli", jsm});
        Json jsv;
        jsv.type = JType::Num;
        jsv.num = (double)g.sum_value;
        grp.obj.push_back({"sum_value", jsv});
        Json jtags;
        jtags.type = JType::Arr;
        for (const std::string &t : g.tags) {
            Json ts;
            ts.type = JType::Str;
            ts.str = t;
            jtags.arr.push_back(ts);
        }
        grp.obj.push_back({"tags", jtags});
        groups_arr.arr.push_back(std::move(grp));
    }
    Json jdocs, jgroups, jactive;
    jdocs.type = JType::Num;
    jdocs.num = (double)doc_count;
    jgroups.type = JType::Arr;
    jgroups = groups_arr;
    jactive.type = JType::Num;
    jactive.num = (double)active.size();
    root.obj.push_back({"docs", jdocs});
    root.obj.push_back({"groups", jgroups});
    root.obj.push_back({"active", jactive});
    for (const Record &r : active) {
        (void)reverse_runes(r.id);
    }
    return {canon_value(root), cats.size()};
}

int main(int argc, char **argv) {
    std::string mode = parse_config(argc, argv);
    std::string doc_path = std::string("../fixtures/") + doc_name(mode);
    std::string stream_path = std::string("../fixtures/") + stream_name(mode);
    std::vector<Record> recs;
    if (!load_doc(doc_path, recs)) {
        std::cerr << "doc: failed" << std::endl;
        return 1;
    }
    if (!load_jsonl(stream_path, recs)) {
        std::cerr << "jsonl: failed" << std::endl;
        return 1;
    }
    auto built = build_output(recs);
    std::string encoded = built.first;
    size_t group_count = built.second;
    const auto out_path = std::filesystem::temp_directory_path() / "complex-json-out.json";
    std::ofstream out(out_path, std::ios::binary);
    if (!out || !out.write(encoded.data(), (std::streamsize)encoded.size())) return 1;
    out.close();
    std::ifstream rin(out_path, std::ios::binary);
    std::stringstream rss;
    rss << rin.rdbuf();
    int rt = (rss.str() == encoded) ? 1 : 0;
    uint64_t h = fnv1a64_bytes(encoded);
    std::printf("RESULT version=%d program=%s mode=%s docs=%zu groups=%zu roundtrip=%d checksum=%016llx\n",
                VERSION, PROGRAM, mode.c_str(), recs.size(), group_count, rt, (unsigned long long)h);
    return 0;
}