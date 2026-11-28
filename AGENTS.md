# AGENTS.md
## Engineering Constitution — Teman Belajar

This file is mandatory for every AI coding agent and human contributor.


## 0. Product Identity — Non-Negotiable

- Product Name: **Teman Belajar**
- Repository: `teman-belajar`
- Product Type: Enterprise Digital Learning Experience Platform (LXP + LMS)
- Portal service: `teman-belajar-web`
- Admin service: `teman-belajar-admin`
- API service: `teman-belajar-api`
- Worker: `teman-belajar-worker`
- Keycloak realm: `teman-belajar`
- Moodle plugin: `local_temanbelajar`

Do not invent, translate, abbreviate, or rename the product identity. Read `docs/governance/PRODUCT-IDENTITY-NAMING.md`.

## 1. Mission

Build and maintain a secure, modular **Learning Experience Platform + Moodle LMS** where:
- Portal owns experience/content.
- Moodle owns formal learning.
- Keycloak owns central identity.
- APIs and contracts isolate implementation details.

## 2. Mandatory Architecture Rules

1. Do not query Moodle database directly.
2. Do not modify Moodle core.
3. Moodle integration goes through `integration/moodle` adapter and/or approved plugin.
4. Portal API starts as modular monolith.
5. Do not create a new microservice without accepted ADR.
6. Public API must match `openapi/openapi.yaml`.
7. Database schema changes require migration.
8. Cross-module calls use declared application/domain interfaces.
9. Business logic must not live in HTTP handlers or UI components.
10. Secrets must never be committed.


## 2A. Core Identity & Account Management Boundary — FINALIZED (DO NOT MODIFY)
1. **Keycloak Integration, SSO (OpenID Connect), and Account Management logic are considered FINAL.**
2. **DO NOT MODIFY**, refactor, or rewrite any logic, services, or flows related to User Management, Role Mapping (RBAC), or Keycloak federated authentication across admin-web, portal-web, portal-api, or Keycloak configuration scripts.
3. Any future modifications to these Identity systems require explicit, overriding human authorization stating 'OVERRIDE IDENTITY BOUNDARY'.

## 3. Repository Rules

- Prefer small, task-scoped diffs.
- Do not refactor unrelated code.
- Preserve existing conventions unless an accepted ADR changes them.
- Add dependencies only when necessary; document why.
- Generated files must be reproducible.
- No vendored secrets, tokens or local credentials.

## 3A. Docker Local Environment — Mandatory

1. Read `docs/governance/DOCKER-LOCAL-ENVIRONMENT.md` before changing Docker files.
2. Docker Compose project name is always `teman-belajar`; do not pass another project name.
3. Compose service keys are fixed: `web`, `admin`, `api`, `migrate`, `portal-db`, `moodle-db`, `ai-db`, `ollama`, `redis`, `keycloak`, `minio`, `search`, `search-worker`, `moodle`, `moodle-cron`, `analytics-worker`, `prometheus`, `grafana`, `otel-collector`, `loki`, and `tempo`. `search-worker` is accepted by ADR-014; the analytics and observability runtimes are accepted by ADR-016; `ai-db` (`pgvector`) and `ollama` (CPU-only local inference) are accepted by ADR-024. This does not authorize additional services.
4. Do not add `container_name`. Compose must generate `<project>-<service>-<replica>` names.
5. Host ports come only from `infrastructure/docker/.env`; internal container ports and service DNS names remain stable.
6. Default host binding is `127.0.0.1`. Binding to `0.0.0.0` requires explicit human security approval.
7. Real local values belong in ignored `infrastructure/docker/.env`. Commit only `.env.example` placeholders.
8. Use `infrastructure/docker/teman-belajar-docker.ps1`; do not use legacy `docker-compose`.
9. Normal shutdown must not use `--volumes` or `-v`. Never run `docker system prune` as a project command.
10. Database/image major upgrades and volume deletion require explicit human approval, backup evidence, and a rollback plan.

## 4A. UI Template Governance — Non-Negotiable (Superseded to Native UI under ADR-023)

Under **ADR-023** (explicitly approved by the Project Owner on 2026-11-24), **Teman Belajar Native UI** is now the **Primary UI Foundation** for both **Public / Learner** and **Admin / Backoffice**, superseding Techwind and Cuba (`ADR-013`, `ADR-018`, `ADR-019`) across a 4-phase full replacement roadmap.

