#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <iostream>
#include <string>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_bytes(const std::string &data) {
    uint64_t h = FNV_OFFSET;
    for (unsigned char b : data) {
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

static size_t skip_ws(const std::string &s, size_t i) {
    while (i < s.size() && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r')) {
        i++;
    }
    return i;
}

static bool parse_json_string(const std::string &s, size_t i, std::string &out, size_t &ni) {
    if (i >= s.size() || s[i] != '"') return false;
    i++;
    out.clear();
    while (i < s.size()) {
        unsigned char c = (unsigned char)s[i];
        if (c == '"') {
            ni = i + 1;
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
                if (cp < 0x80) {
                    out.push_back((char)cp);
                } else if (cp < 0x800) {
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

static bool workload_greeting(std::string &greeting) {
    const char *raw = std::getenv("BENCH_WORKLOAD");
    if (!raw || !*raw) return false;
    std::string s(raw);
    size_t i = skip_ws(s, 0);
    if (i >= s.size() || s[i] != '{') return false;
    i++;
    while (true) {
        i = skip_ws(s, i);
        if (i < s.size() && s[i] == '}') return false;
        std::string key;
        size_t ni = 0;
        if (!parse_json_string(s, i, key, ni)) return false;
        i = skip_ws(s, ni);
        if (i >= s.size() || s[i] != ':') return false;
        i = skip_ws(s, i + 1);
        if (key == "greeting") {
            if (i < s.size() && s[i] == '"') {
                return parse_json_string(s, i, greeting, ni);
            }
            return false;
        }
        if (i < s.size() && s[i] == '"') {
            std::string tmp;
            if (!parse_json_string(s, i, tmp, ni)) return false;
            i = ni;
        } else {
            while (i < s.size() && s[i] != ',' && s[i] != '}') i++;
        }
        i = skip_ws(s, i);
        if (i < s.size() && s[i] == ',') {
            i++;
            continue;
        }
        return false;
    }
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    std::string greeting = "benchmark-hello-v1";
    std::string ov;
    if (workload_greeting(ov)) greeting = ov;
    std::cout << greeting << "\n";
    uint64_t csum = fnv1a64_bytes(greeting);
    std::printf("RESULT version=1 program=01-hello-startup mode=%s lines=1 checksum=%016llx\n",
                mode.c_str(), (unsigned long long)csum);
    return 0;
}
