#include "fnv.hpp"
#include "kernels.hpp"
#include <algorithm>
#include <chrono>
#include <deque>
#include <mutex>
#include <thread>
#include <vector>

uint64_t k15_checksum() {
    constexpr int transfers = 100000;
    constexpr int producers = 2;
    constexpr int consumers = 2;
    constexpr int capacity = 1024;
    std::deque<int> ring;
    std::mutex lock;
    std::vector<int> collected;
    std::mutex col_mu;
    auto produce = [&](int n) {
        for (int i = 0; i < n; i++) {
            int val = i * 17 + 3;
            while (true) {
                {
                    std::lock_guard<std::mutex> g(lock);
                    if ((int)ring.size() < capacity) {
                        ring.push_back(val);
                        break;
                    }
                }
                std::this_thread::sleep_for(std::chrono::microseconds(10));
            }
        }
    };
    auto consume = [&](int n) {
        int got = 0;
        while (got < n) {
            int item = 0;
            bool have = false;
            {
                std::lock_guard<std::mutex> g(lock);
                if (!ring.empty()) {
                    item = ring.front();
                    ring.pop_front();
                    have = true;
                }
            }
            if (!have) {
                std::this_thread::sleep_for(std::chrono::microseconds(10));
                continue;
            }
            got++;
            std::lock_guard<std::mutex> g(col_mu);
            collected.push_back(item);
        }
    };
    std::vector<std::thread> threads;
    for (int i = 0; i < producers; i++) {
        int n = transfers / producers + (i < transfers % producers ? 1 : 0);
        threads.emplace_back(produce, n);
    }
    for (int i = 0; i < consumers; i++) {
        int n = transfers / consumers + (i < transfers % consumers ? 1 : 0);
        threads.emplace_back(consume, n);
    }
    for (auto &t : threads) t.join();
    std::sort(collected.begin(), collected.end());
    uint64_t h = FNV_OFFSET;
    for (int v : collected) h = fnv_u64(h, (uint64_t)v);
    return h;
}
