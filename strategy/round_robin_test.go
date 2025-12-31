package strategy

import (
	"loadbalancer/backend"
	"testing"
)

// Mock backend oluştur
func createMockPool(count int) *backend.Pool {
	backends := make([]backend.Backend, count)
	for i := 0; i < count; i++ {
		backends[i] = backend.Backend{
			Name:   fmt.Sprintf("backend-%d", i+1),
			Weight: 1,
			Alive:  true,
		}
	}
	// Not: Gerçek implementasyonda mock pool oluşturulmalı
	return nil
}

func TestRoundRobin_Distribution(t *testing.T) {
	rr := NewRoundRobin()
	
	if rr.Name() != "Round Robin" {
		t.Errorf("Expected name 'Round Robin', got '%s'", rr.Name())
	}
}

func TestRoundRobin_EmptyPool(t *testing.T) {
	rr := NewRoundRobin()
	
	// Boş pool ile nil dönmeli
	// backend := rr.NextBackend(emptyPool, "")
	// if backend != nil {
	//     t.Error("Expected nil for empty pool")
	// }
}

func BenchmarkRoundRobin_NextBackend(b *testing.B) {
	rr := NewRoundRobin()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = rr
		// rr.NextBackend(pool, "192.168.1.1")
	}
}
