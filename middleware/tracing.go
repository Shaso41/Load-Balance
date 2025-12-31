package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"
)

// RequestIDKey context key tipi
type contextKey string

const (
	RequestIDKey  contextKey = "request_id"
	RequestStart  contextKey = "request_start"
)

// RequestTracer istek izleme middleware
type RequestTracer struct {
	headerName string
}

// NewRequestTracer yeni tracer oluşturur
func NewRequestTracer(headerName string) *RequestTracer {
	if headerName == "" {
		headerName = "X-Request-ID"
	}
	return &RequestTracer{
		headerName: headerName,
	}
}

// Middleware request tracing middleware
func (rt *RequestTracer) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Request ID'yi al veya oluştur
		requestID := r.Header.Get(rt.headerName)
		if requestID == "" {
			requestID = generateRequestID()
		}
		
		// Context'e ekle
		ctx := context.WithValue(r.Context(), RequestIDKey, requestID)
		ctx = context.WithValue(ctx, RequestStart, time.Now())
		
		// Response header'a ekle
		w.Header().Set(rt.headerName, requestID)
		w.Header().Set("X-Request-Start", time.Now().Format(time.RFC3339Nano))
		
		// İsteği işle
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// generateRequestID benzersiz request ID oluşturur
func generateRequestID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GetRequestID context'ten request ID alır
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(RequestIDKey).(string); ok {
		return id
	}
	return ""
}

// GetRequestDuration context'ten istek süresini hesaplar
func GetRequestDuration(ctx context.Context) time.Duration {
	if start, ok := ctx.Value(RequestStart).(time.Time); ok {
		return time.Since(start)
	}
	return 0
}

// TracingResponseWriter response'u izleyen wrapper
type TracingResponseWriter struct {
	http.ResponseWriter
	StatusCode   int
	BytesWritten int
	wroteHeader  bool
}

// NewTracingResponseWriter yeni tracing writer oluşturur
func NewTracingResponseWriter(w http.ResponseWriter) *TracingResponseWriter {
	return &TracingResponseWriter{
		ResponseWriter: w,
		StatusCode:     http.StatusOK,
	}
}

func (w *TracingResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.StatusCode = code
		w.wroteHeader = true
		w.ResponseWriter.WriteHeader(code)
	}
}

func (w *TracingResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(b)
	w.BytesWritten += n
	return n, err
}

// Flush http.Flusher interface'i
func (w *TracingResponseWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// RequestInfo istek bilgilerini tutar
type RequestInfo struct {
	RequestID    string            `json:"request_id"`
	Method       string            `json:"method"`
	Path         string            `json:"path"`
	Query        string            `json:"query"`
	RemoteAddr   string            `json:"remote_addr"`
	UserAgent    string            `json:"user_agent"`
	Headers      map[string]string `json:"headers,omitempty"`
	StatusCode   int               `json:"status_code"`
	BytesWritten int               `json:"bytes_written"`
	Duration     time.Duration     `json:"duration"`
	Timestamp    time.Time         `json:"timestamp"`
}

// ExtractRequestInfo request'ten bilgileri çıkarır
func ExtractRequestInfo(r *http.Request, w *TracingResponseWriter, duration time.Duration) *RequestInfo {
	return &RequestInfo{
		RequestID:    GetRequestID(r.Context()),
		Method:       r.Method,
		Path:         r.URL.Path,
		Query:        r.URL.RawQuery,
		RemoteAddr:   r.RemoteAddr,
		UserAgent:    r.UserAgent(),
		StatusCode:   w.StatusCode,
		BytesWritten: w.BytesWritten,
		Duration:     duration,
		Timestamp:    time.Now(),
	}
}
