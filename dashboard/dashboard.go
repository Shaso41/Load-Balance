package dashboard

import (
	"embed"
	"encoding/json"
	"html/template"
	"loadbalancer/backend"
	"loadbalancer/metrics"
	"loadbalancer/middleware"
	"net/http"
	"time"
)

//go:embed templates/*
var templatesFS embed.FS

// Dashboard web yönetim arayüzü
type Dashboard struct {
	pool              *backend.Pool
	metrics           *metrics.Metrics
	circuitBreakers   *middleware.CircuitBreakerManager
	strategyName      string
	startTime         time.Time
	templates         *template.Template
}

// NewDashboard yeni dashboard oluşturur
func NewDashboard(
	pool *backend.Pool,
	m *metrics.Metrics,
	cbm *middleware.CircuitBreakerManager,
	strategyName string,
) *Dashboard {
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	
	return &Dashboard{
		pool:            pool,
		metrics:         m,
		circuitBreakers: cbm,
		strategyName:    strategyName,
		startTime:       time.Now(),
		templates:       tmpl,
	}
}

// DashboardData template için veri yapısı
type DashboardData struct {
	Title           string
	Uptime          string
	Strategy        string
	TotalRequests   uint64
	SuccessRate     float64
	ActiveConns     int64
	HealthyBackends int64
	TotalBackends   int64
	Backends        []BackendInfo
	CircuitBreakers map[string]interface{}
	Metrics         map[string]interface{}
	LastUpdated     string
}

// BackendInfo backend bilgisi
type BackendInfo struct {
	Name              string
	URL               string
	Alive             bool
	ActiveConnections int64
	Weight            int
	RequestCount      uint64
	ErrorCount        uint64
}

// Handler ana dashboard sayfası
func (d *Dashboard) Handler(w http.ResponseWriter, r *http.Request) {
	data := d.buildDashboardData()
	
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	d.templates.ExecuteTemplate(w, "dashboard.html", data)
}

// APIHandler JSON API endpoint'i
func (d *Dashboard) APIHandler(w http.ResponseWriter, r *http.Request) {
	data := d.buildDashboardData()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// buildDashboardData dashboard verilerini oluşturur
func (d *Dashboard) buildDashboardData() *DashboardData {
	stats := d.metrics.GetStats()
	
	backends := d.pool.GetBackends()
	backendInfos := make([]BackendInfo, 0, len(backends))
	
	backendStats := stats["backends"].(map[string]map[string]uint64)
	
	for _, b := range backends {
		info := BackendInfo{
			Name:              b.Name,
			URL:               b.URL.String(),
			Alive:             b.IsAlive(),
			ActiveConnections: b.GetConnections(),
			Weight:            b.Weight,
		}
		
		if bs, ok := backendStats[b.Name]; ok {
			info.RequestCount = bs["requests"]
			info.ErrorCount = bs["errors"]
		}
		
		backendInfos = append(backendInfos, info)
	}
	
	var cbStats map[string]interface{}
	if d.circuitBreakers != nil {
		cbStats = d.circuitBreakers.Stats()
	}
	
	successRate := stats["success_rate_percent"].(float64)
	
	return &DashboardData{
		Title:           "Go Load Balancer",
		Uptime:          time.Since(d.startTime).Round(time.Second).String(),
		Strategy:        d.strategyName,
		TotalRequests:   stats["total_requests"].(uint64),
		SuccessRate:     successRate,
		ActiveConns:     stats["active_connections"].(int64),
		HealthyBackends: stats["healthy_backends"].(int64),
		TotalBackends:   stats["total_backends"].(int64),
		Backends:        backendInfos,
		CircuitBreakers: cbStats,
		Metrics:         stats,
		LastUpdated:     time.Now().Format(time.RFC3339),
	}
}

// SetupRoutes dashboard rotalarını ayarlar
func (d *Dashboard) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/dashboard", d.Handler)
	mux.HandleFunc("/dashboard/api", d.APIHandler)
	mux.HandleFunc("/dashboard/api/backends", d.backendsAPIHandler)
	mux.HandleFunc("/dashboard/api/metrics", d.metricsAPIHandler)
}

func (d *Dashboard) backendsAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(d.pool.GetStats())
}

func (d *Dashboard) metricsAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(d.metrics.GetStats())
}
