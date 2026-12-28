#include "storage.hpp"
#include "fnv.hpp"
static uint32_t crc32_ieee(const std::vector<uint8_t> &data) {
    uint32_t crc = 0xffffffffu;
    for (uint8_t b : data) {
        crc ^= b;
        for (int i = 0; i < 8; i++) {
            uint32_t mask = -(crc & 1u);
            crc = (crc >> 1) ^ (0xedb88320u & mask);
        }
    }
    return ~crc;
}
static std::vector<uint8_t> compress_lz(const std::vector<uint8_t> &in) {
    if (in.size() < 4) return in;
    std::vector<uint8_t> out;
    size_t n = in.size();
    out.push_back((uint8_t)((n >> 24) & 0xff));
    out.push_back((uint8_t)((n >> 16) & 0xff));
    out.push_back((uint8_t)((n >> 8) & 0xff));
    out.push_back((uint8_t)(n & 0xff));
    for (size_t i = 0; i < n; ) {
        size_t best_off = 0, best_len = 0;
        for (size_t off = 1; off <= 255 && i >= off; off++) {
            size_t ln = 0;
            while (i + ln < n && in[i - off + ln] == in[i + ln] && ln < 255) ln++;
            if (ln > best_len) { best_len = ln; best_off = off; }
        }
        if (best_len >= 3) {
            out.push_back(0);
            out.push_back((uint8_t)best_off);
            out.push_back((uint8_t)best_len);
            i += best_len;
        } else {
            out.push_back(in[i]);
            i++;
        }
    }
    return out;
}
Lru::Lru(int cap) : cap_(cap) {}
void Lru::put(const std::string &k, int v) {
    if (!data_.count(k)) order_.push_back(k);
    data_[k] = v;
    while ((int)order_.size() > cap_) {
        std::string del = order_.front();
        order_.erase(order_.begin());
        data_.erase(del);
    }
}
int64_t Lru::sum() const {
    int64_t s = 0;
    for (auto &kv : data_) s += kv.second;
    return s;
}
Engine::Engine() : stats_(0) {}
void Engine::replay(const std::vector<uint8_t> &seed) {
    std::lock_guard<std::mutex> g(mu_);
    wal_ = compress_lz(seed);
    stats_ = crc32_ieee(wal_);
}
void Engine::record(int job, uint64_t hash) {
    std::lock_guard<std::mutex> g(mu_);
    keys_[job] = hash;
    stats_ = fnv_u64(stats_, hash);
}
uint64_t Engine::stats() {
    std::lock_guard<std::mutex> g(mu_);
    return stats_;
}
