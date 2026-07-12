package prometheus

import "sync/atomic"

type HistogramVec struct {
	MetricVec
}

func (h *HistogramVec) Observe(v float64, labels map[string]string) {
	// Logic to get metric and update lastActive
	h.mu.RLock()
	entry := h.metricMap[hash(labels)]
	h.mu.RUnlock()
	if entry != nil {
		h.updateLastActive(entry)
		entry.metric.(Histogram).Observe(v)
	}
}