@echo off
REM Load Balancer Quick Start Script

echo ================================================
echo         GO LOAD BALANCER - HIZLI BASLANGIC
echo ================================================
echo.

REM Go kurulu mu kontrol et
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo [HATA] Go kurulu degil!
    echo.
    echo Go'yu su adresten indirin:
    echo https://go.dev/dl/
    echo.
    pause
    exit /b 1
)

echo [1/3] Bagimliliklar indiriliyor...
go mod tidy

echo.
echo [2/3] Test backend sunuculari baslatiliyor...
echo       (Yeni bir terminal acilacak)
start "Test Backends" cmd /k "go run cmd\testbackend\main.go"

echo.
echo 5 saniye bekleniyor...
timeout /t 5 /nobreak >nul

echo.
echo [3/3] Load Balancer baslatiliyor...
go run cmd\loadbalancer\main.go
