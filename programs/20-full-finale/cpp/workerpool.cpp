#include "workerpool.hpp"
#include <mutex>
#include <thread>
Pool::Pool(int workers) : workers_(workers < 1 ? 1 : workers) {}
std::vector<ResultItem> Pool::run(const std::vector<std::function<std::pair<int,uint64_t>()>> &jobs) {
    std::vector<ResultItem> out;
    if (jobs.empty()) return out;
    std::mutex mu;
    size_t next = 0;
    auto worker = [&]() {
        while (true) {
            size_t i;
            {
                std::lock_guard<std::mutex> g(mu);
                if (next >= jobs.size()) return;
                i = next++;
            }
            auto r = jobs[i]();
            std::lock_guard<std::mutex> g(mu);
            out.push_back(ResultItem{r.first, r.second});
        }
    };
    std::vector<std::thread> threads;
    for (int w = 0; w < workers_; w++) threads.emplace_back(worker);
    for (auto &t : threads) t.join();
    return out;
}
