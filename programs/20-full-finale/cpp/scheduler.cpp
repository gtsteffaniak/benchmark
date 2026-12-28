#include "scheduler.hpp"
Scheduler::Scheduler(int stages) : stages_(stages < 1 ? 1 : stages) {}
void Scheduler::enqueue(int job) {
    std::lock_guard<std::mutex> g(mu_);
    queue_.push_back(job);
}
void Scheduler::mark_done(int job) {
    std::lock_guard<std::mutex> g(mu_);
    done_.insert(job);
}
int Scheduler::depth() {
    std::lock_guard<std::mutex> g(mu_);
    return (int)queue_.size() - (int)done_.size();
}
int Scheduler::stages() const { return stages_; }
