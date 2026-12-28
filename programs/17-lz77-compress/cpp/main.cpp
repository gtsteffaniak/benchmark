#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <algorithm>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;
static const int WINDOW = 4096;
static const int LOOK = 16;

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) h ^= (x >> shift) & 0xff, h *= FNV_PRIME;
    return h;
}

static std::vector<uint8_t> compress(const std::vector<uint8_t> &data) {
    std::vector<uint8_t> out;
    size_t i = 0;
    while (i < data.size()) {
        int best_len = 0, best_dist = 0;
        size_t start = i > (size_t)WINDOW ? i - WINDOW : 0;
        for (size_t j = start; j < i; j++) {
            int length = 0;
            while (length < LOOK && i + length < data.size() && data[j + length] == data[i + length]) length++;
            if (length > best_len) {
                best_len = length;
                best_dist = (int)(i - j);
            }
        }
        if (best_len >= 3) {
            out.push_back((uint8_t)((best_dist >> 8) & 0xff));
            out.push_back((uint8_t)(best_dist & 0xff));
            out.push_back((uint8_t)best_len);
            i += (size_t)best_len;
        } else {
            out.push_back(0);
            out.push_back(data[i++]);
        }
    }
    return out;
}

static std::vector<uint8_t> decompress(const std::vector<uint8_t> &comp, size_t orig_len) {
    std::vector<uint8_t> out;
    out.reserve(orig_len);
    size_t i = 0;
    while (i < comp.size() && out.size() < orig_len) {
        if (comp[i] == 0) {
            out.push_back(comp[i + 1]);
            i += 2;
        } else {
            int dist = (comp[i] << 8) | comp[i + 1];
            int ln = comp[i + 2];
            i += 3;
            size_t pos = out.size() - dist;
            for (int k = 0; k < ln; k++) out.push_back(out[pos++]);
        }
    }
    return out;
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    std::string fixture;
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
        else if (!a.empty() && a[0] != '-') fixture = a;
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int maxb = mode == "bench" ? 20971520 : 524288;
    if (const char *fx = std::getenv("BENCH_FIXTURE"); fx) fixture = fx;
    bool useBenchGen = (mode == "bench" && fixture.empty());
    if (fixture.empty() && mode == "verify") fixture = "../fixtures/payload-tiny.bin";
    std::vector<uint8_t> data;
    if (useBenchGen) {
        data.resize((size_t)maxb);
        uint8_t v = 0x11;
        for (int i = 0; i < maxb; i++) {
            data[(size_t)i] = v;
            v = (uint8_t)((int)v + 131) & 0xff;
        }
    } else {
        std::ifstream in(fixture, std::ios::binary);
        data.resize((size_t)maxb);
        in.read((char *)data.data(), maxb);
        data.resize((size_t)in.gcount());
    }
    auto comp = compress(data);
    auto back = decompress(comp, data.size());
    if (back != data) return 2;
    uint32_t crc = 0xffffffffu;
    for (uint8_t b : data) {
        crc ^= b;
        for (int bit = 0; bit < 8; bit++) {
            if (crc & 1) crc = (crc >> 1) ^ 0xedb88320u;
            else crc >>= 1;
        }
    }
    crc = ~crc;
    int ratio = (int)((comp.size() * 1000000ULL) / std::max<size_t>(1, data.size()));
    uint64_t h = FNV_OFFSET;
    h = fnv1a64_u64(h, data.size());
    h = fnv1a64_u64(h, comp.size());
    h = fnv1a64_u64(h, crc);
    std::printf("RESULT version=1 program=17-lz77-compress mode=%s bytes=%zu ratio_ppm=%d crc32=%08x checksum=%016llx\n",
                mode.c_str(), data.size(), ratio, crc, (unsigned long long)h);
}