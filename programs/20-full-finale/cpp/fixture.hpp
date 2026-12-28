#pragma once
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <iterator>
#include <string>

// Paths are relative to programs/20-full-finale/cpp, the finale working directory.
inline std::ifstream open_fixture(const char *path) {
    std::ifstream in(path, std::ios::binary);
    if (!in) {
        std::fprintf(stderr, "open fixture: %s\n", path);
        std::exit(1);
    }
    return in;
}

inline std::string read_fixture(const char *path) {
    std::ifstream in = open_fixture(path);
    return std::string(std::istreambuf_iterator<char>(in), std::istreambuf_iterator<char>());
}
