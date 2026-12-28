#pragma once
#include "scheduler.hpp"
#include "storage.hpp"
#include <cstdint>
uint64_t metrics_emit(const Lru &cache, Engine &db, Scheduler &sched);
