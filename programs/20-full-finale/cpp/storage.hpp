#pragma once
#include <cstdint>
#include <mutex>
#include <string>
#include <unordered_map>
#include <vector>
class Lru {
public:
    explicit Lru(int cap);
    void put(const std::string &k, int v);
    int64_t sum() const;
private:
    int cap_;
    std::vector<std::string> order_;
    std::unordered_map<std::string, int> data_;
};
class Engine {
public:
    Engine();
    void replay(const std::vector<uint8_t> &seed);
    void record(int job, uint64_t hash);
    uint64_t stats();
private:
    std::mutex mu_;
    std::vector<uint8_t> wal_;
    std::unordered_map<int, uint64_t> keys_;
    uint64_t stats_;
};
