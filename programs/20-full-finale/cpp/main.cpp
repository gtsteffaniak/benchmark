#include "compute.hpp"
#include "service.hpp"
#include <cstdio>
#include <string>
#include <vector>

int main(int argc, char **argv) {
    std::vector<std::string> args;
    for (int i = 1; i < argc; i++) args.push_back(argv[i]);
    Config cfg = parse_config(args);
    (void)warm_matrix(32);
    int jobs = 0, workers = 0, stages = 0;
    uint64_t sum = 0;
    service_run(cfg, jobs, workers, stages, sum);
    std::printf("RESULT version=1 program=20-full-finale mode=%s jobs=%d workers=%d stages=%d checksum=%016llx\n",
                cfg.mode.c_str(), jobs, workers, stages, (unsigned long long)sum);
    return 0;
}
