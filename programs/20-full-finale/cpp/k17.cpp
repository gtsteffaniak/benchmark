#include "fixture.hpp"
#include "fnv.hpp"
#include "kernels.hpp"
#include <vector>

namespace {

const int WINDOW = 4096;
const int LOOK = 16;

std::vector<uint8_t> compress(const std::vector<uint8_t> &data) {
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

std::vector<uint8_t> decompress(const std::vector<uint8_t> &comp, size_t orig_len) {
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

} // namespace

uint64_t k17_checksum() {
    constexpr int maxb = 524288;
    std::ifstream in = open_fixture("../../17-lz77-compress/fixtures/payload-tiny.bin");
    std::vector<uint8_t> data((size_t)maxb);
    in.read((char *)data.data(), maxb);
    data.resize((size_t)in.gcount());

    auto comp = compress(data);
    auto back = decompress(comp, data.size());
    if (back != data) std::exit(2);
    uint32_t crc = 0xffffffffu;
    for (uint8_t b : data) {
        crc ^= b;
        for (int bit = 0; bit < 8; bit++) {
            if (crc & 1) crc = (crc >> 1) ^ 0xedb88320u;
            else crc >>= 1;
        }
    }
    crc = ~crc;
    uint64_t h = FNV_OFFSET;
    h = fnv_u64(h, data.size());
    h = fnv_u64(h, comp.size());
    return fnv_u64(h, crc);
}
