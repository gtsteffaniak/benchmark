package main

import (
	"fmt"
	"os"

	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/compute"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/service"
)

func main() {
	cfg := service.ParseConfig(os.Args[1:])
	_ = compute.WarmMatrix(32)
	jobs, workers, stages, sum := service.Run(cfg)
	fmt.Printf("RESULT version=%d program=%s mode=%s jobs=%d workers=%d stages=%d checksum=%016x\n",
		1, "20-full-finale", cfg.Mode, jobs, workers, stages, sum)
}