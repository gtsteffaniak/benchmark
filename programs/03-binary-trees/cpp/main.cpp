#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <string>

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

static bool workload_i64(const char *key, int64_t &out) {
    const char *raw = std::getenv("BENCH_WORKLOAD");
    if (!raw || !*raw) return false;
    std::string s(raw);
    std::string pat = std::string("\"") + key + "\"";
    size_t idx = s.find(pat);
    if (idx == std::string::npos) return false;
    size_t i = idx + pat.size();
    while (i < s.size() && (s[i] == ' ' || s[i] == '\t')) i++;
    if (i >= s.size() || s[i] != ':') return false;
    i++;
    while (i < s.size() && (s[i] == ' ' || s[i] == '\t')) i++;
    char *end = nullptr;
    double v = std::strtod(s.c_str() + i, &end);
    if (end == s.c_str() + i) return false;
    out = (int64_t)v;
    return true;
}

struct Node {
    int val;
    Node *left;
    Node *right;
};

static Node *make_tree(int depth, int val) {
    if (depth <= 0) return nullptr;
    Node *n = new Node{val, make_tree(depth - 1, val * 2 + 1), make_tree(depth - 1, val * 2 + 2)};
    return n;
}

static void walk(Node *n, uint64_t &h, int &nodes) {
    if (!n) return;
    h = fnv1a64_u64(h, (uint64_t)(uint32_t)n->val);
    nodes++;
    walk(n->left, h, nodes);
    walk(n->right, h, nodes);
}

static void free_tree(Node *n) {
    if (!n) return;
    free_tree(n->left);
    free_tree(n->right);
    delete n;
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int depth = (mode == "bench") ? 18 : 12;
    int64_t ov = 0;
    if (workload_i64("depth", ov)) depth = (int)ov;
    Node *root = make_tree(depth, 0);
    uint64_t h = FNV_OFFSET;
    int nodes = 0;
    walk(root, h, nodes);
    free_tree(root);
    std::printf("RESULT version=1 program=03-binary-trees mode=%s depth=%d nodes=%d checksum=%016llx\n",
                mode.c_str(), depth, nodes, (unsigned long long)h);
    return 0;
}
