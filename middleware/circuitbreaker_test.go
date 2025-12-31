package middleware

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_InitialState(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:             "test",
		FailureThreshold: 3,
	})

	if cb.State() != StateClosed {
		t.Errorf("Initial state should be CLOSED, got %s", cb.State())
	}
}

func TestCircuitBreaker_OpensOnFailures(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:             "test",
		FailureThreshold: 3,
		Timeout:          100 * time.Millisecond,
	})

	// 3 hata kaydet
	for i := 0; i < 3; i++ {
		cb.RecordFailure()
	}

	if cb.State() != StateOpen {
		t.Errorf("State should be OPEN after %d failures, got %s", 3, cb.State())
	}
}

func TestCircuitBreaker_BlocksRequests(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:             "test",
		FailureThreshold: 1,
		Timeout:          1 * time.Second,
	})

	cb.RecordFailure()

	if cb.AllowRequest() {
		t.Error("Should block requests when OPEN")
	}
}

func TestCircuitBreaker_TransitionsToHalfOpen(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:             "test",
		FailureThreshold: 1,
		Timeout:          50 * time.Millisecond,
	})

	cb.RecordFailure()

	// Timeout bekle
	time.Sleep(100 * time.Millisecond)

	if !cb.AllowRequest() {
		t.Error("Should allow request after timeout (HALF-OPEN)")
	}

	if cb.State() != StateHalfOpen {
		t.Errorf("State should be HALF-OPEN, got %s", cb.State())
	}
}

func TestCircuitBreaker_ClosesOnSuccess(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:              "test",
		FailureThreshold:  1,
		SuccessThreshold:  2,
		Timeout:           50 * time.Millisecond,
	})

	cb.RecordFailure()
	time.Sleep(100 * time.Millisecond)
	cb.AllowRequest() // HALF-OPEN'a geç

	// Başarılı istekler
	cb.RecordSuccess()
	cb.RecordSuccess()

	if cb.State() != StateClosed {
		t.Errorf("State should be CLOSED after successes, got %s", cb.State())
	}
}

func TestCircuitBreaker_Execute(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:             "test",
		FailureThreshold: 2,
	})

	// Başarılı çalışma
	err := cb.Execute(func() error {
		return nil
	})
	if err != nil {
		t.Errorf("Should succeed, got %v", err)
	}

	// Başarısız çalışma
	testErr := errors.New("test error")
	err = cb.Execute(func() error {
		return testErr
	})
	if err != testErr {
		t.Errorf("Should return original error, got %v", err)
	}

	// Bir hata daha, devre açılmalı
	cb.Execute(func() error {
		return testErr
	})

	// Artık ErrCircuitOpen dönmeli
	err = cb.Execute(func() error {
		return nil
	})
	if err != ErrCircuitOpen {
		t.Errorf("Should return ErrCircuitOpen, got %v", err)
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:             "test",
		FailureThreshold: 1,
	})

	cb.RecordFailure()
	
	if cb.State() != StateOpen {
		t.Error("Should be OPEN")
	}

	cb.Reset()

	if cb.State() != StateClosed {
		t.Error("Should be CLOSED after reset")
	}
}

func BenchmarkCircuitBreaker_AllowRequest(b *testing.B) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:             "bench",
		FailureThreshold: 1000000,
	})

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			cb.AllowRequest()
		}
	})
}
