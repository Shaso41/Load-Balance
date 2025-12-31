package backend

import (
	"loadbalancer/config"
	"sync"
)

// Pool backend sunucu havuzunu yönetir
type Pool struct {
	backends []*Backend
	mu       sync.RWMutex
}

// NewPool yapılandırmadan yeni bir havuz oluşturur
func NewPool(configs []config.BackendConfig) (*Pool, error) {
	pool := &Pool{
		backends: make([]*Backend, 0, len(configs)),
	}

	for _, cfg := range configs {
		backend, err := NewBackend(cfg.Name, cfg.URL, cfg.Weight)
		if err != nil {
			return nil, err
		}
		pool.backends = append(pool.backends, backend)
	}

	return pool, nil
}

// GetBackends tüm backend'leri döndürür
func (p *Pool) GetBackends() []*Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.backends
}

// GetAliveBackends sadece aktif backend'leri döndürür
func (p *Pool) GetAliveBackends() []*Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	alive := make([]*Backend, 0)
	for _, b := range p.backends {
		if b.IsAlive() {
			alive = append(alive, b)
		}
	}
	return alive
}

// GetBackend indeksle backend döndürür
func (p *Pool) GetBackend(index int) *Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	if index < 0 || index >= len(p.backends) {
		return nil
	}
	return p.backends[index]
}

// Size havuzdaki toplam backend sayısını döndürür
func (p *Pool) Size() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.backends)
}

// AliveCount aktif backend sayısını döndürür
func (p *Pool) AliveCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	count := 0
	for _, b := range p.backends {
		if b.IsAlive() {
			count++
		}
	}
	return count
}

// MarkBackendStatus bir backend'in durumunu günceller
func (p *Pool) MarkBackendStatus(url string, alive bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	for _, b := range p.backends {
		if b.URL.String() == url {
			b.SetAlive(alive)
			return
		}
	}
}

// GetStats havuz istatistiklerini döndürür
func (p *Pool) GetStats() map[string]interface{} {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	backends := make([]map[string]interface{}, 0, len(p.backends))
	for _, b := range p.backends {
		backends = append(backends, map[string]interface{}{
			"name":               b.Name,
			"url":                b.URL.String(),
			"alive":              b.IsAlive(),
			"active_connections": b.GetConnections(),
			"weight":             b.Weight,
		})
	}
	
	return map[string]interface{}{
		"total_backends": len(p.backends),
		"alive_backends": p.AliveCount(),
		"backends":       backends,
	}
}
