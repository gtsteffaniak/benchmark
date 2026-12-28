#include "fnv.hpp"
#include "kernels.hpp"

uint64_t k01_checksum() {
    return fnv_str("benchmark-hello-v1");
}
