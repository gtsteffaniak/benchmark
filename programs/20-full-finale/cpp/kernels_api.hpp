#pragma once
#include "workerpool.hpp"
#include <cstdint>
#include <utility>
#include <vector>
std::vector<std::pair<int, uint64_t (*)()>> kernel_catalog();
uint64_t kernel_fold(std::vector<ResultItem> results);
