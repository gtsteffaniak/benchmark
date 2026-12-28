#include "fnv.hpp"
#include "kernels.hpp"

namespace {

struct Node {
    int val;
    Node *left;
    Node *right;
};

Node *make_tree(int depth, int val) {
    if (depth <= 0) return nullptr;
    return new Node{val, make_tree(depth - 1, val * 2 + 1), make_tree(depth - 1, val * 2 + 2)};
}

void walk(Node *n, uint64_t &h) {
    if (!n) return;
    h = fnv_u64(h, (uint64_t)(uint32_t)n->val);
    walk(n->left, h);
    walk(n->right, h);
}

void free_tree(Node *n) {
    if (!n) return;
    free_tree(n->left);
    free_tree(n->right);
    delete n;
}

} // namespace

uint64_t k03_checksum() {
    Node *root = make_tree(12, 0);
    uint64_t h = FNV_OFFSET;
    walk(root, h);
    free_tree(root);
    return h;
}
