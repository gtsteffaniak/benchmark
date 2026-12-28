package storage

import (
	"hash/crc32"
	"sync"

	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/fnv"
)

type Engine struct {
	mu    sync.Mutex
	wal   []byte
	keys  map[int]uint64
	stats uint64
}

func NewEngine() *Engine {
	return &Engine{keys: map[int]uint64{}}
}

func (e *Engine) Replay(seed []byte) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.wal = append(e.wal[:0], seed...)
	e.wal = compressLZ(e.wal)
	e.stats = uint64(crc32.ChecksumIEEE(e.wal))
}

func (e *Engine) Record(job int, hash uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.keys[job] = hash
	e.stats = fnv.U64(e.stats, hash)
}

func (e *Engine) Stats() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stats
}

func compressLZ(in []byte) []byte {
	if len(in) < 4 {
		return append([]byte(nil), in...)
	}
	out := make([]byte, 0, len(in)+4)
	out = append(out, byte(len(in)>>24), byte(len(in)>>16), byte(len(in)>>8), byte(len(in)))
	for i := 0; i < len(in); i++ {
		bestOff, bestLen := 0, 0
		for off := 1; off <= 255 && i-off >= 0; off++ {
			ln := 0
			for i+ln < len(in) && in[i-off+ln] == in[i+ln] && ln < 255 {
				ln++
			}
			if ln > bestLen {
				bestLen, bestOff = ln, off
			}
		}
		if bestLen >= 3 {
			out = append(out, 0, byte(bestOff), byte(bestLen))
			i += bestLen - 1
		} else {
			out = append(out, in[i])
		}
	}
	return out
}