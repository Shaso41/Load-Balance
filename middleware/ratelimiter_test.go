package middleware

import (
	"testing"
	"time"
)

func TestRateLimiter_Allow(t *testing.T) {
	rl := NewRateLimiter(RateLimiterConfig{
		Rate:  10,
		Burst: 10,
	})

	// İlk 10 istek geçmeli
	for i := 0; i < 10; i++ {
		if !rl.Allow() {
			t.Errorf("Request %d should be allowed", i)
		}
	}

	// 11. istek reddedilmeli
	if rl.Allow() {
		t.Error("Request 11 should be denied")
	}
}

func TestRateLimiter_Refill(t *testing.T) {
	rl := NewRateLimiter(RateLimiterConfig{
		Rate:  10,
		Burst: 10,
	})

	// Token'ları tüket
	for i := 0; i < 10; i++ {
		rl.Allow()
	}

	// Bekle ve token'ların dolmasını kontrol et
	time.Sleep(200 * time.Millisecond)

	if !rl.Allow() {
		t.Error("Should have refilled tokens")
	}
}

func TestRateLimiter_IPBased(t *testing.T) {
	rl := NewRateLimiter(RateLimiterConfig{
		Rate:    1000,
		Burst:   1000,
		PerIP:   true,
		IPRate:  5,
		IPBurst: 5,
	})

	ip := "192.168.1.100"

	// IP için 5 istek geçmeli
	for i := 0; i < 5; i++ {
		if !rl.AllowIP(ip) {
			t.Errorf("Request %d for IP should be allowed", i)
		}
	}

	// 6. istek reddedilmeli
	if rl.AllowIP(ip) {
		t.Error("Request 6 for IP should be denied")
	}

	// Farklı IP geçmeli
	if !rl.AllowIP("192.168.1.101") {
		t.Error("Different IP should be allowed")
	}
}

func BenchmarkRateLimiter_Allow(b *testing.B) {
	rl := NewRateLimiter(RateLimiterConfig{
		Rate:  1000000,
		Burst: 1000000,
	})

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			rl.Allow()
		}
	})
}
