package workerpool

import (
	"sync"
)

type Job func() (int, uint64)

type Result struct {
	ID   int
	Hash uint64
}

type Pool struct {
	workers int
}

func New(workers int) *Pool {
	if workers < 1 {
		workers = 1
	}
	return &Pool{workers: workers}
}

func (p *Pool) Run(jobs []Job) []Result {
	if len(jobs) == 0 {
		return nil
	}
	type work struct {
		idx int
		job Job
	}
	q := make(chan work, len(jobs))
	out := make(chan Result, len(jobs))
	var wg sync.WaitGroup
	for w := 0; w < p.workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range q {
				id, h := item.job()
				out <- Result{ID: id, Hash: h}
			}
		}()
	}
	for i, j := range jobs {
		q <- work{idx: i, job: j}
	}
	close(q)
	go func() {
		wg.Wait()
		close(out)
	}()
	results := make([]Result, 0, len(jobs))
	for r := range out {
		results = append(results, r)
	}
	return results
}