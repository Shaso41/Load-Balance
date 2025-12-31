package middleware

import (
	"errors"
	"sync"
	"time"
)

// CircuitState devre kesici durumları
type CircuitState int

const (
	StateClosed   CircuitState = iota // Normal çalışma
	StateOpen                          // Devre açık, istekler reddediliyor
	StateHalfOpen                      // Test modunda
)

func (s CircuitState) String() string {
	switch s {
	case StateClosed:
		return "CLOSED"
	case StateOpen:
		return "OPEN"
	case StateHalfOpen:
		return "HALF-OPEN"
	default:
		return "UNKNOWN"
	}
}

// CircuitBreaker devre kesici pattern implementasyonu
type CircuitBreaker struct {
	name          string
	state         CircuitState
	
	// Eşik değerleri
	failureThreshold   int
	successThreshold   int
	timeout           time.Duration
	
	// Sayaçlar
	failureCount      int
	successCount      int
	
	// Zaman damgaları
	lastFailure       time.Time
	lastStateChange   time.Time
	
	// Callback'ler
	onStateChange     func(name string, from, to CircuitState)
	onTrip            func(name string)
	
	mu sync.RWMutex
}

// CircuitBreakerConfig circuit breaker yapılandırması
type CircuitBreakerConfig struct {
	Name              string
	FailureThreshold  int           // Açılmadan önce izin verilen hata sayısı
	SuccessThreshold  int           // Kapanmadan önce gereken başarılı istek
	Timeout           time.Duration // Open -> Half-Open geçiş süresi
	OnStateChange     func(name string, from, to CircuitState)
	OnTrip            func(name string)
}

// NewCircuitBreaker yeni circuit breaker oluşturur
func NewCircuitBreaker(config CircuitBreakerConfig) *CircuitBreaker {
	if config.FailureThreshold <= 0 {
		config.FailureThreshold = 5
	}
	if config.SuccessThreshold <= 0 {
		config.SuccessThreshold = 3
	}
	if config.Timeout <= 0 {
		config.Timeout = 30 * time.Second
	}
	
	return &CircuitBreaker{
		name:             config.Name,
		state:            StateClosed,
		failureThreshold: config.FailureThreshold,
		successThreshold: config.SuccessThreshold,
		timeout:          config.Timeout,
		lastStateChange:  time.Now(),
		onStateChange:    config.OnStateChange,
		onTrip:           config.OnTrip,
	}
}

// ErrCircuitOpen devre açık hatası
var ErrCircuitOpen = errors.New("circuit breaker is open")

// Execute fonksiyonu circuit breaker koruması altında çalıştırır
func (cb *CircuitBreaker) Execute(fn func() error) error {
	if !cb.AllowRequest() {
		return ErrCircuitOpen
	}
	
	err := fn()
	
	if err != nil {
		cb.RecordFailure()
	} else {
		cb.RecordSuccess()
	}
	
	return err
}

// AllowRequest istek yapılabilir mi kontrol eder
func (cb *CircuitBreaker) AllowRequest() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	switch cb.state {
	case StateClosed:
		return true
		
	case StateOpen:
		// Timeout geçti mi kontrol et
		if time.Since(cb.lastStateChange) >= cb.timeout {
			cb.transitionTo(StateHalfOpen)
			return true
		}
		return false
		
	case StateHalfOpen:
		// Half-open durumda sınırlı istek izin ver
		return true
	}
	
	return false
}

// RecordSuccess başarılı isteği kaydeder
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	switch cb.state {
	case StateClosed:
		// Başarılı istek, hata sayacını sıfırla
		cb.failureCount = 0
		
	case StateHalfOpen:
		cb.successCount++
		if cb.successCount >= cb.successThreshold {
			cb.transitionTo(StateClosed)
		}
	}
}

// RecordFailure başarısız isteği kaydeder
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.lastFailure = time.Now()
	
	switch cb.state {
	case StateClosed:
		cb.failureCount++
		if cb.failureCount >= cb.failureThreshold {
			cb.transitionTo(StateOpen)
			if cb.onTrip != nil {
				go cb.onTrip(cb.name)
			}
		}
		
	case StateHalfOpen:
		// Tek bir hata bile devreyi tekrar açar
		cb.transitionTo(StateOpen)
	}
}

// transitionTo durumu değiştirir
func (cb *CircuitBreaker) transitionTo(newState CircuitState) {
	if cb.state == newState {
		return
	}
	
	oldState := cb.state
	cb.state = newState
	cb.lastStateChange = time.Now()
	cb.failureCount = 0
	cb.successCount = 0
	
	if cb.onStateChange != nil {
		go cb.onStateChange(cb.name, oldState, newState)
	}
}

// State mevcut durumu döndürür
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// Stats circuit breaker istatistiklerini döndürür
func (cb *CircuitBreaker) Stats() map[string]interface{} {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	
	return map[string]interface{}{
		"name":               cb.name,
		"state":              cb.state.String(),
		"failure_count":      cb.failureCount,
		"success_count":      cb.successCount,
		"failure_threshold":  cb.failureThreshold,
		"success_threshold":  cb.successThreshold,
		"timeout":            cb.timeout.String(),
		"last_failure":       cb.lastFailure.Format(time.RFC3339),
		"last_state_change":  cb.lastStateChange.Format(time.RFC3339),
		"time_in_state":      time.Since(cb.lastStateChange).String(),
	}
}

// Reset circuit breaker'ı sıfırlar
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.state = StateClosed
	cb.failureCount = 0
	cb.successCount = 0
	cb.lastStateChange = time.Now()
}

// CircuitBreakerManager birden fazla circuit breaker yönetir
type CircuitBreakerManager struct {
	breakers map[string]*CircuitBreaker
	mu       sync.RWMutex
}

// NewCircuitBreakerManager yeni manager oluşturur
func NewCircuitBreakerManager() *CircuitBreakerManager {
	return &CircuitBreakerManager{
		breakers: make(map[string]*CircuitBreaker),
	}
}

// Get veya oluştur
func (m *CircuitBreakerManager) GetOrCreate(name string, config CircuitBreakerConfig) *CircuitBreaker {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if cb, exists := m.breakers[name]; exists {
		return cb
	}
	
	config.Name = name
	cb := NewCircuitBreaker(config)
	m.breakers[name] = cb
	return cb
}

// Get circuit breaker döndürür
func (m *CircuitBreakerManager) Get(name string) *CircuitBreaker {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.breakers[name]
}

// Stats tüm circuit breaker istatistiklerini döndürür
func (m *CircuitBreakerManager) Stats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	stats := make(map[string]interface{})
	for name, cb := range m.breakers {
		stats[name] = cb.Stats()
	}
	return stats
}