### Primary Target (Active & All New UI Development)
- **Foundation:** Teman Belajar Native UI (`services/portal-api/internal/presentation/nativeui/`)
- **Technology:** Go stdlib `html/template`, native CSS (with Tema Suasana: Pagi, Teduh, Senja), and local ECMAScript Modules (zero npm/bundler/CDN runtime dependencies)
- **Design Contract:** Strict CSP (`default-src 'self'; script-src 'self'; style-src 'self'`), functional SSR without JS, WCAG 2.2 AA contrast (≥ 4.5:1), responsive reflow (320px–1440px), zero dead-end internal links, and server-side RBAC/CSRF on authenticated mutations.

### Legacy / Retired from Active Runtime (Completed ADR-023 Phase 4 Cutover)
- **Public / Learner (Legacy Archive):** Techwind (`vendor/ui-templates/techwind/ORIGINAL/` → `apps/portal-web/`) — replaced by Native UI on `web` (`:3100`).
- **Admin / Backoffice (Legacy Archive):** Cuba (`vendor/ui-templates/cuba/ORIGINAL/` → `apps/admin-web/`) — replaced by Native UI (`-mode admin`) on `admin` (`:3101`).

Rules:
1. All new Portal and Admin UI features MUST be built on **Native UI** (`services/portal-api/internal/presentation/nativeui/`), following `ADR-021` and `ADR-023`.
2. Do not expand new UI features in legacy Techwind (`apps/portal-web/`) or Cuba (`apps/admin-web/`) unless required for critical security fixes or transition continuity until ADR-023 Phase 4 cutover completes.
3. Treat `vendor/ui-templates/techwind/ORIGINAL/` and `vendor/ui-templates/cuba/ORIGINAL/` strictly as read-only licensed archive references. Never commit purchase codes, license keys, invoices, or vendor credentials.
4. Keep any remaining unlaunched `Segera` roadmap features visibly non-active (`aria-disabled="true"`) until authorized by human roadmap acceptance (Komunitas Belajar was explicitly authorized and activated in Gelombang 3B).
5. Never introduce inline `<script>`, inline `style="..."`, or external CDN fonts/scripts/stylesheets into Native UI.
6. Every Native UI change must pass `go test -v ./internal/presentation/nativeui/...` (including zero-dead-end BFS internal link crawl and CSP checks) and maintain WCAG 2.2 AA compliance across Terang/Gelap and all Tema Suasana moods.
7. While legacy `apps/portal-web/` or `apps/admin-web/` remain deployed during transition (Phases 1–3), any maintenance edit inside those apps must preserve their existing guards (`npm run test:vendor-foundation`, Admin no-orange contract, and `docs/design-system/ADMIN-UI-VISUAL-CONTRACT.md`).
8. Moving Keycloak OIDC/SSO session handling into Native UI (ADR-023 Phase 2) remains strictly gated by **Section 2A (`OVERRIDE IDENTITY BOUNDARY`)**.

## 4. Backend Rules

- Language: Go.
- Layers: transport → application → domain → ports/adapters.
- Validate untrusted input.
- Authorization server-side.
- Use context/timeouts for I/O.
- Propagate trace/correlation ID.
- Wrap external dependency behind interface.
- No panic for normal business error.
- Avoid global mutable state.

## 5. Frontend Rules

### Primary Presentation Stack (ADR-023 — Native UI)
- Go `html/template` SSR + native CSS + local ES modules (`services/portal-api/internal/presentation/nativeui/`).
- Mobile-first, accessible semantics (WCAG 2.2 AA), strict CSP (zero inline JS/CSS), functional without JavaScript for core reading/navigation/forms.
- Implement loading/empty/error/unauthorized states and zero dead-end recovery navigation.
- Do not expose privileged API capability only through hidden UI; backend must enforce authz.
- Avoid direct Moodle calls from browser.

### Legacy Transition Stack (`apps/portal-web` & `apps/admin-web` — Maintenance-Only until ADR-023 Phase 4)
- Next.js + React + TypeScript.
- Runtime baseline is synchronized across legacy Portal/Admin: Next.js `16.4.6`, React
  `19.3.1`, Node `26.13.1`, and the exact tooling documented in
  `docs/handoffs/TASK-003F-HANDOFF.md`.
- Next.js request APIs are asynchronous. Await server `params`, `searchParams`,
  `cookies`, `headers`, and `draftMode`; use `useParams` in client route pages.
- Use ESLint flat config through `npm run lint`; `next lint` is forbidden because
  it was removed in Next.js 16.
- Dependency changes in legacy apps must keep both applications aligned and pass
  no-cache Docker `npm ci`, lint, typecheck, build, and production audit.

## 6. Data Rules

