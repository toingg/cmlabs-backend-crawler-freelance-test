# API Documentation

REST API untuk crawling website (SPA / SSR / PWA) dan menyimpan snapshot HTML ke disk.

**Base URL default:** `http://localhost:8088` **Content-Type:** `application/json`

---

## Daftar Isi

1. [Daftar Endpoint](#1-daftar-endpoint)
2. [Penjelasan Setiap Field Request](#2-penjelasan-setiap-field-request)
3. [Field Mapping per Endpoint](#3-field-mapping-per-endpoint)
4. [Format Response](#4-format-response)
5. [Tutorial Cara Pakai](#5-tutorial-cara-pakai)
6. [Detail Endpoint](#6-detail-endpoint)
7. [Tips & Tricks](#7-tips--tricks)
8. [Struktur File Hasil](#8-struktur-file-hasil)
9. [Troubleshooting](#9-troubleshooting)
10. [Limitations](#10-limitations)

---

## 1. Daftar Endpoint

| Method | Path            | Fungsi                                   |
| ------ | --------------- | ---------------------------------------- |
| `GET`  | `/health`       | Health check                             |
| `POST` | `/api/discover` | URL discovery saja (BFS same-host)       |
| `POST` | `/api/snapshot` | Ambil HTML 1 URL dan simpan ke disk      |
| `POST` | `/api/crawl`    | Discovery + snapshot semua hasil paralel |

---

## 2. Penjelasan Setiap Field Request

### 2.1 `url` _(string, required)_

URL halaman yang mau di-crawl. Harus URL valid (ada `http://` / `https://`).

```json
"url": "https://sequence.day"
```

---

### 2.2 `render` _(string, optional, default: `"auto"`)_

Strategi pengambilan HTML:

| Nilai | Kapan dipakai |
| --- | --- |
| `"auto"` | **Default.** HTTP fetch dulu → kalau detector deteksi SPA / Next.js / Nuxt / dll → fallback ke headless Chrome. |
| `"http"` | Force HTTP request biasa. Cepat, tapi gagal untuk SPA (hasilnya cuma shell `<div id="__next">`). Pakai untuk SSR / static murni. |
| `"headless"` | Force pakai chromedp. Lambat, tapi pasti dapat HTML hasil render JS. Pakai untuk PWA / SPA berat. |

```json
"render": "auto"
```

---

### 2.3 `wait_ms` _(integer, optional, default: `1500`)_

Berapa milidetik chromedp **menunggu** setelah `body` ready, sebelum mulai capture HTML. Berguna agar JavaScript sempat fetch data dan render component.

| Nilai       | Cocok untuk                                      |
| ----------- | ------------------------------------------------ |
| `1000`      | Site ringan, server cepat                        |
| `2000`      | Default yang aman untuk kebanyakan SPA           |
| `3000–5000` | Site berat  |

> Hanya berlaku untuk `render: "headless"` atau `"auto"` (saat fallback ke headless). Tidak digunakan kalau mode HTTP murni.

```json
"wait_ms": 2000
```

---

### 2.4 `max_depth` _(integer, optional, default: `2`)_

Seberapa **dalam** crawler menelusuri link dari URL awal (seed). Pakai konsep BFS (Breadth-First Search):

- `max_depth: 0` → hanya seed itu sendiri (1 halaman)
- `max_depth: 1` → seed + semua link langsung di seed
- `max_depth: 2` → seed + link di seed + link dari link tsb
- `max_depth: 3` → dst…

**Gambaran BFS depth:**

```
seed (depth 0)
    /about       (depth 1)
        /about/team   (depth 2)
        /about/career (depth 2)
    /products    (depth 1)
        /products/x   (depth 2)
```

> Semakin dalam, semakin banyak halaman & semakin lama.

```json
"max_depth": 2
```

---

### 2.5 `max_pages` _(integer, optional, default: `50`)_

**Hard limit** total halaman yang akan di-discover/crawl. Crawler berhenti begitu jumlah ini tercapai meski `max_depth` belum habis. Berguna sebagai pengaman supaya tidak kebablasan crawling 10.000 halaman.

```json
"max_pages": 50
```

---

### 2.6 `concurrency` _(integer, optional, default: `MAX_CONCURRENCY` di .env, biasanya `5`)_

Jumlah **worker paralel** untuk endpoint `/api/crawl`. Worker ambil URL dari antrian dan fetch + simpan secara bersamaan.

| Nilai | Catatan                                                      |
| ----- | ------------------------------------------------------------ |
| `1`   | Sekuensial, paling lambat tapi paling sopan ke server target |
| `3–5` | Default yang sehat                                           |
| `10+` | Cepat, tapi berisiko di-rate-limit / di-block                |

> **Auto-clamp**: kalau `render: "headless"`, `concurrency` di-batasi maksimal `2` karena tiap tab Chrome konsumsi RAM ~150 MB.

```json
"concurrency": 5
```

---

### 2.7 `seed` _(response only)_

Field di **response**, bukan request. Berisi URL awal yang sudah di-normalize (lowercase host, hapus trailing `/`, dll).

```json
"seed": "https://sequence.day"
```

---

## 3. Field Mapping per Endpoint

| Field         | `/discover` | `/snapshot` | `/crawl` |
| ------------- | :---------: | :---------: | :------: |
| `url`         |  ✅ wajib   |  ✅ wajib   | ✅ wajib |
| `render`      |     ✅      |     ✅      |    ✅    |
| `wait_ms`     |     ❌      |     ✅      |    ✅    |
| `max_depth`   |     ✅      |     ❌      |    ✅    |
| `max_pages`   |     ✅      |     ❌      |    ✅    |
| `concurrency` |     ❌      |     ❌      |    ✅    |

---

## 4. Format Response

Semua response mengikuti format standar:

### Sukses

```json
{
  "status": "success",
  "status_code": 200,
  "message": "<readable message>",
  "data": { ... }
}
```

### Error

```json
{
  "status": "error",
  "status_code": 400,
  "message": "<readable message>",
  "error": "<error detail>"
}
```

| HTTP | Penyebab umum                                        |
| ---- | ---------------------------------------------------- |
| 400  | Body JSON invalid / field wajib hilang / URL invalid |
| 502  | Fetch gagal (HTTP & headless dua-duanya gagal)       |
| 500  | Panic tak terduga (lihat log server)                 |

---

## 5. Tutorial Cara Pakai

### 5.1 Persiapan

1. **Install Go 1.26+**

   ```bash
   go version
   ```

2. **Install Docker** (untuk Chrome headless)

   ```bash
   docker --version
   ```

3. **Clone & masuk folder**

   ```bash
   git clone https://github.com/toingg/cmlabs-backend-crawler-freelance-test
   cd cmlabs-backend-crawler-freelance-test
   ```

4. **Copy env**

   ```bash
   cp .env.example .env
   ```

   Isi penting di `.env`:

   ```env
   PORT=8088
   STORAGE_DIR=output/snapshots
   MAX_CONCURRENCY=5
   CHROME_REMOTE_URL=ws://localhost:9222
   ```

5. **Install Go dependencies**

   ```bash
   go mod download
   ```

---

### 5.2 Menjalankan Server

**Step 1 — start Chrome container**

```bash
docker compose up -d
```

Cek statusnya:

```bash
docker compose ps
```

**Step 2 — start Go server**

```bash
make run
# atau
go run ./cmd/server
```

Output sukses:

```
[GIN-debug] Listening and serving HTTP on :8088
```

---

### 5.3 Test via Postman

- Method: `POST`
- URL: `http://localhost:8088/api/snapshot`
- Headers: `Content-Type: application/json`
- Body (raw JSON):
  ```json
  {
    "url": "https://example.com",
    "render": "auto",
    "wait_ms": 2000
  }
  ```

---

## 6. Detail Endpoint

### 6.1 `GET /health`

Health check.

**Response 200**

```json
{ "status": "ok" }
```

---

### 6.2 `POST /api/discover`

URL discovery same-host via BFS. Tidak menyimpan HTML.

**Request**

```bash
curl -X POST http://localhost:8088/api/discover \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://cmlabs.co",
    "max_depth": 1,
    "max_pages": 20,
    "render": "auto"
  }'
```

**Response 200**

```json
{
  "status": "success",
  "status_code": 200,
  "message": "discover completed",
  "data": {
    "seed": "https://cmlabs.co",
    "discovered": ["https://cmlabs.co", "https://cmlabs.co/en-id/case-studies", "https://cmlabs.co/en-id/services"],
    "count": 18,
    "elapsed_ms": 1832
  }
}
```

---

### 6.3 `POST /api/snapshot`

Ambil HTML 1 URL dan simpan ke `output/snapshots/<host>/<slug>.html`.

**Request**

```bash
curl -X POST http://localhost:8088/api/snapshot \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://sequence.day",
    "render": "auto",
    "wait_ms": 2000
  }'
```

**Response 200**

```json
{
  "status": "success",
  "status_code": 200,
  "message": "snapshot completed",
  "data": {
    "url": "https://sequence.day",
    "rendered_with": "headless",
    "file_path": "output/snapshots/sequence.day/index-607241d6.html",
    "size_bytes": 152340,
    "elapsed_ms": 4521
  }
}
```

> `rendered_with` selalu `http` atau `headless` — menunjukkan engine mana yang benar-benar dipakai (relevan untuk mode `auto`).

---

### 6.4 `POST /api/crawl`

Gabungan discovery + snapshot. Internal:

1. Jalankan discover (BFS) dengan parameter di bawah
2. Simpan HTML setiap URL paralel via worker pool (semaphore)
3. Tunggu semua selesai → return ringkasan

**Request**

```bash
curl -X POST http://localhost:8088/api/crawl \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://web.dev",
    "max_depth": 1,
    "max_pages": 10,
    "render": "auto",
    "wait_ms": 2000,
    "concurrency": 3
  }'
```

**Response 200**

```json
{
  "status": "success",
  "status_code": 200,
  "message": "crawl completed",
  "data": {
    "seed": "https://web.dev",
    "total": 10,
    "succeeded": 9,
    "failed": 1,
    "results": [
      {
        "url": "https://web.dev",
        "file_path": "output/snapshots/web.dev/index-abc12345.html",
        "rendered_with": "headless",
        "size_bytes": 84210
      },
      {
        "url": "https://web.dev/blocked-page",
        "error": "do: 403 Forbidden"
      }
    ],
    "elapsed_ms": 12450
  }
}
```

> Field `error` hanya muncul kalau page itu gagal; field `file_path` / `rendered_with` / `size_bytes` hanya muncul kalau sukses.

---

## 7. Tips

### 7.1 Pilih `render` yang tepat

- **Tidak yakin?** Pakai `"auto"`. Detector akan otomatis fallback ke headless kalau site-nya SPA.
- **Site WordPress / blog statis?** Pakai `"http"` — lebih cepat.
- **Site Tokopedia / Shopee / dashboard?** Pakai `"headless"` dengan `wait_ms: 3000+`.

### 7.2 Mulai dengan `max_pages` kecil

Saat pertama coba situs baru, mulai dengan `max_pages: 5` dan `max_depth: 1` dulu. Kalau sudah yakin hasilnya benar, baru naikkan.

### 7.3 Headless = berat

- 1 instance Chrome ≈ 150 MB RAM
- Kalau `concurrency: 5` + `render: headless`, otomatis di-clamp ke `2`
- Untuk crawl skala besar, naikkan resource Docker

### 7.4 File output sudah ada?

Snapshot dengan URL yang sama akan **menimpa** file lama (slug-nya sama). Aman dijalankan berkali-kali tanpa duplikasi.

### 7.5 Crawl gagal?

Cek error di response field `error`:

```json
{
  "url": "https://blocked-site.com",
  "error": "http: 403 Forbidden"
}
```

Common cause:

- `403` / `429`: site rate-limit / detect bot → kurangi `concurrency`, naikkan `wait_ms`
- `chromedp: timeout`: site terlalu berat → naikkan `wait_ms` ke `5000+`
- `connection refused`: Chrome container belum jalan → `docker compose up -d`

---

## 8. Struktur File Hasil

```
output/snapshots/
    sequence.day/
        index-607241d6.html
        about-a8f3e1c2.html
    cmlabs.co/
        index-9d96062f.html
        en-id-case-studies-x.html
    open.spotify.com/
        index-abc12345.html
```

- Path: `output/snapshots/<host>/<slug>-<sha1[:8]>.html`
  - `<host>` = host URL di-lowercase
  - `<slug>` = path URL (`/` diganti `_`, char unsafe → `-`); kosong → `index`
  - `<sha1[:8]>` = hash dari full URL (anti collision query string)
- File diawali komentar metadata: `<!-- crawled: <url> @ <ISO timestamp> via <mode> -->`
- Write atomic: `<file>.tmp` → `os.Rename`

---

## 9. Troubleshooting

| Masalah | Solusi |
| --- | --- |
| `EOF` saat headless | `docker compose restart` |
| HTML kosong / blank | Naikkan `wait_ms`, atau pakai `render: "headless"` eksplisit |
| Discovery hasilnya 1 URL doang | Site pakai SPA routing → pakai `render: "headless"` di discover |
| Port `8088` sudah dipakai | Ganti `PORT` di `.env` |
---