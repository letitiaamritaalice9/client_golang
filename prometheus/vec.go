package prometheus

import (
	"sync"
	"sync/atomic"
	"time"
)

type MetricVecOpts struct {
	TTL time.Duration
}

type metricEntry struct {
	metric     Metric
	lastActive int64
}

type MetricVec struct {
	mu        sync.RWMutex
	metricMap map[string]*metricEntry
	ttl       time.Duration
}

func (m *MetricVec) startJanitor() {
	if m.ttl <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(m.ttl / 2)
		for range ticker.C {
			m.prune()
		}
	}()
}

func (m *MetricVec) prune() {
	now := time.Now().UnixNano()
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, entry := range m.metricMap {
		if now-atomic.LoadInt64(&entry.lastActive) > m.ttl.Nanoseconds() {
			delete(m.metricMap, k)
		}
	}
}

func (m *MetricVec) updateLastActive(entry *metricEntry) {
	atomic.StoreInt64(&entry.lastActive, time.Now().UnixNano())
}