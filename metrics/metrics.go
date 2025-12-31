package metrics

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Metrics Prometheus uyumlu metrik toplama sistemi
type Metrics struct {
	// Counters
	totalRequests      uint64
	successfulRequests uint64
	failedRequests     uint64
	
	// Per-backend metrics
	backendRequests map[string]*uint64
	backendErrors   map[string]*uint64
	
	// Histograms (bucket'lar)
	latencyBuckets []float64
	latencyCounts  []uint64
	latencySum     uint64
	
	// Gauges
	activeConnections int64
	healthyBackends   int64
	totalBackends     int64
	
	// Circuit breaker metrics
	circuitBreakerTrips uint64
	
	// Rate limiter metrics
	rateLimitedRequests uint64
	
	mu        sync.RWMutex
	startTime time.Time
}

// NewMetrics yeni metrik collector oluşturur
func NewMetrics() *Metrics {
	return &Metrics{
		backendRequests: make(map[string]*uint64),
		backendErrors:   make(map[string]*uint64),
		latencyBuckets:  []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		latencyCounts:   make([]uint64, 13), // buckets + Inf
		startTime:       time.Now(),
	}
}

// RecordRequest toplam istek sayısını artırır
func (m *Metrics) RecordRequest() {
	atomic.AddUint64(&m.totalRequests, 1)
}

// RecordSuccess başarılı istek sayısını artırır
func (m *Metrics) RecordSuccess() {
	atomic.AddUint64(&m.successfulRequests, 1)
}

// RecordFailure başarısız istek sayısını artırır
func (m *Metrics) RecordFailure() {
	atomic.AddUint64(&m.failedRequests, 1)
}

// RecordBackendRequest backend'e yapılan isteği kaydeder
func (m *Metrics) RecordBackendRequest(backendName string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.backendRequests[backendName]; !exists {
		var counter uint64
		m.backendRequests[backendName] = &counter
	}
	atomic.AddUint64(m.backendRequests[backendName], 1)
}

// RecordBackendError backend hatasını kaydeder
func (m *Metrics) RecordBackendError(backendName string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.backendErrors[backendName]; !exists {
		var counter uint64
		m.backendErrors[backendName] = &counter
	}
	atomic.AddUint64(m.backendErrors[backendName], 1)
}

// RecordLatency gecikme süresini kaydeder
func (m *Metrics) RecordLatency(duration time.Duration) {
	seconds := duration.Seconds()
	atomic.AddUint64(&m.latencySum, uint64(duration.Microseconds()))
	
	// Histogram bucket'ını bul
	for i, bucket := range m.latencyBuckets {
		if seconds <= bucket {
			atomic.AddUint64(&m.latencyCounts[i], 1)
			return
		}
	}
	// +Inf bucket
	atomic.AddUint64(&m.latencyCounts[len(m.latencyBuckets)], 1)
}

// IncrementConnections aktif bağlantı sayısını artırır
func (m *Metrics) IncrementConnections() {
	atomic.AddInt64(&m.activeConnections, 1)
}

// DecrementConnections aktif bağlantı sayısını azaltır
func (m *Metrics) DecrementConnections() {
	atomic.AddInt64(&m.activeConnections, -1)
}

// SetHealthyBackends sağlıklı backend sayısını günceller
func (m *Metrics) SetHealthyBackends(count int64) {
	atomic.StoreInt64(&m.healthyBackends, count)
}

// SetTotalBackends toplam backend sayısını günceller
func (m *Metrics) SetTotalBackends(count int64) {
	atomic.StoreInt64(&m.totalBackends, count)
}

// RecordCircuitBreakerTrip circuit breaker tetiklemesini kaydeder
func (m *Metrics) RecordCircuitBreakerTrip() {
	atomic.AddUint64(&m.circuitBreakerTrips, 1)
}

// RecordRateLimited rate limit'e takılan isteği kaydeder
func (m *Metrics) RecordRateLimited() {
	atomic.AddUint64(&m.rateLimitedRequests, 1)
}

// Handler Prometheus formatında metrik endpoint'i
func (m *Metrics) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		
		output := m.generatePrometheusOutput()
		w.Write([]byte(output))
	}
}

