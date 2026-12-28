#pragma once
#include <mutex>
#include <unordered_set>
#include <vector>
class Scheduler {
public:
    explicit Scheduler(int stages);
    void enqueue(int job);
    void mark_done(int job);
    int depth();
    int stages() const;
private:
    int stages_;
    std::mutex mu_;
    std::vector<int> queue_;
    std::unordered_set<int> done_;
};
