package handler

import (
	"encoding/json"
	"fmt"
	"loadbalancer/backend"
	"loadbalancer/health"
	"loadbalancer/strategy"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

// LoadBalancer ana yük dengeleyici yapısı
type LoadBalancer struct {
	pool          *backend.Pool
	strategy      strategy.Strategy
	healthChecker *health.Checker
	
	// Metrikler
	totalRequests   uint64
	successRequests uint64
	failedRequests  uint64
	startTime       time.Time
}

// NewLoadBalancer yeni bir yük dengeleyici oluşturur
func NewLoadBalancer(pool *backend.Pool, strat strategy.Strategy, checker *health.Checker) *LoadBalancer {
	return &LoadBalancer{
		pool:          pool,
		strategy:      strat,
		healthChecker: checker,
		startTime:     time.Now(),
	}
}

// ServeHTTP ana HTTP handler - gelen istekleri yönlendirir
func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// İstek sayısını artır
	atomic.AddUint64(&lb.totalRequests, 1)

	// İstemci IP'sini al
	clientIP := getClientIP(r)

	// Strateji ile backend seç
	backend := lb.strategy.NextBackend(lb.pool, clientIP)
	if backend == nil {
		atomic.AddUint64(&lb.failedRequests, 1)
		http.Error(w, "Kullanılabilir backend sunucu yok", http.StatusServiceUnavailable)
		log.Printf("[LB] ❌ İstek başarısız - aktif backend yok | IP: %s | Path: %s", clientIP, r.URL.Path)
		return
	}

	// İsteği logla
	log.Printf("[LB] ➡️  %s -> %s (%s) | Path: %s", clientIP, backend.Name, backend.URL.Host, r.URL.Path)

	// İsteği backend'e yönlendir
	backend.ServeHTTP(w, r)
	
	atomic.AddUint64(&lb.successRequests, 1)
}

// getClientIP istemci IP adresini alır
func getClientIP(r *http.Request) string {
	// X-Forwarded-For header'ını kontrol et
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}

	// X-Real-IP header'ını kontrol et
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// RemoteAddr kullan
	return r.RemoteAddr
}

// StatsHandler istatistik endpoint'i
func (lb *LoadBalancer) StatsHandler(w http.ResponseWriter, r *http.Request) {
	stats := map[string]interface{}{
		"uptime":           time.Since(lb.startTime).String(),
		"strategy":         lb.strategy.Name(),
		"total_requests":   atomic.LoadUint64(&lb.totalRequests),
		"success_requests": atomic.LoadUint64(&lb.successRequests),
		"failed_requests":  atomic.LoadUint64(&lb.failedRequests),
		"pool":             lb.pool.GetStats(),
	}

	if lb.healthChecker != nil {
		stats["health_check"] = lb.healthChecker.GetStatus()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// HealthHandler load balancer'ın kendi sağlık durumu
func (lb *LoadBalancer) HealthHandler(w http.ResponseWriter, r *http.Request) {
	aliveCount := lb.pool.AliveCount()
	totalCount := lb.pool.Size()

	status := map[string]interface{}{
		"status":         "healthy",
		"alive_backends": aliveCount,
		"total_backends": totalCount,
	}

	if aliveCount == 0 {
		status["status"] = "unhealthy"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// BackendsHandler backend listesi endpoint'i
func (lb *LoadBalancer) BackendsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lb.pool.GetStats())
}

// SetupRoutes yönetim rotalarını ayarlar
func (lb *LoadBalancer) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	
	// Yönetim endpoint'leri
	mux.HandleFunc("/lb/stats", lb.StatsHandler)
	mux.HandleFunc("/lb/health", lb.HealthHandler)
	mux.HandleFunc("/lb/backends", lb.BackendsHandler)
	
	// Diğer tüm istekler load balancer'a
	mux.HandleFunc("/", lb.ServeHTTP)
	
	return mux
}

// LoggingMiddleware istekleri loglayan middleware
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Response writer'ı wrap et
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		// İsteği işle
		next.ServeHTTP(wrapped, r)
		
		// Logla
		duration := time.Since(start)
		log.Printf("[HTTP] %s %s - %d - %v", r.Method, r.URL.Path, wrapped.statusCode, duration)
	})
}

// responseWriter status code'u yakalamak için wrapper
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// RecoveryMiddleware panic'lerden kurtaran middleware
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[PANIC] %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// CORSMiddleware CORS header'larını ekleyen middleware
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// ChainMiddleware middleware'leri zincirler
func ChainMiddleware(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// PrintBanner başlangıç banner'ını yazdırır
func PrintBanner(addr, strategyName string, backendCount int) {
	banner := `
╔═══════════════════════════════════════════════════════════╗
║                   GO LOAD BALANCER                        ║
║              Professional HTTP Load Balancer              ║
╚═══════════════════════════════════════════════════════════╝`
	
	fmt.Println(banner)
	fmt.Printf("\n🚀 Sunucu başlatılıyor...\n")
	fmt.Printf("   📍 Adres: %s\n", addr)
	fmt.Printf("   ⚙️  Strateji: %s\n", strategyName)
	fmt.Printf("   🖥️  Backend sayısı: %d\n\n", backendCount)
	fmt.Println("📊 Yönetim Endpoint'leri:")
	fmt.Printf("   - Stats:    http://%s/lb/stats\n", addr)
	fmt.Printf("   - Health:   http://%s/lb/health\n", addr)
	fmt.Printf("   - Backends: http://%s/lb/backends\n\n", addr)
}
