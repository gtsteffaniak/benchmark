import os

from finale import kernels, metrics
from finale.scheduler import Scheduler
from finale.storage import Engine, Lru
from finale.workerpool import Pool


def parse_config(args):
    mode = "verify"
    workers = 8
    stages = 3
    for a in args:
        if a.startswith("--mode="):
            mode = a.split("=", 1)[1]
    if mode == "bench":
        workers = 16
        stages = 5
    raw = os.environ.get("FINALE_WORKERS", "")
    if raw:
        try:
            n = int(raw)
            if n > 0:
                workers = n
        except ValueError:
            pass
    return mode, workers, stages


def wal_seed(mode: str) -> bytes:
    if mode == "bench":
        return b"wal-bench-seed-v1-padding-0123456789abcdef"
    return b"wal-verify-seed"


def run(mode: str, workers: int, stages: int):
    db = Engine()
    db.replay(wal_seed(mode))
    cache = Lru(128)
    for i in range(256):
        cache.put(f"k{i}", i)
    sched = Scheduler(stages)
    catalog = kernels.catalog()
    pool = Pool(workers)
    jobs = []
    for job_id, fn in catalog:
        sched.enqueue(job_id)

        def make(job_id=job_id, fn=fn):
            def job():
                h = fn()
                db.record(job_id, h)
                return job_id, h

            return job

        jobs.append(make())
    results = pool.run(jobs)
    metrics.emit(cache, db, sched)
    checksum = kernels.fold(results)
    return len(catalog), workers, stages, checksum
