#include "kernels_api.hpp"
#include "fnv.hpp"
#include "workerpool.hpp"
#include <algorithm>
#include <cstdio>
#include <cstdlib>
#include <filesystem>
#include <sstream>
#include <string>
#include <utility>
#include <mutex>
#include <vector>

namespace fs = std::filesystem;

static const char *SLUGS[] = {
    "01-hello-startup",           "02-cli-arg-parser",    "03-binary-trees",
    "04-primes-sieve",            "05-nbody",             "06-matrix-mul",
    "07-graph-dijkstra",          "08-json-parse-gen",    "09-csv-aggregation",
    "10-log-scan",                "11-lru-cache-sim",     "12-worker-pool-pipeline",
    "13-concurrent-http-server",  "14-parallel-merge-sort", "15-atomic-ring-contention",
    "16-file-indexer-search",     "17-lz77-compress",     "18-mini-kv-engine",
    "19-complex-json",
};

static fs::path repo_root() {
    auto cwd = fs::current_path();
    return cwd.parent_path().parent_path().parent_path();
}

static fs::path programs_root() { return repo_root() / "programs"; }

static fs::path scratch_dir() {
    auto dir = repo_root() / ".scratch" / "finale-kernels" / "cpp";
    fs::create_directories(dir);
    return dir;
}

static uint64_t parse_checksum(const std::string &out) {
    std::istringstream lines(out);
    std::string line;
    while (std::getline(lines, line)) {
        const std::string prefix = "RESULT ";
        if (line.rfind(prefix, 0) != 0) continue;
        std::string rest = line.substr(prefix.size());
        std::istringstream parts(rest);
        std::string tok;
        std::vector<std::string> tokens;
        while (parts >> tok) tokens.push_back(tok);
        for (auto it = tokens.rbegin(); it != tokens.rend(); ++it) {
            auto eq = it->find('=');
            if (eq == std::string::npos) continue;
            std::string key = it->substr(0, eq);
            std::string val = it->substr(eq + 1);
            if (val.size() != 16) continue;
            if (key == "checksum" || (key.size() > 9 && key.substr(key.size() - 9) == "_checksum"))
                return std::stoull(val, nullptr, 16);
        }
    }
    return 0;
}

static std::mutex &kernel_mu() {
    static std::mutex m;
    return m;
}

static uint64_t run_slug(const char *slug) {
    std::lock_guard<std::mutex> lock(kernel_mu());
    auto root = programs_root();
    auto src = root / slug / "cpp" / "main.cpp";
    auto workdir = root / slug / "cpp";
    auto scratch = scratch_dir();
    fs::create_directories(scratch);
    std::string fname = slug;
    for (char &c : fname)
        if (c == '-') c = '_';
    std::string bin = (scratch / fname).string();
    if (!fs::exists(bin)) {
        std::string cmd = "g++ -std=c++20 -O0 -pthread -o \"" + bin + "\" \"" + src.string() + "\"";
        if (std::system(cmd.c_str()) != 0) std::exit(2);
    }
    std::string run = "cd \"" + workdir.string() + "\" && \"" + bin + "\" --mode=verify";
    FILE *pipe = popen(run.c_str(), "r");
    if (!pipe) std::exit(2);
    std::string captured;
    char buf[4096];
    while (fgets(buf, sizeof(buf), pipe)) captured += buf;
    pclose(pipe);
    uint64_t h = parse_checksum(captured);
    if (!h) std::exit(2);
    return h;
}

static uint64_t k1() { return run_slug(SLUGS[0]); }
static uint64_t k2() { return run_slug(SLUGS[1]); }
static uint64_t k3() { return run_slug(SLUGS[2]); }
static uint64_t k4() { return run_slug(SLUGS[3]); }
static uint64_t k5() { return run_slug(SLUGS[4]); }
static uint64_t k6() { return run_slug(SLUGS[5]); }
static uint64_t k7() { return run_slug(SLUGS[6]); }
static uint64_t k8() { return run_slug(SLUGS[7]); }
static uint64_t k9() { return run_slug(SLUGS[8]); }
static uint64_t k10() { return run_slug(SLUGS[9]); }
static uint64_t k11() { return run_slug(SLUGS[10]); }
static uint64_t k12() { return run_slug(SLUGS[11]); }
static uint64_t k13() { return run_slug(SLUGS[12]); }
static uint64_t k14() { return run_slug(SLUGS[13]); }
static uint64_t k15() { return run_slug(SLUGS[14]); }
static uint64_t k16() { return run_slug(SLUGS[15]); }
static uint64_t k17() { return run_slug(SLUGS[16]); }
static uint64_t k18() { return run_slug(SLUGS[17]); }
static uint64_t k19() { return run_slug(SLUGS[18]); }

std::vector<std::pair<int, uint64_t (*)()>> kernel_catalog() {
    static uint64_t (*funcs[])() = {k1, k2, k3, k4, k5, k6, k7, k8, k9, k10,
                                    k11, k12, k13, k14, k15, k16, k17, k18, k19};
    std::vector<std::pair<int, uint64_t (*)()>> out;
    for (int i = 0; i < 19; i++) out.push_back({i + 1, funcs[i]});
    return out;
}

uint64_t kernel_fold(std::vector<ResultItem> results) {
    std::sort(results.begin(), results.end(), [](const ResultItem &a, const ResultItem &b) {
        return a.id < b.id;
    });
    uint64_t h = FNV_OFFSET;
    for (const auto &r : results) {
        h = fnv_u64(h, (uint64_t)r.id);
        h = fnv_u64(h, r.hash);
    }
    return h;
}