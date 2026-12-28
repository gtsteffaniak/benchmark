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
    std::string qpath = "../fixtures/queries-tiny.txt";
    bool useBenchGen = (mode == "bench" && corpus.empty());
    if (mode == "verify" && corpus.empty()) corpus = "../fixtures/corpus-tiny";
    (void)std::getenv("BENCH_WORKLOAD");

    auto genCorpusDoc = [](int docID) {
        std::string o;
        for (int j = 0; j < 40; j++) {
            if (j) o += ' ';
            o += "term" + std::to_string((docID + j) % 2000);
        }
        return o;
    };

    std::unordered_map<std::string, int> index;
    size_t fileCount = 0;
    if (useBenchGen) {
        for (int docID = 0; docID < max_files; docID++) {
            std::string text = lower(genCorpusDoc(docID));
            std::istringstream iss(text);
            std::string tok;
            while (iss >> tok) index[tok]++;
        }
        fileCount = (size_t)max_files;
    } else {
        std::vector<std::string> names;
        for (auto &e : fs::directory_iterator(corpus)) {
            if (e.is_regular_file()) names.push_back(e.path().filename().string());
        }
        std::sort(names.begin(), names.end());
        if ((int)names.size() > max_files) names.resize(max_files);
        for (auto &fn : names) {
            std::ifstream in(fs::path(corpus) / fn);
            std::stringstream buf;
            buf << in.rdbuf();
            std::string text = lower(buf.str());
            std::istringstream iss(text);
            std::string tok;
            while (iss >> tok) index[tok]++;
        }
        fileCount = names.size();
    }

    uint64_t h = FNV_OFFSET;
    if (useBenchGen) {
        for (int qi = 0; qi < max_q; qi++) {
            std::string q = "term" + std::to_string(qi % 2000);
            int score = 0;
            std::istringstream iss(q);
            std::string t;
            while (iss >> t) score += index[t];
            h = fnv1a64_bytes(q);
            h = fnv1a64_u64(h, (uint64_t)score);
        }
    } else {
        std::ifstream qf(qpath);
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
    }
    std::printf("RESULT version=1 program=16-file-indexer-search mode=%s files=%zu queries=%d checksum=%016llx\n",
                mode.c_str(), fileCount, max_q, (unsigned long long)h);
}