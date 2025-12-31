package middleware

import (
	"net/http"
	"sync"
	"time"
)

// RateLimiter token bucket algoritması ile rate limiting
type RateLimiter struct {
	rate       float64       // Saniyede eklenen token sayısı
	burst      int           // Maksimum token kapasitesi
	tokens     float64       // Mevcut token sayısı
	lastUpdate time.Time
	mu         sync.Mutex
	
	// IP bazlı limitler
	ipLimiters map[string]*ipBucket
	ipMu       sync.RWMutex
	
	// Yapılandırma
	perIP      bool
	ipRate     float64
	ipBurst    int
}

type ipBucket struct {
	tokens     float64
	lastUpdate time.Time
}

// RateLimiterConfig rate limiter yapılandırması
type RateLimiterConfig struct {
	Rate    float64 // Saniyede izin verilen istek
	Burst   int     // Burst kapasitesi
	PerIP   bool    // IP bazlı limiting
	IPRate  float64 // IP başına saniyede istek
	IPBurst int     // IP başına burst
}

// NewRateLimiter yeni rate limiter oluşturur
func NewRateLimiter(config RateLimiterConfig) *RateLimiter {
	if config.Rate <= 0 {
		config.Rate = 1000 // varsayılan: 1000 req/s
	}
	if config.Burst <= 0 {
		config.Burst = int(config.Rate)
	}
	if config.IPRate <= 0 {
		config.IPRate = 100 // IP başına 100 req/s
	}
	if config.IPBurst <= 0 {
		config.IPBurst = int(config.IPRate)
	}
	
	return &RateLimiter{
		rate:       config.Rate,
		burst:      config.Burst,
		tokens:     float64(config.Burst),
		lastUpdate: time.Now(),
		ipLimiters: make(map[string]*ipBucket),
		perIP:      config.PerIP,
		ipRate:     config.IPRate,
		ipBurst:    config.IPBurst,
	}
}

// Allow global rate limit kontrolü
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	elapsed := now.Sub(rl.lastUpdate).Seconds()
	rl.lastUpdate = now
	
	// Token ekle
	rl.tokens += elapsed * rl.rate
	if rl.tokens > float64(rl.burst) {
		rl.tokens = float64(rl.burst)
	}
	
	// Token var mı kontrol et
	if rl.tokens >= 1 {
		rl.tokens--
		return true
	}
	
	return false
}

// AllowIP IP bazlı rate limit kontrolü
func (rl *RateLimiter) AllowIP(ip string) bool {
	rl.ipMu.Lock()
	defer rl.ipMu.Unlock()
	
	bucket, exists := rl.ipLimiters[ip]
	now := time.Now()
	
	if !exists {
		rl.ipLimiters[ip] = &ipBucket{
			tokens:     float64(rl.ipBurst) - 1,
			lastUpdate: now,
		}
		return true
	}
	
	elapsed := now.Sub(bucket.lastUpdate).Seconds()
	bucket.lastUpdate = now
	
	bucket.tokens += elapsed * rl.ipRate
	if bucket.tokens > float64(rl.ipBurst) {
		bucket.tokens = float64(rl.ipBurst)
	}
	
	if bucket.tokens >= 1 {
		bucket.tokens--
		return true
	}
	
	return false
}

// Middleware rate limiting middleware
func (rl *RateLimiter) Middleware(onLimited func()) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Global limit kontrolü
			if !rl.Allow() {
				if onLimited != nil {
					onLimited()
				}
				w.Header().Set("Retry-After", "1")
				w.Header().Set("X-RateLimit-Limit", "exceeded")
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}
			
			// IP bazlı limit kontrolü
			if rl.perIP {
				ip := getClientIP(r)
				if !rl.AllowIP(ip) {
					if onLimited != nil {
						onLimited()
					}
					w.Header().Set("Retry-After", "1")
					w.Header().Set("X-RateLimit-Limit", "exceeded")
					http.Error(w, "Rate limit exceeded for your IP", http.StatusTooManyRequests)
					return
				}
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// CleanupExpiredIPs eski IP bucket'larını temizler
func (rl *RateLimiter) CleanupExpiredIPs(maxAge time.Duration) {
	rl.ipMu.Lock()
	defer rl.ipMu.Unlock()
	
	now := time.Now()
	for ip, bucket := range rl.ipLimiters {
		if now.Sub(bucket.lastUpdate) > maxAge {
			delete(rl.ipLimiters, ip)
		}
	}
}

// StartCleanup periyodik temizlik başlatır
func (rl *RateLimiter) StartCleanup(interval, maxAge time.Duration) chan struct{} {
	stop := make(chan struct{})
	
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				rl.CleanupExpiredIPs(maxAge)
			case <-stop:
				return
			}
		}
	}()
	
	return stop
}

func getClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return forwarded
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	return r.RemoteAddr
}
