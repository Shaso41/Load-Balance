package strategy

import (
	"loadbalancer/backend"
	"sync"
)

// WeightedRoundRobin ağırlıklı round robin stratejisi
// Ağırlığı yüksek sunucular daha fazla trafik alır
type WeightedRoundRobin struct {
	current     int
	currentWeight int
	mu          sync.Mutex
}

// NewWeightedRoundRobin yeni Weighted Round Robin stratejisi oluşturur
func NewWeightedRoundRobin() *WeightedRoundRobin {
	return &WeightedRoundRobin{
		current:     -1,
		currentWeight: 0,
	}
}

// NextBackend ağırlıklara göre backend seçer
func (w *WeightedRoundRobin) NextBackend(pool *backend.Pool, _ string) *backend.Backend {
	w.mu.Lock()
	defer w.mu.Unlock()

	backends := pool.GetAliveBackends()
	if len(backends) == 0 {
		return nil
	}

	// GCD ve maksimum ağırlığı hesapla
	gcd := gcdOfBackends(backends)
	maxWeight := maxWeightOfBackends(backends)

	for {
		w.current = (w.current + 1) % len(backends)
		
		if w.current == 0 {
			w.currentWeight = w.currentWeight - gcd
			if w.currentWeight <= 0 {
				w.currentWeight = maxWeight
				if w.currentWeight == 0 {
					return nil
				}
			}
		}

		if backends[w.current].Weight >= w.currentWeight {
			return backends[w.current]
		}
	}
}

// gcdOfBackends tüm backend ağırlıklarının EBOB'unu hesaplar
func gcdOfBackends(backends []*backend.Backend) int {
	if len(backends) == 0 {
		return 0
	}

	result := backends[0].Weight
	for i := 1; i < len(backends); i++ {
		result = gcd(result, backends[i].Weight)
	}
	return result
}

// gcd iki sayının EBOB'unu hesaplar
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// maxWeightOfBackends en yüksek ağırlığı döndürür
func maxWeightOfBackends(backends []*backend.Backend) int {
	max := 0
	for _, b := range backends {
		if b.Weight > max {
			max = b.Weight
		}
	}
	return max
}

// Name strateji adını döndürür
func (w *WeightedRoundRobin) Name() string {
	return "Weighted Round Robin"
}
