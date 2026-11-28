# 05 — Feature Catalogue

**Product:** Teman Belajar  
**Repository:** `teman-belajar`  
**Product Type:** Enterprise Digital Learning Experience Platform (LXP + LMS)

**Status:** Canonical  
**Version:** 1.2

Priority: P0 Must, P1 Should, P2 Later.

| ID | Domain | Feature | Priority | Source of Truth |
|---|---|---|---|---|
| F-PUB-001 | Public | Dynamic Homepage (Search, Populer, Kalender Event) | P0 | Portal |
| F-PUB-002 | Public | Dynamic Menu (Klik & Desktop Hover Aksesibel) | P0 | Portal |
| F-PUB-003 | Public | Static/Dynamic Pages | P0 | Portal |
| F-CMS-001 | CMS | News | P0 | Portal |
| F-CMS-002 | CMS | Announcement | P0 | Portal |
| F-CMS-003 | CMS | Editorial Workflow | P0 | Portal |
| F-KNW-001 | Knowledge | Article | P0 | Portal |
| F-KNW-002 | Knowledge | Revision | P0 | Portal |
| F-KNW-003 | Knowledge | Reviewer/Approval | P0 | Portal |
| F-KNW-004 | Knowledge | Related Content | P1 | Portal |
| F-MED-001 | Media | Asset Library | P0 | Portal |
| F-MED-002 | Media | Photo Gallery | P0 | Portal |
| F-MED-003 | Media | Video Catalogue | P0 | Portal |
| F-FAQ-001 | FAQ | FAQ + Category | P0 | Portal |
| F-SRC-001 | Search | Unified Search (Akademi, Pelatihan, Penyelenggara, Konten) | P0 | Search index / portal |
| F-LMS-001 | Learning | Course Catalogue & Filter Lanjutan | P0 | Portal metadata + Moodle |
| F-LMS-002 | Learning | Course Detail | P0 | Moodle |
| F-LMS-003 | Learning | Enrollment View | P0 | Moodle |
| F-LMS-004 | Learning | Progress | P0 | Moodle |
| F-LMS-005 | Learning | Certificate Metadata & Public Verification | P1 | Moodle/plugin + Portal verify |
| F-LMS-006 | Learning | Badge | P1 | Moodle |
| F-LMS-007 | Learning | LinkedIn Credential Integration (Add to Profile / Share) | P1 | Portal URL builder + verified cert |
| F-LXP-001 | Experience | Full Training Programs (Akademi, Penyelenggara, Lokasi, Metode, Status) | P1 | Portal experience + Moodle learning state |
| F-LXP-002 | Experience | Microlearning | P1 | Portal editorial; Moodle if formal |
| F-LXP-003 | Experience | Webinar & Live Learning | P1 | Portal orchestration + approved provider/Moodle |
| F-LXP-004 | Experience | Learning Paths (Berjenjang & Prasyarat) | P1 | Portal composition + source-owned item state |
| F-LXP-005 | Experience | Learning Journeys (Gabungan Learning Path & Guard Prasyarat) | P1 | Portal composition + completion guard |
| F-LXP-006 | Experience | Alur Seleksi Pelatihan (Batch, Berkas, Tes Substansi, Kuota, Waiting List) | P1 | Portal workflow + Moodle quiz/enrol |
| F-LXP-007 | Experience | Anti-Skip Materi & Video (Watch-Time Guard & Moodle Completion) | P1 | Portal media guard + Moodle Activity Completion/H5P |
| F-LXP-008 | Experience | Survei Pascapelatihan & Riwayat Feedback Mentor | P1 | Portal |
| F-LXP-009 | Experience | Pencatatan & Pelacakan Akumulasi JP Tahunan ASN | P1 | Portal JP ledger + Moodle/eksternal evidence |
| F-ME-001 | Experience | My Learning Dashboard | P0 | Aggregated |
| F-ENG-001 | Engagement | Bookmark & Wishlist Pelatihan | P1 | Portal |
| F-ENG-002 | Engagement | Rating & Course Reviews | P1 | Portal |
| F-ENG-003 | Engagement | Recently Viewed | P1 | Portal |
| F-ENG-004 | Engagement | Recommendation Rules & Pelatihan Paling Diminati/Populer | P1 | Portal |
| F-NOT-001 | Notification | In-app | P1 | Portal |
| F-NOT-002 | Notification | Email | P1 | Portal |
| F-ID-001 | Identity | SSO | P0 | Keycloak |
| F-ID-002 | Identity | MFA | P0/P1 policy | Keycloak |
| F-ID-003 | Identity | Role Mapping | P0 | Portal integration |
| F-ADM-001 | Admin | Content Management | P0 | Portal |
| F-ADM-002 | Admin | Taxonomy | P0 | Portal |
| F-ADM-003 | Admin | Audit Viewer | P0 | Audit |
| F-ADM-004 | Admin | Integration Health Center | P1 | Portal/observability read models |
| F-ADM-005 | Admin | Non-secret Platform Configuration | P1 | Portal configuration |
| F-AN-001 | Analytics | Portal Analytics | P1 | Portal |
| F-AI-001 | AI | Semantic Search (`pgvector` HNSW `ai-db`) | P2 | Portal + `ai-db` (`ADR-024`) |
| F-AI-002 | AI | AI Learning Assistant Chatbot (Pencarian, Syarat & Tanya Materi) | P2 | Native RAG `portal-api` + `ollama` (`ADR-024`) |
| F-GAM-001 | Gamification | XP/Level | P2 | Portal |

