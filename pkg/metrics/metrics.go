package metrics

import (
	"sync"
	"sync/atomic"
)

type Registry struct {
	requests     atomic.Int64
	topics       atomic.Int64
	responses    atomic.Int64
	taskFailures atomic.Int64
	mu           sync.RWMutex
	latency      map[string]int64
}

func New() *Registry             { return &Registry{latency: map[string]int64{}} }
func (r *Registry) Request()     { r.requests.Add(1) }
func (r *Registry) Topic()       { r.topics.Add(1) }
func (r *Registry) Response()    { r.responses.Add(1) }
func (r *Registry) TaskFailure() { r.taskFailures.Add(1) }
func (r *Registry) Observe(route string,
	millis int64,
) {
	r.mu.Lock()
	r.latency[route] += millis
	r.mu.Unlock()
}
func (r *Registry) Snapshot() map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	routes := map[string]int64{}
	for k, v := range r.latency {
		routes[k] = v
	}
	return map[string]any{"requests": r.requests.Load(), "topics": r.topics.Load(), "responses": r.responses.Load(), "task_failures": r.taskFailures.Load(), "route_latency_ms": routes}
}