// generatePrometheusOutput Prometheus formatında çıktı üretir
func (m *Metrics) generatePrometheusOutput() string {
	var output string
	
	// Help ve Type tanımlamaları
	output += "# HELP loadbalancer_requests_total Total number of HTTP requests\n"
	output += "# TYPE loadbalancer_requests_total counter\n"
	output += fmt.Sprintf("loadbalancer_requests_total %d\n", atomic.LoadUint64(&m.totalRequests))
	
	output += "# HELP loadbalancer_requests_success_total Successful HTTP requests\n"
	output += "# TYPE loadbalancer_requests_success_total counter\n"
	output += fmt.Sprintf("loadbalancer_requests_success_total %d\n", atomic.LoadUint64(&m.successfulRequests))
	
	output += "# HELP loadbalancer_requests_failed_total Failed HTTP requests\n"
	output += "# TYPE loadbalancer_requests_failed_total counter\n"
	output += fmt.Sprintf("loadbalancer_requests_failed_total %d\n", atomic.LoadUint64(&m.failedRequests))
	
	// Backend metrikleri
	output += "# HELP loadbalancer_backend_requests_total Requests per backend\n"
	output += "# TYPE loadbalancer_backend_requests_total counter\n"
	m.mu.RLock()
	for name, count := range m.backendRequests {
		output += fmt.Sprintf("loadbalancer_backend_requests_total{backend=\"%s\"} %d\n", name, atomic.LoadUint64(count))
	}
	m.mu.RUnlock()
	
	output += "# HELP loadbalancer_backend_errors_total Errors per backend\n"
	output += "# TYPE loadbalancer_backend_errors_total counter\n"
	m.mu.RLock()
	for name, count := range m.backendErrors {
		output += fmt.Sprintf("loadbalancer_backend_errors_total{backend=\"%s\"} %d\n", name, atomic.LoadUint64(count))
	}
	m.mu.RUnlock()
	
	// Latency histogram
	output += "# HELP loadbalancer_request_duration_seconds Request latency histogram\n"
	output += "# TYPE loadbalancer_request_duration_seconds histogram\n"
	var cumulative uint64
	for i, bucket := range m.latencyBuckets {
		cumulative += atomic.LoadUint64(&m.latencyCounts[i])
		output += fmt.Sprintf("loadbalancer_request_duration_seconds_bucket{le=\"%g\"} %d\n", bucket, cumulative)
	}
	cumulative += atomic.LoadUint64(&m.latencyCounts[len(m.latencyBuckets)])
	output += fmt.Sprintf("loadbalancer_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", cumulative)
	output += fmt.Sprintf("loadbalancer_request_duration_seconds_sum %f\n", float64(atomic.LoadUint64(&m.latencySum))/1000000)
	output += fmt.Sprintf("loadbalancer_request_duration_seconds_count %d\n", cumulative)
	
	// Gauge metrikleri
	output += "# HELP loadbalancer_active_connections Current active connections\n"
	output += "# TYPE loadbalancer_active_connections gauge\n"
	output += fmt.Sprintf("loadbalancer_active_connections %d\n", atomic.LoadInt64(&m.activeConnections))
	
	output += "# HELP loadbalancer_healthy_backends Number of healthy backends\n"
	output += "# TYPE loadbalancer_healthy_backends gauge\n"
	output += fmt.Sprintf("loadbalancer_healthy_backends %d\n", atomic.LoadInt64(&m.healthyBackends))
	
	output += "# HELP loadbalancer_total_backends Total number of backends\n"
	output += "# TYPE loadbalancer_total_backends gauge\n"
	output += fmt.Sprintf("loadbalancer_total_backends %d\n", atomic.LoadInt64(&m.totalBackends))
	
	// Circuit breaker
	output += "# HELP loadbalancer_circuit_breaker_trips_total Circuit breaker trip count\n"
	output += "# TYPE loadbalancer_circuit_breaker_trips_total counter\n"
	output += fmt.Sprintf("loadbalancer_circuit_breaker_trips_total %d\n", atomic.LoadUint64(&m.circuitBreakerTrips))
	
	// Rate limiter
	output += "# HELP loadbalancer_rate_limited_requests_total Rate limited requests\n"
	output += "# TYPE loadbalancer_rate_limited_requests_total counter\n"
	output += fmt.Sprintf("loadbalancer_rate_limited_requests_total %d\n", atomic.LoadUint64(&m.rateLimitedRequests))
	
	// Uptime
	output += "# HELP loadbalancer_uptime_seconds Time since start\n"
	output += "# TYPE loadbalancer_uptime_seconds gauge\n"
	output += fmt.Sprintf("loadbalancer_uptime_seconds %f\n", time.Since(m.startTime).Seconds())
	
	return output
}

// GetStats JSON formatında istatistikler döndürür
func (m *Metrics) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	backendStats := make(map[string]map[string]uint64)
	for name, count := range m.backendRequests {
		if backendStats[name] == nil {
			backendStats[name] = make(map[string]uint64)
		}
		backendStats[name]["requests"] = atomic.LoadUint64(count)
	}
	for name, count := range m.backendErrors {
		if backendStats[name] == nil {
			backendStats[name] = make(map[string]uint64)
		}
		backendStats[name]["errors"] = atomic.LoadUint64(count)
	}
	
	totalReqs := atomic.LoadUint64(&m.totalRequests)
	successReqs := atomic.LoadUint64(&m.successfulRequests)
	
	var successRate float64
	if totalReqs > 0 {
		successRate = float64(successReqs) / float64(totalReqs) * 100
	}
	
	return map[string]interface{}{
		"uptime":               time.Since(m.startTime).String(),
		"total_requests":       totalReqs,
		"successful_requests":  successReqs,
		"failed_requests":      atomic.LoadUint64(&m.failedRequests),
		"success_rate_percent": successRate,
		"active_connections":   atomic.LoadInt64(&m.activeConnections),
		"healthy_backends":     atomic.LoadInt64(&m.healthyBackends),
		"total_backends":       atomic.LoadInt64(&m.totalBackends),
		"circuit_breaker_trips": atomic.LoadUint64(&m.circuitBreakerTrips),
		"rate_limited_requests": atomic.LoadUint64(&m.rateLimitedRequests),
		"backends":             backendStats,
	}
}
