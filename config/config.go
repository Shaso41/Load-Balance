package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config ana yapılandırma yapısı
type Config struct {
	Server         ServerConfig         `yaml:"server"`
	Backends       []BackendConfig      `yaml:"backends"`
	Strategy       StrategyConfig       `yaml:"strategy"`
	Health         HealthConfig         `yaml:"health"`
	Logging        LoggingConfig        `yaml:"logging"`
	RateLimit      RateLimitConfig      `yaml:"rate_limit"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker"`
	Retry          RetryConfig          `yaml:"retry"`
}

// ServerConfig load balancer sunucu ayarları
type ServerConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
}

// BackendConfig backend sunucu yapılandırması
type BackendConfig struct {
	Name   string `yaml:"name"`
	URL    string `yaml:"url"`
	Weight int    `yaml:"weight"` // Ağırlıklı dağıtım için
}

// StrategyConfig yük dengeleme stratejisi
type StrategyConfig struct {
	Algorithm string `yaml:"algorithm"` // round_robin, least_connections, ip_hash, weighted_round_robin
}

// HealthConfig sağlık kontrolü yapılandırması
type HealthConfig struct {
	Enabled         bool          `yaml:"enabled"`
	Interval        time.Duration `yaml:"interval"`
	Timeout         time.Duration `yaml:"timeout"`
	Path            string        `yaml:"path"`
	HealthyThreshold   int        `yaml:"healthy_threshold"`
	UnhealthyThreshold int        `yaml:"unhealthy_threshold"`
}

// LoggingConfig loglama ayarları
type LoggingConfig struct {
	Level  string `yaml:"level"` // debug, info, warn, error
	Format string `yaml:"format"` // json, text
}

// RateLimitConfig rate limiting ayarları
type RateLimitConfig struct {
	Enabled bool    `yaml:"enabled"`
	Rate    float64 `yaml:"rate"`     // Global istek/saniye
	Burst   int     `yaml:"burst"`    // Burst kapasitesi
	PerIP   bool    `yaml:"per_ip"`   // IP bazlı limiting
	IPRate  float64 `yaml:"ip_rate"`  // IP başına istek/saniye
	IPBurst int     `yaml:"ip_burst"` // IP başına burst
}

// CircuitBreakerConfig circuit breaker ayarları
type CircuitBreakerConfig struct {
	Enabled          bool          `yaml:"enabled"`
	FailureThreshold int           `yaml:"failure_threshold"`
	SuccessThreshold int           `yaml:"success_threshold"`
	Timeout          time.Duration `yaml:"timeout"`
}

// RetryConfig retry ayarları
type RetryConfig struct {
	Enabled         bool          `yaml:"enabled"`
	MaxRetries      int           `yaml:"max_retries"`
	InitialInterval time.Duration `yaml:"initial_interval"`
	MaxInterval     time.Duration `yaml:"max_interval"`
	Multiplier      float64       `yaml:"multiplier"`
}

// LoadConfig yapılandırma dosyasını yükler
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// Varsayılan değerleri ayarla
	config.setDefaults()

	return &config, nil
}

// setDefaults varsayılan değerleri ayarlar
func (c *Config) setDefaults() {
	if c.Server.Host == "" {
		c.Server.Host = "0.0.0.0"
	}
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 30 * time.Second
	}
	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 30 * time.Second
	}
	if c.Server.IdleTimeout == 0 {
		c.Server.IdleTimeout = 60 * time.Second
	}
	if c.Strategy.Algorithm == "" {
		c.Strategy.Algorithm = "round_robin"
	}
	if c.Health.Interval == 0 {
		c.Health.Interval = 10 * time.Second
	}
	if c.Health.Timeout == 0 {
		c.Health.Timeout = 5 * time.Second
	}
	if c.Health.Path == "" {
		c.Health.Path = "/health"
	}
	if c.Health.HealthyThreshold == 0 {
		c.Health.HealthyThreshold = 2
	}
	if c.Health.UnhealthyThreshold == 0 {
		c.Health.UnhealthyThreshold = 3
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "text"
	}

	// Backend ağırlıklarını ayarla
	for i := range c.Backends {
		if c.Backends[i].Weight == 0 {
			c.Backends[i].Weight = 1
		}
	}

	// Rate limit varsayılanları
	if c.RateLimit.Rate == 0 {
		c.RateLimit.Rate = 10000
	}
	if c.RateLimit.Burst == 0 {
		c.RateLimit.Burst = int(c.RateLimit.Rate * 2)
	}
	if c.RateLimit.IPRate == 0 {
		c.RateLimit.IPRate = 100
	}
	if c.RateLimit.IPBurst == 0 {
		c.RateLimit.IPBurst = int(c.RateLimit.IPRate * 2)
	}

	// Circuit breaker varsayılanları
	if c.CircuitBreaker.FailureThreshold == 0 {
		c.CircuitBreaker.FailureThreshold = 5
	}
	if c.CircuitBreaker.SuccessThreshold == 0 {
		c.CircuitBreaker.SuccessThreshold = 3
	}
	if c.CircuitBreaker.Timeout == 0 {
		c.CircuitBreaker.Timeout = 30 * time.Second
	}

	// Retry varsayılanları
	if c.Retry.MaxRetries == 0 {
		c.Retry.MaxRetries = 3
	}
	if c.Retry.InitialInterval == 0 {
		c.Retry.InitialInterval = 100 * time.Millisecond
	}
	if c.Retry.MaxInterval == 0 {
		c.Retry.MaxInterval = 5 * time.Second
	}
	if c.Retry.Multiplier == 0 {
		c.Retry.Multiplier = 2.0
	}
}

// DefaultConfig varsayılan yapılandırmayı döndürür
func DefaultConfig() *Config {
	config := &Config{}
	config.setDefaults()
	return config
}
