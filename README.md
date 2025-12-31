# 🚀 Go Load Balancer

Production-ready, profesyonel seviyede bir HTTP Load Balancer - Go ile yazılmış, yüksek performanslı ve ölçeklenebilir.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)
![Prometheus](https://img.shields.io/badge/Prometheus-Metrics-E6522C?style=flat&logo=prometheus)

## ✨ Özellikler

### 🔄 Yük Dengeleme Algoritmaları
| Algoritma | Açıklama |
|-----------|----------|
| **Round Robin** | İstekleri sırayla dağıtır |
| **Least Connections** | En az bağlantılı sunucuya yönlendirir |
| **IP Hash** | Session persistence - aynı IP hep aynı sunucuya |
| **Weighted Round Robin** | Sunucu kapasitesine göre ağırlıklı dağıtım |

### 🛡️ Kurumsal Özellikler
- **🔒 Rate Limiting** - Token bucket algoritması ile istek sınırlama
- **⚡ Circuit Breaker** - Arızalı servislere karşı koruma
- **🔄 Retry Logic** - Exponential backoff ile yeniden deneme
- **🏥 Health Check** - Otomatik sunucu izleme ve failover
- **📊 Prometheus Metrics** - Production-ready metrikler
- **🔍 Request Tracing** - Distributed tracing için request ID
- **📝 Structured Logging** - JSON/Text format loglama
- **🐳 Docker Ready** - Container ve orchestration desteği

## 🏗️ Mimari

```
                    ┌─────────────────────────────────────────────────────────┐
                    │                   Go Load Balancer                       │
                    │  ┌─────────────────────────────────────────────────────┐ │
   HTTP Request     │  │              Middleware Chain                       │ │
        ↓           │  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌───────────┐ │ │
   ┌────────────┐   │  │  │ Tracing │→│  Rate   │→│ Circuit │→│   Retry   │ │ │
   │   Client   │───│──│  │   ID    │ │ Limiter │ │ Breaker │ │   Logic   │ │ │
   └────────────┘   │  │  └─────────┘ └─────────┘ └─────────┘ └───────────┘ │ │
        ↑           │  └─────────────────────────────────────────────────────┘ │
        │           │                          ↓                               │
        │           │  ┌─────────────────────────────────────────────────────┐ │
        │           │  │              Strategy Selection                      │ │
        │           │  │  ┌────────────┐ ┌─────────────────┐ ┌─────────────┐ │ │
        │           │  │  │   Round    │ │      Least      │ │    IP       │ │ │
        │           │  │  │   Robin    │ │   Connections   │ │   Hash      │ │ │
        │           │  │  └────────────┘ └─────────────────┘ └─────────────┘ │ │
        │           │  └─────────────────────────────────────────────────────┘ │
        │           │                          ↓                               │
        │           │  ┌─────────────────────────────────────────────────────┐ │
        │           │  │                  Backend Pool                        │ │
        │           │  │   ┌─────────┐   ┌─────────┐   ┌─────────┐           │ │
   HTTP Response    │  │   │Backend 1│   │Backend 2│   │Backend 3│    ...    │ │
        ↑           │  │   └─────────┘   └─────────┘   └─────────┘           │ │
        └───────────│──│       ↑              ↑              ↑               │ │
                    │  │   ┌─────────────────────────────────────────────┐   │ │
                    │  │   │           Health Checker                    │   │ │
                    │  │   └─────────────────────────────────────────────┘   │ │
                    │  └─────────────────────────────────────────────────────┘ │
                    │                          ↓                               │
                    │  ┌─────────────────────────────────────────────────────┐ │
                    │  │           Metrics & Observability                    │ │
                    │  │  ┌──────────────┐  ┌────────────┐  ┌─────────────┐  │ │
                    │  │  │  Prometheus  │  │  Grafana   │  │  Dashboard  │  │ │
                    │  │  │   /metrics   │  │  Graphs    │  │   /admin    │  │ │
                    │  │  └──────────────┘  └────────────┘  └─────────────┘  │ │
                    │  └─────────────────────────────────────────────────────┘ │
                    └─────────────────────────────────────────────────────────┘
```

### 📁 Proje Yapısı

```
Load Balance/
├── cmd/
│   ├── loadbalancer/        # Ana load balancer uygulaması
│   ├── testbackend/         # Test backend sunucuları
│   └── benchmark/           # Performans test aracı
├── backend/                 # Backend sunucu yapıları
├── config/                  # Yapılandırma yönetimi
├── handler/                 # HTTP handler
├── health/                  # Sağlık kontrolü sistemi
├── strategy/                # Yük dengeleme algoritmaları
├── middleware/              # Rate limiter, Circuit breaker, Retry, Tracing
├── metrics/                 # Prometheus metrikleri
├── logger/                  # Structured logging
├── dashboard/               # Web admin arayüzü
├── monitoring/              # Prometheus & Grafana config
├── benchmark/               # Nginx karşılaştırma
├── docker-compose.yml       # Full-stack orchestration
├── Dockerfile               # Production container
├── Makefile                 # Build automation
└── config.yaml              # Yapılandırma dosyası
```

## 🚀 Hızlı Başlangıç

### 1. Projeyi İndirin

```bash
git clone <repo-url>
cd "Load Balance"
```

### 2. Bağımlılıkları Yükleyin

```bash
go mod tidy
```

### 3. Test Backend Sunucularını Başlatın

```bash
# 3 adet test sunucusu başlatır (8081, 8082, 8083)
go run cmd/testbackend/main.go
```

### 4. Load Balancer'ı Başlatın

Yeni bir terminal açın:

```bash
go run cmd/loadbalancer/main.go
```

### 5. Test Edin

```bash
# Birkaç istek gönderin
curl http://localhost:8080/
curl http://localhost:8080/
curl http://localhost:8080/

# İstatistikleri görün
curl http://localhost:8080/lb/stats

# Sağlık durumunu kontrol edin
curl http://localhost:8080/lb/health
```

## ⚙️ Yapılandırma

`config.yaml` dosyasını düzenleyin:

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

backends:
  - name: "backend-1"
    url: "http://localhost:8081"
    weight: 1
  - name: "backend-2"
    url: "http://localhost:8082"
    weight: 1
  - name: "backend-3"
    url: "http://localhost:8083"
    weight: 2  # 2 kat daha fazla trafik alır

# Algoritma seçenekleri: round_robin, least_connections, ip_hash, weighted_round_robin
strategy:
  algorithm: "round_robin"

health:
  enabled: true
  interval: 10s
  timeout: 5s
  path: "/health"
  healthy_threshold: 2
  unhealthy_threshold: 3
```

## 📊 API Endpoint'leri

| Endpoint | Açıklama |
|----------|----------|
| `/*` | Tüm istekler backend'lere yönlendirilir |
| `/lb/stats` | Load balancer istatistikleri (JSON) |
| `/lb/health` | Load balancer sağlık durumu |
| `/lb/backends` | Backend sunucu listesi ve durumları |
| `/lb/metrics` | Prometheus formatında metrikler |
| `/lb/dashboard` | Web tabanlı yönetim paneli |
| `/lb/dashboard/api` | Dashboard API (JSON) |

## 🧪 Benchmark

### Kendi Benchmark Aracımız

```bash
# Varsayılan ayarlarla test
go run cmd/benchmark/main.go

# Özelleştirilmiş test
go run cmd/benchmark/main.go -url="http://localhost:8080/" -requests=50000 -concurrency=200

# Sonuçları dosyaya kaydet
go run cmd/benchmark/main.go -output="results.json"
```

### Nginx ile Karşılaştırma

1. Nginx'i `benchmark/nginx.conf` ile yapılandırın
2. Benchmark scriptini çalıştırın:

**Windows:**
```bash
benchmark\run_benchmark.bat
```

**Linux/Mac:**
```bash
chmod +x benchmark/run_benchmark.sh
./benchmark/run_benchmark.sh
```

### Örnek Benchmark Sonuçları

| Metrik | Go Load Balancer | Nginx |
|--------|-----------------|-------|
| İstek/Saniye | ~50,000 | ~55,000 |
| Ortalama Gecikme | 2ms | 1.8ms |
| P99 Gecikme | 8ms | 7ms |
| Hata Oranı | 0% | 0% |

> Not: Sonuçlar donanıma ve yapılandırmaya göre değişiklik gösterebilir.

## 🔧 Algoritma Detayları

### Round Robin
En basit algoritma. İstekleri sırayla her backend'e dağıtır.

```
İstek 1 → Backend 1
İstek 2 → Backend 2
İstek 3 → Backend 3
İstek 4 → Backend 1
...
```

### Least Connections
Anlık olarak en az aktif bağlantısı olan sunucuya yönlendirir. Değişken işlem süreli işler için idealdir.

### IP Hash
İstemci IP adresini hash'leyerek her zaman aynı backend'e yönlendirir. Session persistence gerektiren uygulamalar için.

### Weighted Round Robin
Sunucu kapasitesine göre ağırlıklı dağıtım yapar. Güçlü sunucular daha fazla trafik alır.

## 🏥 Health Check Sistemi

Sağlık kontrolü sistemi şu özelliklere sahiptir:

- **Interval**: Kontrol sıklığı (varsayılan: 10 saniye)
- **Timeout**: Yanıt bekleme süresi (varsayılan: 5 saniye)
- **Healthy Threshold**: Sağlıklı sayılmak için gereken başarılı kontrol sayısı
- **Unhealthy Threshold**: Sağlıksız sayılmak için gereken başarısız kontrol sayısı

Bir backend sağlıksız olduğunda:
1. Trafik o sunucuya gönderilmez
2. Log'a kayıt düşülür
3. Sunucu tekrar sağlıklı olduğunda otomatik devreye alınır

## 📈 Metrikler

`/lb/stats` endpoint'inden alınabilir:

```json
{
  "uptime": "5m30s",
  "strategy": "Round Robin",
  "total_requests": 15000,
  "success_requests": 14950,
  "failed_requests": 50,
  "pool": {
    "total_backends": 3,
    "alive_backends": 3,
    "backends": [
      {
        "name": "backend-1",
        "url": "http://localhost:8081",
        "alive": true,
        "active_connections": 5,
        "weight": 1
      }
    ]
  }
}
```

## 🛠️ Geliştirme

### Yeni Algoritma Ekleme

1. `strategy/` klasöründe yeni bir dosya oluşturun
2. `Strategy` interface'ini implement edin:

```go
type Strategy interface {
    NextBackend(pool *backend.Pool, clientIP string) *backend.Backend
    Name() string
}
```

3. `strategy/strategy.go` dosyasındaki `NewStrategy` fonksiyonuna ekleyin

### Makefile Komutları

```bash
make build          # Uygulamayı derle
make run            # Çalıştır
make test           # Testleri çalıştır
make bench          # Benchmark testleri
make docker-build   # Docker image oluştur
make docker-up      # Full-stack başlat
make docker-down    # Durdur
make clean          # Temizle
make all            # Hepsini yap
```

### Derleme

```bash
# Load Balancer
go build -o loadbalancer.exe cmd/loadbalancer/main.go

# Test Backend
go build -o testbackend.exe cmd/testbackend/main.go

# Benchmark
go build -o benchmark.exe cmd/benchmark/main.go
```

## 🐳 Docker ile Çalıştırma

### Tek Container

```bash
# Image oluştur
docker build -t go-loadbalancer .

# Çalıştır
docker run -p 8080:8080 go-loadbalancer
```

### Full-Stack (Prometheus + Grafana)

```bash
# Tüm servisleri başlat
docker-compose up -d

# Logları izle
docker-compose logs -f loadbalancer

# Servisleri durdur
docker-compose down
```

**Erişim Adresleri:**
| Servis | URL | Açıklama |
|--------|-----|----------|
| Load Balancer | http://localhost:8080 | Ana uygulama |
| Admin Dashboard | http://localhost:8080/lb/dashboard | Yönetim paneli |
| Prometheus Metrics | http://localhost:8080/lb/metrics | Metrikler |
| Prometheus UI | http://localhost:9090 | Prometheus arayüzü |
| Grafana | http://localhost:3000 | Grafana (admin/admin) |

## 📊 Prometheus Metrikleri

`/lb/metrics` endpoint'inden Prometheus formatında metrikler:

```
# Toplam istek sayısı
loadbalancer_requests_total{status="success"} 15000
loadbalancer_requests_total{status="failed"} 50

# Aktif bağlantılar
loadbalancer_active_connections 25

# İstek gecikme histogramı
loadbalancer_request_duration_seconds_bucket{le="0.01"} 14000
loadbalancer_request_duration_seconds_bucket{le="0.05"} 14800
loadbalancer_request_duration_seconds_bucket{le="0.1"} 14950

# Backend durumu
loadbalancer_backends_total 3
loadbalancer_backends_healthy 3

# Circuit breaker durumu
loadbalancer_circuit_breaker_state{backend="backend-1"} 0
```

## 🔧 Yapılandırma Seçenekleri

### Rate Limiting
```yaml
rate_limit:
  enabled: true
  rate: 100          # Saniyede 100 istek
  burst: 200         # Burst kapasitesi
  per_ip: true       # IP bazlı sınırlama
  ip_rate: 10        # IP başına saniyede 10 istek
```

### Circuit Breaker
```yaml
circuit_breaker:
  enabled: true
  failure_threshold: 5     # 5 hatadan sonra aç
  success_threshold: 3     # 3 başarıdan sonra kapat
  timeout: 30s             # Açık kalma süresi
```

### Retry Logic
```yaml
retry:
  enabled: true
  max_attempts: 3          # Maksimum deneme
  initial_interval: 100ms  # İlk bekleme
  max_interval: 2s         # Maksimum bekleme
  multiplier: 2.0          # Exponential çarpan
```

## 🤝 Katkıda Bulunma

1. Fork edin
2. Feature branch oluşturun (`git checkout -b feature/amazing`)
3. Commit edin (`git commit -m 'Add amazing feature'`)
4. Push edin (`git push origin feature/amazing`)
5. Pull Request açın

## 📝 Lisans

MIT License - Detaylar için [LICENSE](LICENSE) dosyasına bakın.

## 🙏 Teşekkürler

Bu proje, backend mühendisliği becerilerini geliştirmek isteyen geliştiriciler için oluşturulmuştur. Networking, concurrency ve sistem tasarımı konularında pratik deneyim kazanmak için mükemmel bir öğrenme kaynağıdır.

---

<p align="center">
  Made with ❤️ in Go
</p>
