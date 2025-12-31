package middleware

import (
	"math"
	"math/rand"
	"time"
)

// RetryConfig retry yapılandırması
type RetryConfig struct {
	MaxRetries      int           // Maksimum deneme sayısı
	InitialInterval time.Duration // İlk bekleme süresi
	MaxInterval     time.Duration // Maksimum bekleme süresi
	Multiplier      float64       // Exponential multiplier
	Jitter          float64       // Rastgele sapma (0-1 arası)
}

// DefaultRetryConfig varsayılan yapılandırma
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:      3,
		InitialInterval: 100 * time.Millisecond,
		MaxInterval:     10 * time.Second,
		Multiplier:      2.0,
		Jitter:          0.1,
	}
}

// Retrier yeniden deneme mekanizması
type Retrier struct {
	config RetryConfig
}

// NewRetrier yeni retrier oluşturur
func NewRetrier(config RetryConfig) *Retrier {
	if config.MaxRetries <= 0 {
		config.MaxRetries = 3
	}
	if config.InitialInterval <= 0 {
		config.InitialInterval = 100 * time.Millisecond
	}
	if config.MaxInterval <= 0 {
		config.MaxInterval = 10 * time.Second
	}
	if config.Multiplier <= 0 {
		config.Multiplier = 2.0
	}
	
	return &Retrier{config: config}
}

// RetryResult retry sonucu
type RetryResult struct {
	Success     bool
	Attempts    int
	LastError   error
	TotalTime   time.Duration
}

// Do fonksiyonu retry mekanizması ile çalıştırır
func (r *Retrier) Do(fn func() error) *RetryResult {
	result := &RetryResult{}
	startTime := time.Now()
	
	var lastErr error
	interval := r.config.InitialInterval
	
	for attempt := 0; attempt <= r.config.MaxRetries; attempt++ {
		result.Attempts = attempt + 1
		
		if err := fn(); err != nil {
			lastErr = err
			result.LastError = err
			
			if attempt < r.config.MaxRetries {
				// Jitter ekle
				jitteredInterval := r.addJitter(interval)
				time.Sleep(jitteredInterval)
				
				// Exponential backoff
				interval = r.nextInterval(interval)
			}
		} else {
			result.Success = true
			result.TotalTime = time.Since(startTime)
			return result
		}
	}
	
	result.TotalTime = time.Since(startTime)
	result.LastError = lastErr
	return result
}

// DoWithCallback callback'li retry
func (r *Retrier) DoWithCallback(fn func() error, onRetry func(attempt int, err error)) *RetryResult {
	result := &RetryResult{}
	startTime := time.Now()
	
	var lastErr error
	interval := r.config.InitialInterval
	
	for attempt := 0; attempt <= r.config.MaxRetries; attempt++ {
		result.Attempts = attempt + 1
		
		if err := fn(); err != nil {
			lastErr = err
			result.LastError = err
			
			if onRetry != nil {
				onRetry(attempt+1, err)
			}
			
			if attempt < r.config.MaxRetries {
				jitteredInterval := r.addJitter(interval)
				time.Sleep(jitteredInterval)
				interval = r.nextInterval(interval)
			}
		} else {
			result.Success = true
			result.TotalTime = time.Since(startTime)
			return result
		}
	}
	
	result.TotalTime = time.Since(startTime)
	return result
}

// nextInterval sonraki bekleme süresini hesaplar
func (r *Retrier) nextInterval(current time.Duration) time.Duration {
	next := time.Duration(float64(current) * r.config.Multiplier)
	if next > r.config.MaxInterval {
		return r.config.MaxInterval
	}
	return next
}

// addJitter rastgele sapma ekler
func (r *Retrier) addJitter(interval time.Duration) time.Duration {
	if r.config.Jitter <= 0 {
		return interval
	}
	
	// -jitter ile +jitter arasında rastgele değer
	jitterRange := float64(interval) * r.config.Jitter
	jitter := (rand.Float64()*2 - 1) * jitterRange
	
	return time.Duration(math.Max(0, float64(interval)+jitter))
}

// IsRetryable hata yeniden denenebilir mi kontrol eder
func IsRetryable(err error) bool {
	// Belirli hata tiplerini kontrol et
	// Bu fonksiyon genişletilebilir
	if err == nil {
		return false
	}
	
	// Timeout ve geçici hatalar genellikle yeniden denenebilir
	// Network hataları, 5xx HTTP hataları vb.
	return true
}

// RetryableError yeniden denenebilir hata wrapper
type RetryableError struct {
	Err       error
	Retryable bool
}

func (e *RetryableError) Error() string {
	return e.Err.Error()
}

func (e *RetryableError) Unwrap() error {
	return e.Err
}

// NewRetryableError yeniden denenebilir hata oluşturur
func NewRetryableError(err error, retryable bool) *RetryableError {
	return &RetryableError{
		Err:       err,
		Retryable: retryable,
	}
}
