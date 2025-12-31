#!/bin/bash
# Load Balancer Quick Start Script

echo "================================================"
echo "        GO LOAD BALANCER - HIZLI BAŞLANGIÇ"
echo "================================================"
echo ""

# Go kurulu mu kontrol et
if ! command -v go &> /dev/null; then
    echo "[HATA] Go kurulu değil!"
    echo ""
    echo "Go'yu şu adresten indirin:"
    echo "https://go.dev/dl/"
    echo ""
    exit 1
fi

echo "[1/3] Bağımlılıklar indiriliyor..."
go mod tidy

echo ""
echo "[2/3] Test backend sunucuları başlatılıyor..."
echo "      (Arka planda çalışacak)"
go run cmd/testbackend/main.go &
BACKEND_PID=$!

echo ""
echo "5 saniye bekleniyor..."
sleep 5

echo ""
echo "[3/3] Load Balancer başlatılıyor..."
go run cmd/loadbalancer/main.go

# Ctrl+C ile çıkışta backend'leri de kapat
trap "kill $BACKEND_PID 2>/dev/null" EXIT
