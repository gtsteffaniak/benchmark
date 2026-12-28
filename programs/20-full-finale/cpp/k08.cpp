#include "fixture.hpp"
#include "fnv.hpp"
#include "kernels.hpp"
#include <algorithm>
#include <cmath>
#include <sstream>
#include <string>
#include <utility>
#include <vector>

namespace {

enum class JType { Null, Bool, Num, Int, Str, Arr, Obj };

struct Json {
    JType type = JType::Null;
    bool b = false;
    double num = 0;
    int64_t i = 0;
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

std::string reverse_code_points(const std::string &s) {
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
    for (int i = (int)cps.size() - 1; i >= 0; i--) out += cps[i];
    return out;
}

Json transform(const Json &v) {
    Json out;
    if (v.type == JType::Obj) {
        out.type = JType::Obj;
        std::vector<std::pair<std::string, Json>> pairs = v.obj;
        std::sort(pairs.begin(), pairs.end(), [](const auto &a, const auto &b) { return a.first < b.first; });
        for (auto &p : pairs) out.obj.push_back({p.first, transform(p.second)});
        return out;
    }
    if (v.type == JType::Arr) {
        out.type = JType::Arr;
        for (const auto &x : v.arr) out.arr.push_back(transform(x));
        return out;
    }
    if (v.type == JType::Num) {
        double t = v.num;
        if (t == (double)(int64_t)t) {
            out.type = JType::Int;
            out.i = (int64_t)t + 1;
            return out;
        }
        return v;
    }
    if (v.type == JType::Int) {
        out.type = JType::Int;
        out.i = v.i + 1;
        return out;
    }
    if (v.type == JType::Str) {
        out.type = JType::Str;
        out.str = reverse_code_points(v.str);
        return out;
    }
    return v;
}

void write_escaped(std::string &out, const std::string &s) {
    out.push_back('"');
    for (size_t i = 0; i < s.size();) {
        unsigned char c = (unsigned char)s[i];
        if (c == '"') { out += "\\\""; i++; continue; }
        if (c == '\\') { out += "\\\\"; i++; continue; }
        if (c == '<') { out += "\\u003c"; i++; continue; }
        if (c == '>') { out += "\\u003e"; i++; continue; }
        if (c == '&') { out += "\\u0026"; i++; continue; }
        if (c == '\b') { out += "\\b"; i++; continue; }
        if (c == '\f') { out += "\\f"; i++; continue; }
        if (c == '\n') { out += "\\n"; i++; continue; }
        if (c == '\r') { out += "\\r"; i++; continue; }
        if (c == '\t') { out += "\\t"; i++; continue; }
        if (c < 0x20) {
            char buf[8];
            std::snprintf(buf, sizeof(buf), "\\u%04x", c);
            out += buf;
            i++;
            continue;
        }
        out.push_back((char)c);
        i++;
    }
    out.push_back('"');
}

void serialize(const Json &v, std::string &out) {
    switch (v.type) {
    case JType::Null: out += "null"; break;
    case JType::Bool: out += v.b ? "true" : "false"; break;
    case JType::Int: out += std::to_string(v.i); break;
    case JType::Num: {
        double f = v.num;
        if (std::isfinite(f) && f == (double)(int64_t)f) {
            out += std::to_string((int64_t)f);
        } else {
            std::ostringstream oss;
            oss << f;
            out += oss.str();
        }
        break;
    }
    case JType::Str: write_escaped(out, v.str); break;
    case JType::Arr:
        out.push_back('[');
        for (size_t i = 0; i < v.arr.size(); i++) {
            if (i) out.push_back(',');
            serialize(v.arr[i], out);
        }
        out.push_back(']');
        break;
    case JType::Obj: {
        auto pairs = v.obj;
        std::sort(pairs.begin(), pairs.end(), [](const auto &a, const auto &b) { return a.first < b.first; });
        out.push_back('{');
        for (size_t i = 0; i < pairs.size(); i++) {
            if (i) out.push_back(',');
            write_escaped(out, pairs[i].first);
            out.push_back(':');
            serialize(pairs[i].second, out);
        }
        out.push_back('}');
        break;
    }
    }
}

} // namespace

uint64_t k08_checksum() {
    std::string raw = read_fixture("../../08-json-parse-gen/fixtures/doc-tiny.json");
    Parser p(raw);
    Json data;
    if (!p.parse_value(data)) {
        std::fprintf(stderr, "json: parse error\n");
        std::exit(1);
    }
    Json out = transform(data);
    std::string encoded;
    serialize(out, encoded);
    Parser p2(encoded);
    Json norm;
    p2.parse_value(norm);
    encoded.clear();
    serialize(norm, encoded);
    return fnv_str(encoded);
}
