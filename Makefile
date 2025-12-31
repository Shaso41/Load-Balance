# Go Load Balancer - Makefile
# Professional Build Automation

# Değişkenler
BINARY_NAME=loadbalancer
BACKEND_BINARY=testbackend
BENCHMARK_BINARY=benchmark
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-w -s -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Go değişkenleri
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOVET=$(GOCMD) vet
GOFMT=$(GOCMD) fmt
GOMOD=$(GOCMD) mod
GOLINT=golangci-lint

# Dizinler
CMD_DIR=./cmd
BUILD_DIR=./build
COVERAGE_DIR=./coverage

# Docker değişkenleri
DOCKER_IMAGE=loadbalancer
DOCKER_TAG=$(VERSION)

.PHONY: all build clean test coverage lint fmt vet deps docker docker-compose run help

# Varsayılan hedef
all: clean deps lint test build

## build: Tüm binary'leri derle
build: build-lb build-backend build-benchmark
	@echo "✅ Tüm binary'ler derlendi"

## build-lb: Load balancer'ı derle
build-lb:
	@echo "🔨 Load Balancer derleniyor..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)/loadbalancer/main.go

## build-backend: Test backend'i derle
build-backend:
	@echo "🔨 Test Backend derleniyor..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BACKEND_BINARY) $(CMD_DIR)/testbackend/main.go

## build-benchmark: Benchmark aracını derle
build-benchmark:
	@echo "🔨 Benchmark aracı derleniyor..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BENCHMARK_BINARY) $(CMD_DIR)/benchmark/main.go

## build-linux: Linux için cross-compile
build-linux:
	@echo "🐧 Linux için derleniyor..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(CMD_DIR)/loadbalancer/main.go

## build-windows: Windows için cross-compile
build-windows:
	@echo "🪟 Windows için derleniyor..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(CMD_DIR)/loadbalancer/main.go

## build-darwin: macOS için cross-compile
build-darwin:
	@echo "🍎 macOS için derleniyor..."
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(CMD_DIR)/loadbalancer/main.go
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(CMD_DIR)/loadbalancer/main.go

## build-all: Tüm platformlar için derle
build-all: build-linux build-windows build-darwin
	@echo "✅ Tüm platformlar için derleme tamamlandı"

## clean: Build dosyalarını temizle
clean:
	@echo "🧹 Temizleniyor..."
	@rm -rf $(BUILD_DIR)
	@rm -rf $(COVERAGE_DIR)
	@rm -f coverage.out coverage.html

## deps: Bağımlılıkları indir
deps:
	@echo "📦 Bağımlılıklar indiriliyor..."
	$(GOMOD) download
	$(GOMOD) tidy

## test: Testleri çalıştır
test:
	@echo "🧪 Testler çalıştırılıyor..."
	$(GOTEST) -v -race ./...

## test-short: Kısa testleri çalıştır
test-short:
	@echo "🧪 Kısa testler çalıştırılıyor..."
	$(GOTEST) -short -v ./...

## coverage: Test coverage raporu oluştur
coverage:
	@echo "📊 Coverage raporu oluşturuluyor..."
	@mkdir -p $(COVERAGE_DIR)
	$(GOTEST) -v -race -coverprofile=$(COVERAGE_DIR)/coverage.out -covermode=atomic ./...
	$(GOCMD) tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	$(GOCMD) tool cover -func=$(COVERAGE_DIR)/coverage.out
	@echo "✅ Coverage raporu: $(COVERAGE_DIR)/coverage.html"

## benchmark: Benchmark testlerini çalıştır
benchmark:
	@echo "⚡ Benchmark testleri çalıştırılıyor..."
	$(GOTEST) -bench=. -benchmem ./...

## lint: Linter çalıştır
lint:
	@echo "🔍 Lint kontrolü yapılıyor..."
	@if command -v $(GOLINT) >/dev/null 2>&1; then \
		$(GOLINT) run ./...; \
	else \
		echo "⚠️  golangci-lint yüklü değil, atlanıyor"; \
	fi

## fmt: Kodu formatla
fmt:
	@echo "✨ Kod formatlanıyor..."
	$(GOFMT) ./...

## vet: Go vet çalıştır
vet:
	@echo "🔬 Go vet çalıştırılıyor..."
	$(GOVET) ./...

## run: Load balancer'ı çalıştır
run: build-lb
	@echo "🚀 Load Balancer başlatılıyor..."
	$(BUILD_DIR)/$(BINARY_NAME)

## run-dev: Geliştirme modunda çalıştır
run-dev:
	@echo "🚀 Geliştirme modunda başlatılıyor..."
	$(GOCMD) run $(CMD_DIR)/loadbalancer/main.go -config config.yaml

## run-backends: Test backend'lerini başlat
run-backends: build-backend
	@echo "🖥️  Test backend'leri başlatılıyor..."
	$(BUILD_DIR)/$(BACKEND_BINARY)

## docker: Docker image oluştur
docker:
	@echo "🐳 Docker image oluşturuluyor..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(DOCKER_IMAGE):latest

## docker-compose: Docker Compose ile başlat
docker-compose:
	@echo "🐳 Docker Compose başlatılıyor..."
	docker-compose up --build

## docker-compose-down: Docker Compose durdur
docker-compose-down:
	@echo "🛑 Docker Compose durduruluyor..."
	docker-compose down -v

## docker-clean: Docker temizliği
docker-clean:
	@echo "🧹 Docker temizleniyor..."
	docker-compose down -v --rmi all
	docker system prune -f

## install: Binary'yi /usr/local/bin'e kur
install: build-lb
	@echo "📥 Kuruluyor..."
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "✅ $(BINARY_NAME) kuruldu"

## uninstall: Binary'yi kaldır
uninstall:
	@echo "📤 Kaldırılıyor..."
	sudo rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "✅ $(BINARY_NAME) kaldırıldı"

## version: Versiyon bilgisi
version:
	@echo "Version: $(VERSION)"
	@echo "Build Time: $(BUILD_TIME)"

## help: Bu yardım mesajını göster
help:
	@echo ""
	@echo "╔═══════════════════════════════════════════════════════════╗"
	@echo "║              GO LOAD BALANCER - MAKEFILE                  ║"
	@echo "╚═══════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "Kullanım: make [hedef]"
	@echo ""
	@echo "Hedefler:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/  /'
	@echo ""
	@echo "Örnekler:"
	@echo "  make build          - Tüm binary'leri derle"
	@echo "  make test           - Testleri çalıştır"
	@echo "  make docker-compose - Docker ile başlat"
	@echo "  make run-dev        - Geliştirme modunda çalıştır"
	@echo ""
