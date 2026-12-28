#include <algorithm>
#include <cctype>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <filesystem>
#include <fstream>
#include <sstream>
#include <string>
#include <unordered_map>
#include <vector>

namespace fs = std::filesystem;

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) h ^= (x >> shift) & 0xff, h *= FNV_PRIME;
    return h;
}

static uint64_t fnv1a64_bytes(const std::string &s) {
    uint64_t h = FNV_OFFSET;
    for (unsigned char b : s) {
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

static std::string lower(std::string s) {
    for (char &c : s) c = (char)std::tolower((unsigned char)c);
    return s;
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int max_files = mode == "bench" ? 2000 : 50;
    int max_q = mode == "bench" ? 500 : 25;
    const char *envf = std::getenv("BENCH_FIXTURE");
    std::string corpus = envf ? envf : "";
    std::string qpath;
    if (mode == "bench") {
        if (corpus.empty()) corpus = "../fixtures/corpus-full";
        qpath = "../fixtures/queries-full.txt";
    } else {
        if (corpus.empty()) corpus = "../fixtures/corpus-tiny";
        qpath = "../fixtures/queries-tiny.txt";
    }
    (void)std::getenv("BENCH_WORKLOAD");

    std::vector<std::string> names;
    for (auto &e : fs::directory_iterator(corpus)) {
        if (e.is_regular_file()) names.push_back(e.path().filename().string());
    }
    std::sort(names.begin(), names.end());
    if ((int)names.size() > max_files) names.resize(max_files);

    std::unordered_map<std::string, int> index;
    for (auto &fn : names) {
        std::ifstream in(fs::path(corpus) / fn);
        std::stringstream buf;
        buf << in.rdbuf();
        std::string text = lower(buf.str());
        std::istringstream iss(text);
        std::string tok;
        while (iss >> tok) index[tok]++;
    }

    std::ifstream qf(qpath);
    uint64_t h = FNV_OFFSET;
    std::string line;
    for (int i = 0; std::getline(qf, line) && i < max_q; i++) {
        std::string q = lower(line);
        while (!q.empty() && (q.back() == '\r' || q.back() == ' ')) q.pop_back();
        int score = 0;
        std::istringstream iss(q);
        std::string t;
        while (iss >> t) score += index[t];
        h = fnv1a64_bytes(q);
        h = fnv1a64_u64(h, (uint64_t)score);
    }
    std::printf("RESULT version=1 program=16-file-indexer-search mode=%s files=%zu queries=%d checksum=%016llx\n",
                mode.c_str(), names.size(), max_q, (unsigned long long)h);
}