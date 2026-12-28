#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <iostream>
#include <string>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) {
        uint8_t b = (uint8_t)((x >> shift) & 0xff);
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

struct Parser {
    const std::string &s;
    size_t i;
    explicit Parser(const std::string &in) : s(in), i(0) {}

    void skip_ws() {
        while (i < s.size() && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r')) i++;
    }

    bool parse_string(std::string &out) {
        if (i >= s.size() || s[i] != '"') return false;
        i++;
        out.clear();
        while (i < s.size()) {
            unsigned char c = (unsigned char)s[i];
            if (c == '"') {
                i++;
                return true;
            }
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
                    if (cp < 0x80) out.push_back((char)cp);
                    else if (cp < 0x800) {
                        out.push_back((char)(0xC0 | (cp >> 6)));
                        out.push_back((char)(0x80 | (cp & 0x3F)));
                    } else {
                        out.push_back((char)(0xE0 | (cp >> 12)));
                        out.push_back((char)(0x80 | ((cp >> 6) & 0x3F)));
                        out.push_back((char)(0x80 | (cp & 0x3F)));
                    }
                    i += 4;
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

    bool skip_value() {
        skip_ws();
        if (i >= s.size()) return false;
        if (s[i] == '"') {
            std::string tmp;
            return parse_string(tmp);
        }
        if (s[i] == '{' || s[i] == '[') {
            char open = s[i];
            char close = open == '{' ? '}' : ']';
            i++;
            int depth = 1;
            while (i < s.size() && depth > 0) {
                if (s[i] == '"') {
                    std::string tmp;
                    if (!parse_string(tmp)) return false;
                    continue;
                }
                if (s[i] == open) depth++;
                else if (s[i] == close) depth--;
                i++;
            }
            return depth == 0;
        }
        while (i < s.size() && s[i] != ',' && s[i] != '}' && s[i] != ']' &&
               s[i] != ' ' && s[i] != '\t' && s[i] != '\n' && s[i] != '\r') {
            i++;
        }
        return true;
    }

    bool parse_argv_line(std::vector<std::string> &argv) {
        skip_ws();
        if (i >= s.size() || s[i] != '{') return false;
        i++;
        bool have = false;
        while (true) {
            skip_ws();
            if (i < s.size() && s[i] == '}') {
                i++;
                return have;
            }
            std::string key;
            if (!parse_string(key)) return false;
            skip_ws();
            if (i >= s.size() || s[i] != ':') return false;
            i++;
            skip_ws();
            if (key == "argv") {
                if (i >= s.size() || s[i] != '[') return false;
                i++;
                argv.clear();
                while (true) {
                    skip_ws();
                    if (i < s.size() && s[i] == ']') {
                        i++;
                        break;
                    }
                    std::string item;
                    if (!parse_string(item)) return false;
                    argv.push_back(item);
                    skip_ws();
                    if (i < s.size() && s[i] == ',') {
                        i++;
                        continue;
                    }
                    if (i < s.size() && s[i] == ']') {
                        i++;
                        break;
                    }
                    return false;
                }
                have = true;
            } else if (!skip_value()) {
                return false;
            }
            skip_ws();
            if (i < s.size() && s[i] == ',') {
                i++;
                continue;
            }
            if (i < s.size() && s[i] == '}') {
                i++;
                return have;
            }
            return false;
        }
    }
};

static bool workload_vectors(int &limit) {
    const char *raw = std::getenv("BENCH_WORKLOAD");
    if (!raw || !*raw) return false;
    std::string s(raw);
    Parser p(s);
    p.skip_ws();
    if (p.i >= p.s.size() || p.s[p.i] != '{') return false;
    p.i++;
    while (true) {
        p.skip_ws();
        if (p.i < p.s.size() && p.s[p.i] == '}') return false;
        std::string key;
        if (!p.parse_string(key)) return false;
        p.skip_ws();
        if (p.i >= p.s.size() || p.s[p.i] != ':') return false;
        p.i++;
        p.skip_ws();
        if (key == "vectors") {
            size_t start = p.i;
            if (p.i < p.s.size() && (p.s[p.i] == '-' || p.s[p.i] == '+')) p.i++;
            while (p.i < p.s.size() && p.s[p.i] >= '0' && p.s[p.i] <= '9') p.i++;
            if (p.i < p.s.size() && p.s[p.i] == '.') {
                p.i++;
                while (p.i < p.s.size() && p.s[p.i] >= '0' && p.s[p.i] <= '9') p.i++;
            }
            if (p.i == start) return false;
            limit = (int)std::strtod(p.s.c_str() + start, nullptr);
            return true;
        }
        if (!p.skip_value()) return false;
        p.skip_ws();
        if (p.i < p.s.size() && p.s[p.i] == ',') {
            p.i++;
            continue;
        }
        return false;
    }
}

static void parse_argv(const std::vector<std::string> &args, int &flags, int &pos) {
    flags = 0;
    pos = 0;
    size_t i = 0;
    while (i < args.size()) {
        const std::string &a = args[i];
        if (a == "--verbose") {
            flags++;
            i++;
        } else if (a == "-n") {
            flags += 2;
            i += 2;
        } else if (a.size() > 7 && a.compare(0, 7, "--mode=") == 0) {
            i++;
        } else if (!a.empty() && a[0] == '-') {
            flags += 4;
            i++;
        } else {
            pos++;
            i++;
        }
    }
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    const char *envf = std::getenv("BENCH_FIXTURE");
    std::string fixture = envf ? envf : "";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
        else if (!a.empty() && a[0] != '-' && fixture.empty()) fixture = a;
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int limit = (mode == "bench") ? 50000 : 200;
    if (fixture.empty()) {
        fixture = (mode == "verify") ? "../fixtures/argv-tiny.txt" : "../fixtures/argv-full.txt";
    }
    int ov = 0;
    if (workload_vectors(ov)) limit = ov;

    std::ifstream in(fixture);
    if (!in) {
        std::fprintf(stderr, "open fixture: %s\n", fixture.c_str());
        return 1;
    }
    uint64_t h = FNV_OFFSET;
    int total_flags = 0, total_pos = 0;
    std::string line;
    int i = 0;
    while (i < limit && std::getline(in, line)) {
        if (!line.empty() && line.back() == '\r') line.pop_back();
        i++;
        Parser p(line);
        std::vector<std::string> parsed;
        if (p.parse_argv_line(parsed)) {
            int fl = 0, po = 0;
            parse_argv(parsed, fl, po);
            total_flags += fl;
            total_pos += po;
            h = fnv1a64_u64(h, (uint64_t)fl);
            h = fnv1a64_u64(h, (uint64_t)po);
        }
    }
    std::printf("RESULT version=1 program=02-cli-arg-parser mode=%s vectors=%d flags=%d positionals=%d checksum=%016llx\n",
                mode.c_str(), limit, total_flags, total_pos, (unsigned long long)h);
    return 0;
}
