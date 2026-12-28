#pragma once
#include <cstdint>
#include <functional>
#include <utility>
#include <vector>
struct ResultItem { int id; uint64_t hash; };
class Pool {
public:
    explicit Pool(int workers);
    std::vector<ResultItem> run(const std::vector<std::function<std::pair<int,uint64_t>()>> &jobs);
private:
    int workers_;
};
