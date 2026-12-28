#include "fixture.hpp"
#include "fnv.hpp"
#include "kernels.hpp"
#include <algorithm>
#include <cctype>
#include <filesystem>
#include <sstream>
#include <string>
#include <unordered_map>
#include <vector>

namespace {

std::string lower(std::string s) {
    for (char &c : s) c = (char)std::tolower((unsigned char)c);
    return s;
}

} // namespace

uint64_t k16_checksum() {
    namespace fs = std::filesystem;
    constexpr size_t max_files = 50;
    constexpr int max_q = 25;
    const fs::path corpus = "../../16-file-indexer-search/fixtures/corpus-tiny";

    std::unordered_map<std::string, int> index;
    std::vector<std::string> names;
    for (auto &e : fs::directory_iterator(corpus)) {
        if (e.is_regular_file()) names.push_back(e.path().filename().string());
    }
    std::sort(names.begin(), names.end());
    if (names.size() > max_files) names.resize(max_files);
    for (auto &fn : names) {
        std::string text = lower(read_fixture((corpus / fn).c_str()));
        std::istringstream iss(text);
        std::string tok;
        while (iss >> tok) index[tok]++;
    }

    uint64_t h = FNV_OFFSET;
    std::ifstream qf = open_fixture("../../16-file-indexer-search/fixtures/queries-tiny.txt");
    std::string line;
    for (int i = 0; std::getline(qf, line) && i < max_q; i++) {
        std::string q = lower(line);
        while (!q.empty() && (q.back() == '\r' || q.back() == ' ')) q.pop_back();
        int score = 0;
        std::istringstream iss(q);
        std::string t;
        while (iss >> t) score += index[t];
        h = fnv_str(q);
        h = fnv_u64(h, (uint64_t)score);
    }
    return h;
}
