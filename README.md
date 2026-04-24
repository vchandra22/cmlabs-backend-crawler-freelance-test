# Website Crawler API

RESTful API untuk crawling website SSR, SPA, dan PWA dengan deteksi otomatis. Hasil crawling disimpan dalam bentuk HTML dan metadata JSON yang lengkap.

## Features

- **Smart Crawling** - Otomatis deteksi rendering type (SSR/SPA/PWA)
- **Dual Strategy** - Static HTTP untuk SSR, Headless Browser untuk SPA
- **Rich Metadata** - Simpan HTML + metadata (rendering type, requires_js, is_pwa)
- **Batch Processing** - Crawl multiple URLs sekaligus
- **API Documentation** - Built-in Swagger UI untuk testing

## Quick Start

```bash
# Install dependencies
go mod download

# Run server
go run cmd/server/main.go
```

Server berjalan di **http://localhost:8086**  
Swagger UI: **http://localhost:8086/swagger/index.html**

## API Endpoints

### Crawl Single URL
```bash
curl -X POST http://localhost:8086/api/v1/crawl \
  -H "Content-Type: application/json" \
  -d '{"url": "https://cmlabs.co"}'
```

### Crawl Batch URLs
```bash
curl -X POST http://localhost:8086/api/v1/crawl/batch \
  -H "Content-Type: application/json" \
  -d '{
    "urls": [
      "https://cmlabs.co",
      "https://sequence.day",
      "https://sekawanmedia.co.id"
    ]
  }'
```

### Get Results
```bash
# List all results
curl http://localhost:8086/api/v1/results

# Get specific domain result
curl http://localhost:8086/api/v1/results/cmlabs.co
```

## Output

Hasil crawling (HTML + metadata JSON) tersimpan di directory `output/`.

## Configuration

Edit `.env` file:

```bash
PORT=8086                # Server port
OUTPUT_DIR=output        # Output directory
REQUEST_TIMEOUT=30       # HTTP timeout (seconds)
BROWSER_TIMEOUT=60       # Browser timeout (seconds)
LOG_LEVEL=info          # Log level
```

> **Note:** Jika mengubah PORT, jalankan `swag init -g cmd/server/main.go -o docs` untuk update Swagger docs.

## Metadata Fields

Setiap crawl menghasilkan metadata:

- **rendering_type** - SSR / SPA / STATIC / UNKNOWN
- **requires_js** - Apakah butuh JavaScript
- **is_pwa** - Progressive Web App indicator
- **crawler_strategy** - STATIC_HTTP / HEADLESS_BROWSER
- **crawled_at** - Timestamp
- **title** - Page title
- **url** - Original URL
- **domain** - Extracted domain

## Architecture

**Components:**
- **Handler** - HTTP request/response
- **Service** - Business logic
- **Crawler** - Static HTTP fetching
- **Browser** - Headless Chrome rendering (ChromeDP)
- **Repository** - File storage (HTML + JSON)

## Testing

```bash
# Health check
curl http://localhost:8086/health

# View logs
tail -f server.log
```

## Requirements

- **Go 1.21+**
- **Chrome/Chromium** - Diperlukan untuk crawling website SPA/PWA yang membutuhkan JavaScript rendering

> **Note:** Crawler menggunakan dual strategy:
> - **Static HTTP** untuk website SSR (tidak perlu Chrome)
> - **Headless Browser (ChromeDP)** untuk website SPA/PWA (perlu Chrome)

```bash
# Install Chrome (Ubuntu/Debian)
sudo apt-get install chromium-browser
```

## Development

```bash
# Run server
go run cmd/server/main.go

# Build binary
go build -o bin/crawler-server cmd/server/main.go
./bin/crawler-server

# Generate Swagger docs (after updating annotations)
swag init -g cmd/server/main.go -o docs
```

