package metrics

import (
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/fnv"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/scheduler"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/storage"
)

func Emit(cache *storage.LRU, db *storage.Engine, sched *scheduler.Scheduler) uint64 {
	h := fnv.Offset
	h = fnv.U64(h, uint64(cache.Sum()))
	h = fnv.U64(h, db.Stats())
	h = fnv.U64(h, uint64(sched.Depth()))
	h = fnv.U64(h, uint64(sched.Stages()))
	return h
}