package health

import (
	"context"
	"fmt"
	"loadbalancer/backend"
	"loadbalancer/config"
	"log"
	"net/http"
	"sync"
	"time"
)

// Checker backend sunucularının sağlık durumunu kontrol eder
type Checker struct {
	pool       *backend.Pool
	config     config.HealthConfig
	client     *http.Client
	stopChan   chan struct{}
	wg         sync.WaitGroup
	isRunning  bool
	mu         sync.Mutex
}

// NewChecker yeni bir sağlık kontrolcüsü oluşturur
func NewChecker(pool *backend.Pool, cfg config.HealthConfig) *Checker {
	return &Checker{
		pool:   pool,
		config: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     30 * time.Second,
			},
		},
		stopChan: make(chan struct{}),
	}
}

// Start sağlık kontrollerini başlatır
func (c *Checker) Start() {
	c.mu.Lock()
	if c.isRunning {
		c.mu.Unlock()
		return
	}
	c.isRunning = true
	c.mu.Unlock()

	c.wg.Add(1)
	go c.run()
	
	log.Printf("[Health Check] Başlatıldı - Interval: %v, Path: %s", c.config.Interval, c.config.Path)
}

// Stop sağlık kontrollerini durdurur
func (c *Checker) Stop() {
	c.mu.Lock()
	if !c.isRunning {
		c.mu.Unlock()
		return
	}
	c.isRunning = false
	c.mu.Unlock()

	close(c.stopChan)
	c.wg.Wait()
	
	log.Println("[Health Check] Durduruldu")
}

// run ana sağlık kontrolü döngüsü
func (c *Checker) run() {
	defer c.wg.Done()

	ticker := time.NewTicker(c.config.Interval)
	defer ticker.Stop()

	// İlk kontrolü hemen yap
	c.checkAll()

	for {
		select {
		case <-ticker.C:
			c.checkAll()
		case <-c.stopChan:
			return
		}
	}
}

// checkAll tüm backend'leri kontrol eder
func (c *Checker) checkAll() {
	backends := c.pool.GetBackends()
	
	var wg sync.WaitGroup
	for _, b := range backends {
		wg.Add(1)
		go func(backend *backend.Backend) {
			defer wg.Done()
			c.checkBackend(backend)
		}(b)
	}
	wg.Wait()
}

// checkBackend tek bir backend'i kontrol eder
func (c *Checker) checkBackend(b *backend.Backend) {
	healthURL := fmt.Sprintf("%s%s", b.URL.String(), c.config.Path)
	
	ctx, cancel := context.WithTimeout(context.Background(), c.config.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		c.handleHealthResult(b, false, err.Error())
		return
	}

	req.Header.Set("User-Agent", "LoadBalancer-HealthCheck/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		c.handleHealthResult(b, false, err.Error())
		return
	}
	defer resp.Body.Close()

	// 2xx veya 3xx durumları sağlıklı kabul edilir
	isHealthy := resp.StatusCode >= 200 && resp.StatusCode < 400
	c.handleHealthResult(b, isHealthy, fmt.Sprintf("status: %d", resp.StatusCode))
}

// handleHealthResult sağlık kontrolü sonucunu işler
func (c *Checker) handleHealthResult(b *backend.Backend, isHealthy bool, reason string) {
	wasAlive := b.IsAlive()
	statusChanged := b.HealthCheck(isHealthy, c.config.HealthyThreshold, c.config.UnhealthyThreshold)

	if statusChanged {
		if b.IsAlive() {
			log.Printf("[Health Check] ✅ %s (%s) SAĞLIKLI - %s", b.Name, b.URL.String(), reason)
		} else {
			log.Printf("[Health Check] ❌ %s (%s) SAĞLIKSIZ - %s", b.Name, b.URL.String(), reason)
		}
	} else if !isHealthy && wasAlive {
		// Henüz threshold'a ulaşılmadı ama sorun var
		log.Printf("[Health Check] ⚠️  %s (%s) yanıt vermiyor - %s", b.Name, b.URL.String(), reason)
	}
}

// CheckNow tüm backend'leri hemen kontrol eder (manuel tetikleme için)
func (c *Checker) CheckNow() {
	c.checkAll()
}

// GetStatus sağlık kontrolü durumunu döndürür
func (c *Checker) GetStatus() map[string]interface{} {
	backends := c.pool.GetBackends()
	
	statuses := make([]map[string]interface{}, 0, len(backends))
	for _, b := range backends {
		statuses = append(statuses, map[string]interface{}{
			"name":    b.Name,
			"url":     b.URL.String(),
			"healthy": b.IsAlive(),
		})
	}

	return map[string]interface{}{
		"enabled":  c.config.Enabled,
		"interval": c.config.Interval.String(),
		"path":     c.config.Path,
		"backends": statuses,
	}
}
