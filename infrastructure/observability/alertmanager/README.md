# Alertmanager & Uji Pengiriman Alert On-Call — Teman Belajar (`TASK-012 / D-012-07`)

Direktori ini menyediakan konfigurasi Alertmanager siap pakai untuk menyalurkan 6 aturan alert Prometheus ([alert.rules](../prometheus/alert.rules)) ke penerima on-call organisasi.

> **Catatan Tata Kelola (`AGENTS.md §3A.3`):** Alertmanager dijalankan sebagai layanan terkelola/eksternal oleh tim infrastruktur organisasi (bukan menambah service key baru ke `docker-compose.yml` lokal). Konfigurasi [prometheus.prod.yml](../prometheus/prometheus.prod.yml) menunjuk ke `alertmanager.internal:9093`.

## 1. Pemetaan 6 Aturan Alert ke Penerima

| Alert Rule | Severity | Penerima (`alertmanager.yml`) | Repeat |
|---|---|---|---|
| `API_Unavailable` | `critical` | `ops-critical-oncall` (Email + Webhook) | 1 jam |
| `API_High_Error_Rate` | `critical` | `ops-critical-oncall` (Email + Webhook) | 1 jam |
| `Event_Inbox_Failed` | `critical` | `ops-critical-oncall` (Email + Webhook) | 1 jam |
| `SSO_Failure_Burst` | `warning` | `security-oncall` (Email + Webhook) | 2 jam |
| `API_High_Latency` | `warning` | `ops-warning-webhook` (disupresi bila `API_Unavailable`) | 4 jam |
| `Event_Inbox_Backlog_High` | `warning` | `ops-warning-webhook` | 4 jam |

## 2. Validasi Konfigurasi Sebelum Go-Live

Validasi `alertmanager.yml` dengan `amtool` (pada host/container Alertmanager):

```bash
amtool check-config infrastructure/observability/alertmanager/alertmanager.yml
```

Validasi `prometheus.prod.yml` dan `alert.rules` dengan `promtool`:

```bash
docker exec teman-belajar-prometheus-1 promtool check rules /etc/prometheus/alert.rules
```

## 3. Drill Uji Pengiriman & Acknowledgement (`D-012-07`)

Sebelum mencabut `PRODUCTION HOLD`, operator wajib mengirim 1 alert sintetis ke Alertmanager staging/produksi dan menyimpan bukti penerimaan + acknowledgement (tanpa rahasia/PII):

```bash
# Kirim alert sintetis ke API Alertmanager v2 (hanya di jaringan privat)
curl -fsS -X POST "http://alertmanager.internal:9093/api/v2/alerts" \
  -H "Content-Type: application/json" \
  -d '[{
    "labels": {
      "alertname": "TB_Alert_Delivery_Drill",
      "service": "teman-belajar",
      "severity": "critical"
    },
    "annotations": {
      "summary": "Drill uji pengiriman alert on-call TASK-012 D-012-07",
      "description": "Konfirmasi penerima primer & sekunder menerima notifikasi dan mencatat acknowledgement."
    }
  }]'
```

### Bukti Wajib untuk Sign-Off `D-012-07`
1. Timestamp UTC pengiriman alert sintetis & timestamp diterimanya notifikasi oleh on-call primer dan sekunder.
2. Bukti *resolved notification* setelah alert berakhir.
3. Konfirmasi retensi metrik Prometheus (`30d` / `10GB` pada `docker-compose.prod.yml`) serta retensi log Loki & trace Tempo sesuai kebijakan instansi.
