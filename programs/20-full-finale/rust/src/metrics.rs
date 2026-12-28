use crate::fnv;
use crate::scheduler::Scheduler;
use crate::storage::{Engine, Lru};

pub fn emit(cache: &Lru, db: &Engine, sched: &Scheduler) -> u64 {
    let mut h = fnv::OFFSET;
    h = fnv::u64(h, cache.sum() as u64);
    h = fnv::u64(h, db.stats());
    h = fnv::u64(h, sched.depth() as u64);
    h = fnv::u64(h, sched.stages() as u64);
    h
}
