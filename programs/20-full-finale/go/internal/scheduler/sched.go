package scheduler

import "sync"

type Stage struct {
	ID    int
	Ready bool
}

type Scheduler struct {
	stages int
	mu     sync.Mutex
	queue  []int
	done   map[int]struct{}
}

func New(stages int) *Scheduler {
	if stages < 1 {
		stages = 1
	}
	return &Scheduler{stages: stages, done: map[int]struct{}{}}
}

func (s *Scheduler) Enqueue(job int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue = append(s.queue, job)
}

func (s *Scheduler) MarkDone(job int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.done[job] = struct{}{}
}

func (s *Scheduler) Depth() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.queue) - len(s.done)
}

func (s *Scheduler) Stages() int { return s.stages }