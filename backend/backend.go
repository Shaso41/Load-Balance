package backend

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

// Backend bir backend sunucuyu temsil eder
type Backend struct {
	Name              string
	URL               *url.URL
	Weight            int
	Alive             bool
	ReverseProxy      *httputil.ReverseProxy
	ActiveConnections int64
	
	// Sağlık kontrolü için
	healthyCount   int
	unhealthyCount int
	
	mu sync.RWMutex
}

// NewBackend yeni bir backend oluşturur
func NewBackend(name, rawURL string, weight int) (*Backend, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(parsedURL)
	
	// Özel transport ayarları
	proxy.Transport = &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
		DisableKeepAlives:   false,
	}

	// Hata durumunda özel handler
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("Backend sunucu hatası"))
	}

	return &Backend{
		Name:         name,
		URL:          parsedURL,
		Weight:       weight,
		Alive:        true,
		ReverseProxy: proxy,
	}, nil
}

// IsAlive backend'in aktif olup olmadığını döndürür
func (b *Backend) IsAlive() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.Alive
}

// SetAlive backend'in durumunu ayarlar
func (b *Backend) SetAlive(alive bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Alive = alive
}

// IncrementConnections aktif bağlantı sayısını artırır
func (b *Backend) IncrementConnections() {
	atomic.AddInt64(&b.ActiveConnections, 1)
}

// DecrementConnections aktif bağlantı sayısını azaltır
func (b *Backend) DecrementConnections() {
	atomic.AddInt64(&b.ActiveConnections, -1)
}

// GetConnections aktif bağlantı sayısını döndürür
func (b *Backend) GetConnections() int64 {
	return atomic.LoadInt64(&b.ActiveConnections)
}

// ServeHTTP HTTP isteğini backend'e yönlendirir
func (b *Backend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.IncrementConnections()
	defer b.DecrementConnections()
	
	b.ReverseProxy.ServeHTTP(w, r)
}

// HealthCheck sağlık durumunu günceller
func (b *Backend) HealthCheck(isHealthy bool, healthyThreshold, unhealthyThreshold int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if isHealthy {
		b.healthyCount++
		b.unhealthyCount = 0
		
		if b.healthyCount >= healthyThreshold && !b.Alive {
			b.Alive = true
			b.healthyCount = 0
			return true // Durum değişti
		}
	} else {
		b.unhealthyCount++
		b.healthyCount = 0
		
		if b.unhealthyCount >= unhealthyThreshold && b.Alive {
			b.Alive = false
			b.unhealthyCount = 0
			return true // Durum değişti
		}
	}
	
	return false // Durum değişmedi
}
