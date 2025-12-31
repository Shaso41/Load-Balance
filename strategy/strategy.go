package strategy

import (
	"loadbalancer/backend"
)

// Strategy yük dengeleme stratejisi arayüzü
type Strategy interface {
	// NextBackend bir sonraki backend'i seçer
	NextBackend(pool *backend.Pool, clientIP string) *backend.Backend
	
	// Name strateji adını döndürür
	Name() string
}

// StrategyType strateji türleri
type StrategyType string

const (
	RoundRobin         StrategyType = "round_robin"
	LeastConnections   StrategyType = "least_connections"
	IPHash             StrategyType = "ip_hash"
	WeightedRoundRobin StrategyType = "weighted_round_robin"
)

// NewStrategy strateji tipine göre yeni strateji oluşturur
func NewStrategy(strategyType string) Strategy {
	switch StrategyType(strategyType) {
	case LeastConnections:
		return NewLeastConnections()
	case IPHash:
		return NewIPHash()
	case WeightedRoundRobin:
		return NewWeightedRoundRobin()
	case RoundRobin:
		fallthrough
	default:
		return NewRoundRobin()
	}
}
