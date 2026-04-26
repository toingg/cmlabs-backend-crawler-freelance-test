# cmlabs Backend Crawler — Freelance Test

REST API berbasis **Go + Gin** untuk crawling website (SPA / SSR / PWA) dan menyimpan hasil rendering ke filesystem sebagai file HTML. Mendukung 3 endpoint:

| Endpoint             | Fungsi                                   |
| -------------------- | ---------------------------------------- |
| `POST /api/discover` | URL discovery same-domain (BFS)          |
| `POST /api/snapshot` | Ambil HTML 1 URL, simpan ke disk         |
| `POST /api/crawl`    | Discovery + snapshot semua hasil paralel |

Strategi rendering **hybrid**: HTTP fetch dulu → kalau halaman terdeteksi SPA / framework client-side (Next.js, Nuxt, Remix, Vite, dll), otomatis fallback ke headless Chrome via [`chromedp`](https://github.com/chromedp/chromedp).

---

## Tech Stack

- **Go 1.26** — bahasa & runtime
- **Gin** — HTTP framework
- **chromedp** — headless Chrome controller (mode remote via Docker, atau local)
- **goquery** — HTML parsing untuk SPA detection & link extraction
- **godotenv** — env config loader
- **Docker Compose** — menjalankan Chrome headless di local container

---

## Prerequisites

| Tool                    | Versi   | Keterangan                                      |
| ----------------------- | ------- | ----------------------------------------------- |
| Go                      | 1.26    | `go version`                                    |
| Docker + Docker Compose | terbaru | Untuk menjalankan Chrome headless via container |

> Chrome lokal **tidak wajib** — default-nya pakai container. Kalau mau pakai Chrome lokal, set `CHROME_PATH` di `.env` dan kosongkan `CHROME_REMOTE_URL`.

---

## Quick Start

```bash
# 1. clone & install deps
git clone https://github.com/toingg/cmlabs-backend-crawler-freelance-test
cd cmlabs-backend-crawler-freelance-test
go mod download

# 2. siapkan env (semua punya default)
cp .env.example .env

# 3. jalankan Chrome container (sekali, biarkan jalan di background)
docker compose up -d

# 4. jalankan API server
make run
# atau: go run ./cmd/server
```

Server akan listen di `http://localhost:8088` (atau sesuai `PORT` di `.env`).

> **Cara pakai endpoint, penjelasan setiap field request, & tutorial step-by-step → lihat [docs/API-DOCUMENTATION.md](docs/API-DOCUMENTATION.md).**

---

## Project Structure

Layout **feature-based / vertical slice** — semua kode terkait fitur "crawl" dikumpulkan di `internal/crawl/`:

```
.
cmd/server/main.go           # entrypoint
config/                      # load env → Config
base/                        # standar response helper
docs/                        # API documentation & usage guide
internal/
    crawl/                   # vertical slice: fitur crawl
        dto.go               # request / response types
        handler.go           # gin handlers
        routes.go            # RegisterRoutes
        service.go           # logic business
        fetcher_http.go      # net/http fetcher
        fetcher_chromedp.go  # headless Chrome fetcher
        detector.go          # heuristik SPA / framework
        extractor.go         # parse <a href> + filter same-host
    middleware/              # cors
    storage/filestore.go     # persist HTML ke disk (atomic)
routes/routes.go             # aggregator semua route
output/snapshots/            # output HTML hasil crawl
utils/                       # urlnorm, slug
docker-compose.yml           # Chrome headless service
Makefile
README.md
```

---

## Konfigurasi

Semua via env (`.env` di root). Lihat [.env.example](.env.example).

| Env                  | Default               | Keterangan                            |
| -------------------- | --------------------- | ------------------------------------- |
| `PORT`               | `8080`                | Port HTTP server                      |
| `STORAGE_DIR`        | `output/snapshots`    | Root folder snapshot HTML             |
| `MAX_CONCURRENCY`    | `5`                   | Default concurrency `/api/crawl`      |
| `DEFAULT_TIMEOUT_MS` | `15000`               | Timeout per fetch (HTTP & headless)   |
| `DEFAULT_WAIT_MS`    | `1500`                | Sleep setelah `WaitReady` di chromedp |
| `CHROME_PATH`        | _(kosong)_            | Path Chrome lokal — opsional          |
| `CHROME_REMOTE_URL`  | `ws://localhost:9222` | URL WebSocket Chrome container        |
| `GIN_MODE`           | `release`             | `debug` \| `release`                  |

---

## Strategi Rendering Hybrid

Saat `render: "auto"`:

1. Fetch via HTTP biasa (timeout configurable, User-Agent realistic, max 5 redirect)
2. Parse hasil — tandai **needs headless** kalau:
   - Ada shell SPA (`#root`, `#app`, `#__next`, `<app-root>`, `[data-reactroot]`)
   - Ada bootstrap framework (`__NEXT_DATA__`, `self.__next_f`, `__NUXT__`, `__remixContext`, `/_next/static/`, dll)
   - Body kosong / text < 200 char
   - `<noscript>` berisi pesan "enable JavaScript"
   - Status ≥ 500
3. Kalau perlu → re-fetch via chromedp:
   - `Navigate` → `WaitReady("body")` → sleep `wait_ms` → gradual scroll (trigger lazy-load) → force-load `<img>` lazy → capture `OuterHTML("html")`

Mode eksplisit `http` atau `headless` melewati detector.

### Concurrency `/api/crawl`

Pakai bounded semaphore (`chan struct{}`) berukuran `concurrency`. Mode `headless` di-clamp maksimum 2 (Chrome berat — ~150 MB RAM per tab). Default 5 untuk HTTP.

---

## Dokumentasi

| Dokumen | Isi |
| --- | --- |
| [docs/API-DOCUMENTATION.md](docs/API-DOCUMENTATION.md) | **Spec endpoint, penjelasan setiap field request, tutorial step-by-step, troubleshooting** |
| [PLAN.md](PLAN.md) | Arsitektur & decision rationale |

---

## Limitasi & Trade-off

- **`robots.txt`** tidak di-respect (scope test)
- **Rate limiting** tidak ada — hati-hati men-crawl site besar
- **Tanpa DB** — metadata snapshot tidak terindeks
- **Sync response** untuk `/api/crawl` — site besar bisa makan menit
- **Tanpa retry** — fetch gagal langsung dianggap error
- **Snapshot HTML adalah single-page archive**, bukan pixel-perfect mirror. Site PWA berat (Tokopedia, Shopee) yang pakai CSS-in-JS runtime bisa terlihat berantakan saat dibuka offline. Konten teks & link tetap utuh untuk parsing / SEO analysis.

---
