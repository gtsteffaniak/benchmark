package storage

type LRU struct {
	cap   int
	order []string
	data  map[string]int
}

func NewLRU(cap int) *LRU {
	return &LRU{cap: cap, data: map[string]int{}}
}

func (l *LRU) Put(k string, v int) {
	if _, ok := l.data[k]; !ok {
		l.order = append(l.order, k)
	}
	l.data[k] = v
	for len(l.order) > l.cap {
		del := l.order[0]
		l.order = l.order[1:]
		delete(l.data, del)
	}
}

func (l *LRU) Sum() int64 {
	var s int64
	for _, v := range l.data {
		s += int64(v)
	}
	return s
}