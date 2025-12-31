package metrics

import (
	"strings"
	"testing"
	"time"
)

func TestMetrics_Counters(t *testing.T) {
	m := NewMetrics()

	m.RecordRequest()
	m.RecordRequest()
	m.RecordSuccess()
	m.RecordFailure()

	stats := m.GetStats()

	if stats["total_requests"].(uint64) != 2 {
		t.Errorf("Expected 2 total requests, got %v", stats["total_requests"])
	}
	if stats["successful_requests"].(uint64) != 1 {
		t.Errorf("Expected 1 successful request, got %v", stats["successful_requests"])
	}
	if stats["failed_requests"].(uint64) != 1 {
		t.Errorf("Expected 1 failed request, got %v", stats["failed_requests"])
	}
}

func TestMetrics_BackendTracking(t *testing.T) {
	m := NewMetrics()

	m.RecordBackendRequest("backend-1")
	m.RecordBackendRequest("backend-1")
	m.RecordBackendRequest("backend-2")
	m.RecordBackendError("backend-1")

	stats := m.GetStats()
	backends := stats["backends"].(map[string]map[string]uint64)

	if backends["backend-1"]["requests"] != 2 {
		t.Errorf("Expected 2 requests for backend-1")
	}
	if backends["backend-1"]["errors"] != 1 {
		t.Errorf("Expected 1 error for backend-1")
	}
	if backends["backend-2"]["requests"] != 1 {
		t.Errorf("Expected 1 request for backend-2")
	}
}

func TestMetrics_Latency(t *testing.T) {
	m := NewMetrics()

	m.RecordLatency(5 * time.Millisecond)
	m.RecordLatency(50 * time.Millisecond)
	m.RecordLatency(500 * time.Millisecond)
}

func TestMetrics_Connections(t *testing.T) {
	m := NewMetrics()

	m.IncrementConnections()
	m.IncrementConnections()
	m.DecrementConnections()

	stats := m.GetStats()
	if stats["active_connections"].(int64) != 1 {
		t.Errorf("Expected 1 active connection")
	}
}

func TestMetrics_PrometheusOutput(t *testing.T) {
	m := NewMetrics()

	m.RecordRequest()
	m.RecordSuccess()
	m.SetHealthyBackends(2)
	m.SetTotalBackends(3)

	output := m.generatePrometheusOutput()

	// Prometheus formatını kontrol et
	if !strings.Contains(output, "loadbalancer_requests_total 1") {
		t.Error("Missing total requests metric")
	}
	if !strings.Contains(output, "loadbalancer_healthy_backends 2") {
		t.Error("Missing healthy backends metric")
	}
	if !strings.Contains(output, "# TYPE") {
		t.Error("Missing TYPE annotations")
	}
	if !strings.Contains(output, "# HELP") {
		t.Error("Missing HELP annotations")
	}
}

func BenchmarkMetrics_RecordRequest(b *testing.B) {
	m := NewMetrics()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			m.RecordRequest()
		}
	})
}

func BenchmarkMetrics_RecordLatency(b *testing.B) {
	m := NewMetrics()
	duration := 10 * time.Millisecond

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			m.RecordLatency(duration)
		}
	})
}
