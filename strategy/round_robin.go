package strategy

import (
	"loadbalancer/backend"
	"sync/atomic"
)

// RoundRobin sırayla backend seçen strateji
type RoundRobin struct {
	current uint64
}

// NewRoundRobin yeni Round Robin stratejisi oluşturur
func NewRoundRobin() *RoundRobin {
	return &RoundRobin{
		current: 0,
	}
}

// NextBackend sıradaki backend'i döndürür
func (r *RoundRobin) NextBackend(pool *backend.Pool, _ string) *backend.Backend {
	backends := pool.GetAliveBackends()
	if len(backends) == 0 {
		return nil
	}

	// Atomik olarak sayacı artır
	next := atomic.AddUint64(&r.current, 1)
	
	// Modulo ile sıradaki backend'i seç
	index := (next - 1) % uint64(len(backends))
	
	return backends[index]
}

// Name strateji adını döndürür
func (r *RoundRobin) Name() string {
	return "Round Robin"
}
