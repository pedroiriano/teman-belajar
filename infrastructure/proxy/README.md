# Production HTTPS Reverse Proxy — Teman Belajar

Direktori ini menyimpan templat reverse proxy produksi (**Caddy 2** dan **NGINX**) untuk terminasi HTTPS (TLS 1.2/1.3) di depan stack Docker Teman Belajar.

## Prinsip Keamanan & Tata Kelola (`AGENTS.md §3A.6`)

1. **Loopback-Only Containers:** Seluruh layanan Docker (`web:3100`, `admin:3101`, `api:8180`, `keycloak:8181`, `moodle:8182`, `portal-db`, `moodle-db`, `ai-db`, `redis`, `ollama`, `minio`) **tetap terikat ke `127.0.0.1` atau jaringan internal Docker** (tidak pernah diekspos langsung ke `0.0.0.0`).
2. **Zero Direct Exposure untuk Internal/AI Services:**
   - `ollama` (`:11434`), `ai-db` (`pgvector`), `portal-db`, `moodle-db`, `redis`, `search`, `prometheus`, `loki`, `tempo` **tidak pernah diproksikan ke internet publik**.
   - Endpoint `/metrics` dan `/api/v1/internal/*` diblokir `403` pada lapisan reverse proxy.
3. **Streaming SSE Asisten AI (CPU-Only):**
   - Route `/api/public/assistant/chat` wajib menonaktifkan buffering (`flush_interval -1` di Caddy; `proxy_buffering off` + `X-Accel-Buffering: no` di NGINX) dengan timeout baca **120 detik** agar token streaming `qwen2.5:3b-instruct` tampil secara real-time.
4. **Pembatasan Akses Admin:**
   - Sangat disarankan mengaktifkan filter CIDR VPN/jaringan internal instansi pada vhost `admin.belajar.instansi.go.id` dan konsol admin Keycloak `/admin/*`.

## Berkas Tersedia

- `Caddyfile.production` — Otomatisasi sertifikat TLS Let's Encrypt, HTTP/2 & HTTP/3, HSTS, dan anti-buffering SSE.
- `nginx-production.conf` — Templat NGINX enterprise dengan rate-limit zone (`tb_ai_chat`, `tb_general`), TLS 1.3, dan header keamanan.

## Pemetaan Domain Produksi

| Subdomain | Upstream Lokal (`127.0.0.1`) | Layanan |
|---|---|---|
| `belajar.instansi.go.id` | `127.0.0.1:3100` | Portal Publik Native UI (`web`) |
| `admin.belajar.instansi.go.id` | `127.0.0.1:3101` | Admin Backoffice Native UI (`admin`) |
| `lms.belajar.instansi.go.id` | `127.0.0.1:8182` | Moodle LMS (`moodle`) |
| `sso.belajar.instansi.go.id` | `127.0.0.1:8181` | Keycloak OIDC (`keycloak`) |

> **Catatan Identitas (`AGENTS.md §2A`):** Perubahan domain OIDC/Keycloak saat promosi ke staging/produksi wajib mengikuti matriks keputusan manusia `TASK-012` dan prosedur manajemen rahasia instansi.