## Feature Ownership Rules

- Jika business logic adalah pembelajaran formal, default owner = Moodle.
- Jika business logic adalah discovery/content/experience, default owner = Portal.
- Jika fitur membutuhkan keduanya, Portal menyajikan experience dan Moodle tetap authoritative untuk learning state.
- Data tidak diduplikasi kecuali read model/cache yang memiliki TTL dan provenance.

## Feature Readiness Checklist

Sebelum feature masuk development:
- business objective jelas;
- persona jelas;
- user journey jelas;
- source of truth jelas;
- security classification jelas;
- acceptance criteria testable;
- API/data impact diketahui;
- dependency diketahui;
- observability requirement diketahui.

## UI Foundation Mapping (Superseded to Native UI under ADR-023)

| Feature Family | Active UI Foundation (`ADR-023`) | Legacy Archive |
|---|---|---|
| Public navigation/home/content | Teman Belajar Native UI (`web`) | Techwind (retired) |
| Course discovery/detail/journey/selection | Teman Belajar Native UI (`web`) | Techwind (retired) |
| My Learning, Wishlist, JP, LinkedIn Cert | Teman Belajar Native UI (`web`) | Techwind (retired) |
| Knowledge/News/FAQ/Gallery/Survey | Teman Belajar Native UI (`web`) | Techwind (retired) |
| Admin dashboard, CMS, Seleksi, Mentor, JP | Teman Belajar Native UI (`admin`) | Cuba (retired) |
| Audit/config/integration health | Teman Belajar Native UI (`admin`) | Cuba (retired) |

## Training Experience & Intelligence Expansion Mapping (Fase A–D)

Pemetaan lengkap 15 kapabilitas Pengalaman Pelatihan, Seleksi, Evaluasi Mentor, Anti-Skip, dan AI Chatbot didokumentasikan pada `docs/architecture/BLUEPRINT-KMS-LMS-LXP-PEMERINTAH-DIGITAL.md` (Bagian 8).

| Fase | Feature IDs | Kondisi Aktivasi |
|---|---|---|
| **Fase A** (Quick Wins UX & Beranda) | `F-PUB-001`, `F-PUB-002`, `F-ENG-001`, `F-ENG-004`, `F-LMS-007` | Native UI strict CSP, WCAG 2.2 AA, zero dead-end crawl lulus |
| **Fase B** (Katalog Lanjutan & Learning Journey) | `F-SRC-001`, `F-LMS-001`, `F-LXP-001`, `F-LXP-004`, `F-LXP-005` | Migrasi forward-only `042–043`, indeks Meilisearch, guard `"Belum Memenuhi Syarat"` |
| **Fase C** (Alur Seleksi, Anti-Skip, Survei & Mentor) | `F-LXP-006`, `F-LXP-007`, `F-LXP-008` | Migrasi `044–046`, validasi berkas magic-byte, Moodle adapter tes substansi & audit Admin |
| **Fase D** (AI Learning Assistant / RAG Chatbot) | `F-AI-001`, `F-AI-002` | `ADR-024` disetujui (`ai-db` `pgvector` + CPU-only `ollama` + Native UI SSE + PII scrubber + graceful fallback) |

## Post-TASK-012 Task Mapping

| Task | Feature IDs | Activation condition |
|---|---|---|
| TASK-013 | F-LXP-001 | Moodle provenance, programme APIs, Portal/Admin QA complete |
| TASK-014 | F-LXP-002, F-ENG-001, F-KNW-004 | Editorial/formal boundary and media/search contracts complete |
| TASK-015 | F-LXP-003, F-NOT-001 | Provider decision and TASK-021 reminder contract complete |
| TASK-016 | F-LXP-004 | TASK-013–015 and versioned path/progress rules complete |
| TASK-017 | F-FAQ-001 | CMS workflow, Auto-Save, SEO, public Help Center complete |
| TASK-018 | F-ADM-004 | Sanitized health/readiness and RBAC complete |
| TASK-019 | F-ADM-003 | Retention/privacy/export decisions and server authz complete |
| TASK-020 | F-PUB-001, F-PUB-002, F-ADM-005 | Typed non-secret config, preview/publish/rollback complete |
| TASK-021 | F-NOT-001, F-NOT-002 | In-app inbox complete; external channel separately approved |
| TASK-022 | F-MED-002, F-MED-003 | Curated visibility, Media governance, public QA complete |
| TASK-023 | F-ENG-003, F-ENG-004 | Safe evidence, explainability, privacy, fallback complete |
| TASK-024 | All selected expansion features | Delta release evidence and explicit human decision complete |

Detailed status and dependency order are authoritative in
`docs/roadmap/POST-TASK-012-EXPANSION-ROADMAP.md`.
