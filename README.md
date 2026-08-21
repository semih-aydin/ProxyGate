# ProxyGate - High-Performance Rate-Limited Reverse Proxy

ProxyGate, web sunucularının önüne koyabileceğiniz, gelen istekleri hedef servise (upstream server) ileten (Reverse Proxy) ve istemci (IP) bazlı istek sayısını kısıtlayan (Rate Limiter) sıfır bağımlılıklı (zero-dependency) yüksek performanslı bir ağ bileşenidir.

Go standart kütüphanesi (`net/http`, `net/http/httputil`, `sync`, `time`) kullanılarak yazılmıştır.

---

## Özellikler

- **Token Bucket Algoritması**: Yüksek hassasiyetli (nanosaniye düzeyinde) *Lazy Refill* mekanizması ile dinamik jeton yönetimi.
- **Sıfır Bağımlılık (Zero Dependencies)**: Dış kütüphane gerektirmeyen %100 Go stdlib mimarisi.
- **IP Güvenliği & Whitelist**: `r.RemoteAddr` güvenliği ile IP spoofing koruması ve tanımlı güvenilir proxy'ler için `X-Forwarded-For` / `X-Real-IP` desteği.
- **Hafıza Eviction / Temizlik**: Kullanılmayan istemci kovalarını arka planda otomatik temizleyen Garbage Collector goroutine'i.
- **Upstream Hata Yönetimi**: Upstream sunucu çöktüğünde veya ulaşılamadığında istemciye düzgün JSON `502 Bad Gateway` yanıtı.
- **Graceful Shutdown**: `SIGINT` / `SIGTERM` sinyallerinde acık bağlantıları bekleyerek güvenli kapanma.
- **Standart Rate Limit Başlıkları**: HTTP `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` ve `429 Too Many Requests` durumunda `Retry-After` başlıkları.

---

## Mimari & Çalışma Mantığı

```text
[ Client Request ] 
       │
       ▼
[ ProxyGate Server ]
       │
       ├───> 1. Extract Client IP (RemoteAddr / X-Forwarded-For)
       │
       ├───> 2. Query Rate Limiter (Token Bucket Algorithm)
       │            │
       │            ├───> [ Refill Tokens based on elapsed time ]
       │            │
       │            ├─── [ Tokens available? ]
       │            │         │
       │            │         ├── NO  ───> [ Return 429 Too Many Requests ]
       │            │         │            (Set Headers: Retry-After, X-RateLimit-*)
       │            │         │
       │            │         └── YES ───> [ Consume 1 Token & Continue ]
       │
       └───> 3. Forward Request to Target Upstream Server
                    │
                    └───> [ Relay Response Back to Client ]
```

---

## Kurulum ve Çalıştırma

### Gereksinimler
- Go 1.20 veya üzeri

### Testleri Çalıştırma
Projedeki tüm paket testlerini ve data race denetleyicisini çalıştırmak için:
```bash
go test ./... -v
```

Concurreny race durumlarını test etmek için:
```bash
go test ./... -v -race
```

### Sunucuyu Başlatma
```bash
# Projeyi doğrudan çalıştırmak için:
go run main.go

# Veya özel bir konfigürasyon dosyası belirterek:
go run main.go -config config.json
```

### Derleme (Build)
```bash
go build -o proxygate main.go
./proxygate
```

---

## Detaylı Konfigürasyon (`config.json`)

`config.json` dosyası üzerinden tüm proxy ve rate limiter parametrelerini özelleştirebilirsiniz:

```json
{
  "server": {
    "port": 8000,
    "target_upstream": "http://127.0.0.1:5000",
    "trust_proxy_headers": false
  },
  "rate_limiter": {
    "capacity": 20,
    "refill_rate_per_sec": 2.0,
    "cleanup_interval_sec": 300,
    "bucket_ttl_sec": 600,
    "ip_whitelist": [
      "127.0.0.1",
      "192.168.1.100"
    ]
  }
}
```

### Parametre Açıklamaları

| Parametre | Tip | Açıklama |
| :--- | :--- | :--- |
| `server.port` | `int` | Proxy sunucusunun dinleyeceği port numarası (Örn: `8000`). |
| `server.target_upstream` | `string` | İsteklerin yönlendirileceği hedef sunucu adresi (Örn: `http://127.0.0.1:5000`). |
| `server.trust_proxy_headers` | `bool` | `true` ise `X-Forwarded-For` başlığındaki gerçek istemci IP'sini okur. Cloudflare veya Load Balancer arkasındaysa `true` yapılmalıdır. |
| `rate_limiter.capacity` | `float64` | Bir istemcinin kovasında tutabileceği maksimum jeton sayısı (Ani burst kapasitesi). |
| `rate_limiter.refill_rate_per_sec` | `float64` | Saniye başına kovaya eklenen jeton miktarı (Örn: `2.0` = saniyede 2 istek). |
| `rate_limiter.cleanup_interval_sec` | `float64` | Bellek temizleme (Garbage Collector) kontrol aralığı (saniye cinsinden). |
| `rate_limiter.bucket_ttl_sec` | `int` | İstek atmayan pasif istemcilerin bellekten silinme süresi (saniye cinsinden). |
| `rate_limiter.ip_whitelist` | `[]string` | Rate limiter engeline takılmadan doğrudan proxy edilen IP adresleri listesi. |

---

## Örnek Yanıtlar

### 1. İstek Kabul Edildiğinde (200 OK)
```http
HTTP/1.1 200 OK
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: 1724275000
Via: 1.1 rate-limited-proxy
```

### 2. Rate Limit Aşıldığında (429 Too Many Requests)
```http
HTTP/1.1 429 Too Many Requests
Content-Type: application/json
Retry-After: 1
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1724275010

{
  "error": "Too Many Requests",
  "message": "Rate limit exceeded. Try again in 1 seconds."
}
```

### 3. Upstream Servis Kapalı Olduğunda (502 Bad Gateway)
```http
HTTP/1.1 502 Bad Gateway
Content-Type: application/json

{
  "error": "Bad Gateway",
  "message": "Upstream service unavailable"
}
```

---

## Proje Yapısı

```plaintext
├── config.json          # Sunucu ve Rate Limiter ayarları
├── main.go              # Sunucu başlatma ve graceful shutdown
├── config/
│   └── config.go        # JSON konfigürasyon yükleyici ve doğrulayıcı
├── limiter/
│   ├── bucket.go        # Token Bucket veri yapısı ve refill mantığı
│   ├── store.go         # Map yönetimi ve thread-safe erişim
│   ├── cleaner.go       # Arka plan temizlik goroutine'i
│   ├── bucket_test.go   # Bucket birim testleri
│   └── store_test.go    # Store birim testleri
├── middleware/
│   ├── limiter_mw.go    # Proxy öncesi HTTP middleware katmanı
│   └── limiter_mw_test.go # Middleware entegrasyon testleri
└── proxy/
    ├── reverse_proxy.go # Upstream sunucuya istek yönlendirme & ErrorHandler
    └── reverse_proxy_test.go # Proxy testleri
```

---

## Lisans
MIT License
