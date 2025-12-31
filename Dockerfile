# Build stage
FROM golang:1.21-alpine AS builder

# Build için gerekli araçlar
RUN apk add --no-cache git ca-certificates tzdata

# Çalışma dizini
WORKDIR /app

# Go modüllerini önce kopyala (cache için)
COPY go.mod go.sum ./
RUN go mod download

# Kaynak kodu kopyala
COPY . .

# Binary derle
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')" \
    -o /loadbalancer \
    ./cmd/loadbalancer

# Runtime stage
FROM alpine:3.19

# Gerekli paketler
RUN apk --no-cache add ca-certificates tzdata

# Non-root user oluştur
RUN addgroup -g 1000 -S loadbalancer && \
    adduser -u 1000 -S loadbalancer -G loadbalancer

# Çalışma dizini
WORKDIR /app

# Binary'yi kopyala
COPY --from=builder /loadbalancer /app/loadbalancer

# Yapılandırma dosyasını kopyala
COPY config.yaml /app/config.yaml

# Kullanıcıyı değiştir
USER loadbalancer

# Port'u expose et
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/lb/health || exit 1

# Başlangıç komutu
ENTRYPOINT ["/app/loadbalancer"]
CMD ["-config", "/app/config.yaml"]
