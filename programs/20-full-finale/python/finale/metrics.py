from finale.fnv import OFFSET, u64


def emit(cache, db, sched) -> int:
    h = OFFSET
    h = u64(h, cache.sum())
    h = u64(h, db.stats())
    h = u64(h, sched.depth())
    h = u64(h, sched.stages)
    return h
