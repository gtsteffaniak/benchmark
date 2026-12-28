#include <algorithm>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <deque>
#include <mutex>
#include <string>
#include <thread>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) {
        h ^= (uint64_t)((x >> shift) & 0xff);
        h *= FNV_PRIME;
    }
    return h;
}

int main(int argc, char** argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    int transfers = (mode == "bench") ? 5000000 : 100000;
    int producers = (mode == "bench") ? 4 : 2;
    int consumers = (mode == "bench") ? 4 : 2;
    int capacity = (mode == "bench") ? 4096 : 1024;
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
    for (auto& t : threads) t.join();
    std::sort(collected.begin(), collected.end());
    uint64_t h = FNV_OFFSET;
    for (int v : collected) h = fnv1a64_u64(h, (uint64_t)v);
    std::printf("RESULT version=1 program=15-atomic-ring-contention mode=%s transfers=%d producers=%d consumers=%d checksum=%016llx\n",
                mode.c_str(), transfers, producers, consumers, (unsigned long long)h);
}