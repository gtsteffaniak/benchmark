#pragma once
#include <cstdint>
#include <string>
#include <vector>
struct Config {
    std::string mode;
    int workers;
    int stages;
};
Config parse_config(const std::vector<std::string> &args);
std::vector<uint8_t> wal_seed(const std::string &mode);
void service_run(const Config &cfg, int &jobs, int &workers, int &stages, uint64_t &checksum);
