package strategy

import (
	"hash/fnv"
	"loadbalancer/backend"
	"net"
	"strings"
)

// IPHash istemci IP'sine göre tutarlı backend seçen strateji
// Aynı IP her zaman aynı backend'e yönlendirilir (session persistence)
type IPHash struct{}

// NewIPHash yeni IP Hash stratejisi oluşturur
func NewIPHash() *IPHash {
	return &IPHash{}
}

// NextBackend istemci IP'sine göre backend seçer
func (i *IPHash) NextBackend(pool *backend.Pool, clientIP string) *backend.Backend {
	backends := pool.GetAliveBackends()
	if len(backends) == 0 {
		return nil
	}

	// IP adresini parse et (port varsa kaldır)
	ip := extractIP(clientIP)
	
	// IP'yi hash'le
	hash := hashIP(ip)
	
	// Hash'e göre backend seç
	index := hash % uint32(len(backends))
	
	return backends[index]
}

// extractIP IP adresinden port bilgisini kaldırır
func extractIP(addr string) string {
	// IPv6 adresi kontrolü
	if strings.Contains(addr, "[") {
		// [::1]:8080 formatı
		if idx := strings.LastIndex(addr, "]"); idx != -1 {
			return addr[1:idx]
		}
	}
	
	// IPv4: host:port formatı
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		// Port yoksa direkt dön
		return addr
	}
	return host
}

// hashIP IP adresini hash'ler
func hashIP(ip string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(ip))
	return h.Sum32()
}

// Name strateji adını döndürür
func (i *IPHash) Name() string {
	return "IP Hash"
}
