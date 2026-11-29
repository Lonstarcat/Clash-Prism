package mihomo

import "sync"

// TrafficPoint represents a single 1-second traffic sample.
type TrafficPoint struct {
	Timestamp int64 `json:"ts"`
	Down      int64 `json:"down"`
	Up        int64 `json:"up"`
	Valid     bool  `json:"valid"`
}

// RingBuffer stores a bounded sliding window of traffic samples with zero unbounded growth.
type RingBuffer struct {
	mu    sync.RWMutex
	buf   []TrafficPoint
	cap   int
	head  int
	count int
}

func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = 120
	}
	return &RingBuffer{
		buf: make([]TrafficPoint, capacity),
		cap: capacity,
	}
}

func (r *RingBuffer) Push(p TrafficPoint) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf[r.head] = p
	r.head = (r.head + 1) % r.cap
	if r.count < r.cap {
		r.count++
	}
}

func (r *RingBuffer) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.count
}

func (r *RingBuffer) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.head = 0
	r.count = 0
}

// Last returns up to n most recent points in chronological order (oldest -> newest).
func (r *RingBuffer) Last(n int) []TrafficPoint {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if n <= 0 || r.count == 0 {
		return []TrafficPoint{}
	}
	if n > r.count {
		n = r.count
	}
	out := make([]TrafficPoint, n)
	start := (r.head - n + r.cap) % r.cap
	for i := 0; i < n; i++ {
		out[i] = r.buf[(start+i)%r.cap]
	}
	return out
}
