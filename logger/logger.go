package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"time"
)

// Level log seviyesi
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// LogEntry log kaydı
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	Caller    string                 `json:"caller,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
}

// Logger yapılandırılabilir logger
type Logger struct {
	level      Level
	output     io.Writer
	format     string // "json" veya "text"
	fields     map[string]interface{}
	callerInfo bool
	mu         sync.Mutex
}

// Config logger yapılandırması
type Config struct {
	Level      string
	Format     string
	Output     io.Writer
	CallerInfo bool
}

// New yeni logger oluşturur
func New(config Config) *Logger {
	level := parseLevel(config.Level)
	
	output := config.Output
	if output == nil {
		output = os.Stdout
	}
	
	format := config.Format
	if format == "" {
		format = "json"
	}
	
	return &Logger{
		level:      level,
		output:     output,
		format:     format,
		fields:     make(map[string]interface{}),
		callerInfo: config.CallerInfo,
	}
}

// parseLevel string'i Level'a çevirir
func parseLevel(s string) Level {
	switch s {
	case "debug", "DEBUG":
		return DEBUG
	case "info", "INFO":
		return INFO
	case "warn", "WARN", "warning", "WARNING":
		return WARN
	case "error", "ERROR":
		return ERROR
	case "fatal", "FATAL":
		return FATAL
	default:
		return INFO
	}
}

// WithFields alanlarla yeni logger döndürür
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	newLogger := &Logger{
		level:      l.level,
		output:     l.output,
		format:     l.format,
		fields:     make(map[string]interface{}),
		callerInfo: l.callerInfo,
	}
	
	// Mevcut alanları kopyala
	for k, v := range l.fields {
		newLogger.fields[k] = v
	}
	
	// Yeni alanları ekle
	for k, v := range fields {
		newLogger.fields[k] = v
	}
	
	return newLogger
}

// WithField tek alanla yeni logger döndürür
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return l.WithFields(map[string]interface{}{key: value})
}

// WithRequestID request ID ile logger döndürür
func (l *Logger) WithRequestID(requestID string) *Logger {
	return l.WithField("request_id", requestID)
}

// log ana loglama fonksiyonu
func (l *Logger) log(level Level, msg string, args ...interface{}) {
	if level < l.level {
		return
	}
	
	l.mu.Lock()
	defer l.mu.Unlock()
	
	entry := LogEntry{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		Level:     level.String(),
		Message:   fmt.Sprintf(msg, args...),
		Fields:    l.fields,
	}
	
	// Caller bilgisi ekle
	if l.callerInfo {
		if _, file, line, ok := runtime.Caller(2); ok {
			entry.Caller = fmt.Sprintf("%s:%d", file, line)
		}
	}
	
	var output string
	if l.format == "json" {
		bytes, _ := json.Marshal(entry)
		output = string(bytes) + "\n"
	} else {
		output = l.formatText(entry)
	}
	
	l.output.Write([]byte(output))
}

// formatText text formatında log çıktısı
func (l *Logger) formatText(entry LogEntry) string {
	// Emoji'ler seviye için
	emoji := map[string]string{
		"DEBUG": "🔍",
		"INFO":  "ℹ️",
		"WARN":  "⚠️",
		"ERROR": "❌",
		"FATAL": "💀",
	}
	
	e := emoji[entry.Level]
	if e == "" {
		e = "•"
	}
	
	output := fmt.Sprintf("%s %s [%s] %s",
		entry.Timestamp[:23],
		e,
		entry.Level,
		entry.Message,
	)
	
	if len(entry.Fields) > 0 {
		output += " |"
		for k, v := range entry.Fields {
			output += fmt.Sprintf(" %s=%v", k, v)
		}
	}
	
	return output + "\n"
}

// Debug debug seviyesi log
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.log(DEBUG, msg, args...)
}

// Info info seviyesi log
func (l *Logger) Info(msg string, args ...interface{}) {
	l.log(INFO, msg, args...)
}

// Warn warn seviyesi log
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.log(WARN, msg, args...)
}

// Error error seviyesi log
func (l *Logger) Error(msg string, args ...interface{}) {
	l.log(ERROR, msg, args...)
}

// Fatal fatal seviyesi log ve çıkış
func (l *Logger) Fatal(msg string, args ...interface{}) {
	l.log(FATAL, msg, args...)
	os.Exit(1)
}

// Global logger instance
var defaultLogger = New(Config{
	Level:  "info",
	Format: "text",
})

// SetDefault varsayılan logger'ı ayarlar
func SetDefault(l *Logger) {
	defaultLogger = l
}

// Default varsayılan logger'ı döndürür
func Default() *Logger {
	return defaultLogger
}

// Global log fonksiyonları
func Debug(msg string, args ...interface{}) { defaultLogger.Debug(msg, args...) }
func Info(msg string, args ...interface{})  { defaultLogger.Info(msg, args...) }
func Warn(msg string, args ...interface{})  { defaultLogger.Warn(msg, args...) }
func Error(msg string, args ...interface{}) { defaultLogger.Error(msg, args...) }
func Fatal(msg string, args ...interface{}) { defaultLogger.Fatal(msg, args...) }

func WithFields(fields map[string]interface{}) *Logger { return defaultLogger.WithFields(fields) }
func WithField(key string, value interface{}) *Logger  { return defaultLogger.WithField(key, value) }
func WithRequestID(requestID string) *Logger          { return defaultLogger.WithRequestID(requestID) }