- Portal and Moodle data stores are separate ownership.
- Migrations are versioned.
- Destructive migration requires explicit review.
- Use transactions for atomic domain change.
- Add index only for demonstrated query/constraint.
- Never use cache as authoritative data.

## 7. API Rules

- Contract-first.
- OpenAPI changes in same PR as implementation.
- Consistent problem/error response.
- No breaking change without version/migration plan.
- Pagination on large lists.
- Internal API under `/internal/v1`.

## 8. Security Rules

- Least privilege.
- Deny by default.
- Validate untrusted input (See `docs/governance/SECURITY-VALIDATION.md`).
- Authorization server-side.
- No secret in code/log/URL.
- Validate issuer/audience/scope for tokens.
- Rate-limit sensitive endpoints.
- Audit privileged actions.
- File uploads use allowlist and size limits (must sniff magic bytes server-side).
- Never disable security test to make CI green.

## 9. Moodle Rules

- Use official APIs/web services first.
- Custom capability goes into versioned plugin.
- Plugin must not patch core.
- External IDs mapped explicitly.
- Events must be idempotent.
- Moodle outage must degrade gracefully.

## 9A. Media Asset Rules — Mandatory

1. Read `docs/governance/MEDIA-ASSET-MANAGEMENT.md` before changing media upload, library, editor insertion, delivery, metadata, usage, or object storage behavior.
2. The Portal API policy endpoint is the source of truth for allowed extensions/MIME and byte limits; frontend copies of these constants are forbidden.
3. `original_filename`, storage key, bucket, checksum, MIME, and stored bytes are immutable. Rename only `display_filename`; never move the MinIO object.
4. Client validation/compression never replaces server filename, extension, magic-byte, extension↔MIME, and actual-size validation.
5. Reviewer media mutations must remain denied server-side. Do not treat hidden UI as authorization.
6. Migration 004 is immutable; media schema evolution is forward-only.

## 10. Testing Rules

Every behavior change requires appropriate test:
- unit for domain logic;
- integration for DB/external adapters;
- contract for API;
- E2E for critical journeys.

Bug fix requires regression test when practical.

## 11. Documentation Rules

Update in same change when applicable:
- canonical docs;
- OpenAPI;
- ERD;
- ADR;
- runbook;
- task status.

## 12. Required Agent Workflow

Before coding:
1. Read this file.
2. Read assigned task.
3. Read relevant canonical docs/ADR.
4. Inspect code and tests.
5. State an implementation plan in task/PR notes.

Before declaring done:
1. Run formatter/lint.
2. Run relevant tests.
3. Run security checks available locally/CI.
4. Review diff for scope creep.
5. Update contracts/docs.
6. Provide verification evidence.

## 12A. Cross-Agent Alignment

- `AGENTS.md` is the single engineering constitution for Codex/ChatGPT, Gemini,
  Antigravity, humans, and future agents.
- Root `GEMINI.md` is a thin context adapter that imports this constitution and
  `docs/governance/AI-AGENT-ALIGNMENT.md`; it is not an independent authority.
- Do not create nested agent policies, hidden prompt rules, or persistent memory
  that overrides root governance without an accepted governance change.
- Run `scripts/verify-agent-governance.ps1` when agent governance, repository
  structure, security rules, Docker rules, or AI instructions change.

## 12B. Post-TASK-012 Expansion Roadmap

- TASK-013 through TASK-024 are governed by
  `docs/roadmap/POST-TASK-012-EXPANSION-ROADMAP.md` and their individual files
  under `tasks/`.
- Task numbers are stable identifiers, not automatic execution order. Resolve
  dependencies from the roadmap before coding and work on one bounded task per
  branch/PR.
- A `PLANNED` task or `Segera` label is not permission to expose a route, API,
  menu, migration, runtime, or incomplete placeholder as active.
- TASK-024 is a delta release gate for TASK-013–023 and does not replace or
  relax TASK-012 `PRODUCTION HOLD` or its outstanding human decisions.

## 13. Forbidden Without Human Approval

- architecture rewrite;
- framework replacement;
- new microservice;
- direct production action;
- destructive migration;
- permission weakening;
- security exception;
- public breaking API;
- Moodle major/minor upgrade;
- dependency with material operational/security impact;
- **modifying Keycloak, SSO, or Account Management flows (Finalized)**.

## 14. Definition of Done

A task is DONE only when:
- AC pass;
- tests pass;
- lint/typecheck pass;
- security requirements pass;
- docs/contracts updated;
- migration safe;
- observability adequate;
- no critical known defect;
- PR is reviewable and scoped.

If a requirement is ambiguous, prefer the safest implementation compatible with canonical docs and record the ambiguity; do not invent architecture.
