package service

import (
	"os"
	"strconv"

	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernels"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/metrics"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/scheduler"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/storage"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/workerpool"
)

const program = "20-full-finale"
const version = 1

type Config struct {
	Mode     string
	Workers  int
	Stages   int
}

func ParseConfig(args []string) Config {
	cfg := Config{Mode: "verify", Workers: 8, Stages: 3}
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			cfg.Mode = a[7:]
		}
	}
	if cfg.Mode == "bench" {
		cfg.Workers = 16
		cfg.Stages = 5
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		// workload overrides parsed in harness only
		_ = raw
	}
	if w := os.Getenv("FINALE_WORKERS"); w != "" {
		if n, err := strconv.Atoi(w); err == nil && n > 0 {
			cfg.Workers = n
		}
	}
	return cfg
}

func Run(cfg Config) (jobs int, workers int, stages int, checksum uint64) {
	db := storage.NewEngine()
	db.Replay(WALSeed(cfg.Mode))
	cache := storage.NewLRU(128)
	for i := 0; i < 256; i++ {
		cache.Put("k"+strconv.Itoa(i), i)
	}
	sched := scheduler.New(cfg.Stages)
	catalog := kernels.Catalog()
	jobs = len(catalog)
	pool := workerpool.New(cfg.Workers)
	var wpJobs []workerpool.Job
	for _, spec := range catalog {
		spec := spec
		sched.Enqueue(spec.ID)
		wpJobs = append(wpJobs, func() (int, uint64) {
			h := spec.Run()
			db.Record(spec.ID, h)
			return spec.ID, h
		})
	}
	results := pool.Run(wpJobs)
	metrics.Emit(cache, db, sched)
	checksum = kernels.Fold(results)
	return jobs, cfg.Workers, cfg.Stages, checksum
}

func WALSeed(mode string) []byte {
	if mode == "bench" {
		return []byte("wal-bench-seed-v1-padding-0123456789abcdef")
	}
	return []byte("wal-verify-seed")
}