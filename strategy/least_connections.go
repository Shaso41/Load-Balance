package strategy

import (
	"loadbalancer/backend"
)

// LeastConnections en az bağlantısı olan backend'i seçen strateji
type LeastConnections struct{}

// NewLeastConnections yeni Least Connections stratejisi oluşturur
func NewLeastConnections() *LeastConnections {
	return &LeastConnections{}
}

// NextBackend en az bağlantısı olan backend'i döndürür
func (l *LeastConnections) NextBackend(pool *backend.Pool, _ string) *backend.Backend {
	backends := pool.GetAliveBackends()
	if len(backends) == 0 {
		return nil
	}

	var selected *backend.Backend
	minConnections := int64(^uint64(0) >> 1) // MaxInt64

	for _, b := range backends {
		connections := b.GetConnections()
		if connections < minConnections {
			minConnections = connections
			selected = b
		}
	}

	return selected
}

// Name strateji adını döndürür
func (l *LeastConnections) Name() string {
	return "Least Connections"
}
