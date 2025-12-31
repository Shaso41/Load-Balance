package middleware

import (
	"errors"
	"testing"
	"time"
)

func TestRetrier_Success(t *testing.T) {
	r := NewRetrier(DefaultRetryConfig())

	callCount := 0
	result := r.Do(func() error {
		callCount++
		return nil
	})

	if !result.Success {
		t.Error("Should succeed")
	}
	if result.Attempts != 1 {
		t.Errorf("Should have 1 attempt, got %d", result.Attempts)
	}
	if callCount != 1 {
		t.Errorf("Should call function once, called %d", callCount)
	}
}

func TestRetrier_FailThenSucceed(t *testing.T) {
	r := NewRetrier(RetryConfig{
		MaxRetries:      3,
		InitialInterval: 10 * time.Millisecond,
		Multiplier:      2,
	})

	callCount := 0
	result := r.Do(func() error {
		callCount++
		if callCount < 3 {
			return errors.New("temporary error")
		}
		return nil
	})

	if !result.Success {
		t.Error("Should succeed on third try")
	}
	if result.Attempts != 3 {
		t.Errorf("Should have 3 attempts, got %d", result.Attempts)
	}
}

func TestRetrier_AllFail(t *testing.T) {
	r := NewRetrier(RetryConfig{
		MaxRetries:      2,
		InitialInterval: 10 * time.Millisecond,
	})

	testErr := errors.New("persistent error")
	result := r.Do(func() error {
		return testErr
	})

	if result.Success {
		t.Error("Should fail")
	}
	if result.Attempts != 3 { // initial + 2 retries
		t.Errorf("Should have 3 attempts, got %d", result.Attempts)
	}
	if result.LastError != testErr {
		t.Errorf("Should preserve last error")
	}
}

func TestRetrier_Callback(t *testing.T) {
	r := NewRetrier(RetryConfig{
		MaxRetries:      2,
		InitialInterval: 10 * time.Millisecond,
	})

	retryCount := 0
	r.DoWithCallback(
		func() error {
			return errors.New("error")
		},
		func(attempt int, err error) {
			retryCount++
		},
	)

	if retryCount != 3 {
		t.Errorf("Callback should be called 3 times, got %d", retryCount)
	}
}

func TestRetrier_ExponentialBackoff(t *testing.T) {
	r := NewRetrier(RetryConfig{
		MaxRetries:      3,
		InitialInterval: 50 * time.Millisecond,
		MaxInterval:     1 * time.Second,
		Multiplier:      2,
		Jitter:          0, // Jitter olmadan test et
	})

	start := time.Now()
	r.Do(func() error {
		return errors.New("error")
	})
	elapsed := time.Since(start)

	// 50 + 100 + 200 = 350ms civarı olmalı
	expected := 350 * time.Millisecond
	tolerance := 100 * time.Millisecond

	if elapsed < expected-tolerance || elapsed > expected+tolerance {
		t.Errorf("Expected ~%v, got %v", expected, elapsed)
	}
}

func BenchmarkRetrier_NoRetry(b *testing.B) {
	r := NewRetrier(DefaultRetryConfig())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Do(func() error {
			return nil
		})
	}
}
