# Project Tasks

Status legend: `[x]` done and verified, `[ ]` pending. Each task references the spec in
[SPEC.md](SPEC.md). Work follows Spec Driven Development: spec -> tasks -> tests -> code.

## Phase 0 - Definition
- [x] T-00 Clean the repository (local and GitHub), keeping history.
- [x] T-01 Define the 100% free stack -> `STACK.md`.
- [x] T-02 Design the hexagonal architecture -> `ARCHITECTURE.md`.
- [x] T-03 Write the specification -> `SPEC.md`.
- [x] T-04 Write this task list.

## Phase 1 - Backend foundation (NFR-02, NFR-05)
- [x] T-10 Go module, folder layout, composition root `cmd/pukio`.
- [x] T-11 Domain: `Money`, errors (NFR-01).
- [x] T-12 Domain: `Product` with validation (FR-01, FR-05).
- [x] T-13 Domain: `Sale` aggregate and calculation rules (FR-11..FR-14, FR-17).
- [x] T-14 Domain: report read model (FR-30..FR-33).
- [x] T-15 Application: port interfaces.
- [x] T-16 Application: product service (FR-01..FR-04).
- [x] T-17 Application: sale service with transaction (FR-15, FR-16).
- [x] T-18 Application: report service.

## Phase 2 - Backend adapters
- [x] T-20 SQLite schema and migration, `TxManager`.
- [x] T-21 Product repository (FR-01..FR-04).
- [x] T-22 Sale repository and sale numbering (FR-17, FR-18, FR-20).
- [x] T-23 Report repository (FR-30..FR-33).
- [x] T-24 Demo data seed.
- [x] T-25 HTTP adapter: DTOs, routes, error mapping (NFR-07), CORS, SPA serving.
- [x] T-26 Graceful shutdown and env configuration.

## Phase 3 - Backend tests (NFR-08)
- [x] T-30 Domain tests: worked example, rounding, stock, cash, validation.
- [x] T-31 API integration test: create, duplicate, checkout, rollback, report.
- [x] T-32 Application service unit tests with in-memory fakes (FR-16 merging, rollback on failure).
- [x] T-33 Repository tests: filters, sale persistence round trip, zero-filled daily report.

## Phase 4 - Frontend (UI-01..UI-04)
- [x] T-40 Vite + React + TypeScript (strict) scaffold.
- [x] T-41 Typed API client.
- [x] T-42 Pure cart and money logic (FR-10..FR-13) with unit tests.
- [x] T-43 Dashboard page (UI-01).
- [x] T-44 Point of Sale page and receipt (UI-02, FR-19).
- [x] T-45 Products page (UI-03).
- [x] T-46 Sales history page (UI-04).
- [x] T-47 Responsive styling.
- [x] T-49 Dialogs: close button (×), Escape key and backdrop click.
- [x] T-48 Verify every UI flow end to end in a real browser (Playwright script).

## Phase 5 - Delivery
- [x] T-50 `.gitignore`, Makefile (`dev`, `build`, `test`, `seed`).
- [x] T-51 Dockerfile (multi-stage, single binary + SPA) (NFR-06).
- [x] T-52 GitHub Actions workflow: Go vet/test, frontend typecheck/test/build (NFR-08).
- [x] T-53 Capture screenshots of all four screens -> `docs/screenshots/` (NFR-09).
- [x] T-54 README in English with features, screenshots, quick start, API summary (NFR-04, NFR-09).
- [x] T-55 Final audit: every spec requirement is covered by a Go test, a Vitest test or the Playwright flow; commit and push.

## Phase 6 - Authentication and refunds (v1.1)

### 6.0 Specification and design
- [x] T-60 Specify FR-40..FR-58, NFR-10/11, UI-05..UI-08 in `SPEC.md`.
- [x] T-61 Update `ARCHITECTURE.md` (new ports, adapters, flows, API) and `STACK.md` (bcrypt).

### 6.1 Domain and application
- [x] T-62 Domain: `User`, `Role`, username/password validation (FR-40).
- [x] T-63 Domain: `Refund` aggregate, proportional amounts, remaining-amount rule, sale status (FR-50..FR-52, FR-56).
- [x] T-64 Application: `AuthService` - login, logout, authenticate, throttling (FR-41..FR-44).
- [x] T-65 Application: user management and change password (FR-46, FR-47) and bootstrap (FR-48).
- [x] T-66 Application: `RefundService` with transaction and restock (FR-50..FR-55).
- [x] T-67 Application: reports net of refunds (FR-57); cashier on sales (FR-49).

### 6.2 Adapters
- [x] T-68 SQLite: versioned migrations (`user_version`), users, sessions, refunds, sales columns.
- [x] T-69 SQLite: user, session and refund repositories; report net of refunds.
- [x] T-70 bcrypt hasher and secure token generator adapters.
- [x] T-71 HTTP: auth middleware, role guards, cookie handling, remove wildcard CORS (FR-45, NFR-10).
- [x] T-72 HTTP: auth, users and refund endpoints; sale detail with refunds.
- [x] T-73 Composition root: bootstrap and new environment variables.

### 6.3 Tests
- [x] T-74 Domain tests: refund worked examples, rounding sums, limits, status.
- [x] T-75 Application tests: login, throttling, last-admin rule, refund rollback and restock.
- [x] T-76 Repository tests: sessions, users, refunds, net report.
- [x] T-77 API tests: 401/403 matrix, login/logout, refund flow, cookie flags.

### 6.4 Frontend
- [x] T-78 Auth context, login page, protected routes, 401 handling (UI-05, UI-08).
- [x] T-79 Role-aware navigation, user menu, change-password dialog.
- [x] T-80 Users page (UI-06).
- [x] T-81 Sale status, refunds in receipt and Refund dialog (UI-04, UI-07).
- [x] T-82 Dashboard refunded KPI; hide admin features from cashiers.

### 6.5 Delivery
- [x] T-83 Update Playwright flow (login, roles, refund, users) and regenerate screenshots.
- [x] T-84 Update README and Docker/CI configuration for the new variables.
- [x] T-85 Final audit against the spec; commit and push.

## Phase 7 - CSV export (v1.2)

### 7.0 Specification
- [x] T-90 Specify FR-60..FR-68 and UI-09 in `SPEC.md`; update `ARCHITECTURE.md`.

### 7.1 Backend
- [x] T-91 Domain: `DateRange` validation, `SaleLine` / `RefundLine` read models, status from counts (FR-63).
- [x] T-92 Application: `ExportService` and ports (FR-60..FR-62).
- [x] T-93 SQLite: `ExportRepository` queries (FR-61, FR-62, FR-68).
- [x] T-94 HTTP: CSV encoder (BOM, CRLF, decimals, formula guard) (FR-64, FR-66).
- [x] T-95 HTTP: export routes, headers, file names, admin-only (FR-65, FR-67).

### 7.2 Tests
- [x] T-96 Domain and encoder tests: date range, quoting, formula guard, number formatting.
- [x] T-97 Repository test: line rows, refunded quantity, date filter, consistency with totals (FR-68).
- [x] T-98 API tests: content, headers, BOM, 401/403, 400 on bad dates, filter.

### 7.3 Frontend
- [x] T-99 Download helper with error handling and file name parsing (+ unit test).
- [x] T-100 Export buttons and date inputs (UI-09).

### 7.4 Delivery
- [x] T-101 Playwright: download and assert CSV content; screenshot.
- [x] T-102 README update, final audit, commit and push.

## Phase 8 - Dashboard by date range (v1.3)

### 8.0 Specification
- [x] T-110 Specify FR-70..FR-80 and update UI-01 in `SPEC.md`; update `ARCHITECTURE.md`.

### 8.1 Backend
- [x] T-111 Application: `ReportQuery`, range validation and limits (FR-70, FR-71, FR-80).
- [x] T-112 Domain and repository: effective `from`/`to`/`days` in the report; fix the end-of-day edge (FR-72, FR-73).
- [x] T-113 HTTP: `from`, `to`, `days` parameters and response fields (FR-70, FR-72).

### 8.2 Backend tests
- [x] T-114 Service tests: precedence, defaults, limits, single bound, future dates.
- [x] T-115 Repository test: range filter, zero-filled series, consistency of daily sums (FR-73, FR-74).
- [x] T-116 API tests: parameters, 400 cases, response fields.

### 8.3 Frontend
- [x] T-117 Pure date logic: presets, validation, URL parsing, series bucketing (+ unit tests) (FR-75..FR-77).
- [x] T-118 Dashboard: range selector, URL state, range-aware labels, chart with buckets (UI-01, FR-76..FR-78).
- [x] T-119 Dashboard export buttons (FR-79).

### 8.4 Delivery
- [x] T-120 Playwright: presets, custom range, errors, URL persistence, chart buckets; screenshots.
- [x] T-121 README update, final audit, commit and push.

## Phase 9 - Barcode scanner (v1.4)

### 9.0 Specification
- [x] T-130 Specify FR-90..FR-99 and UI-10 in `SPEC.md`; update `ARCHITECTURE.md`.

### 9.1 Backend
- [x] T-131 Domain: barcode normalization, validation, GTIN check digit, equivalent forms (FR-90, FR-91).
- [x] T-132 Migration 3 (column and partial unique index) and repository: store, search, lookup by variants (FR-91..FR-93).
- [x] T-133 Application: uniqueness across variants, `GetByBarcode` active-only (FR-91, FR-92).
- [x] T-134 HTTP: `barcode` field, `by-barcode` route (FR-92).
- [x] T-135 Seed barcodes and CSV `barcode` column (FR-99).

### 9.2 Backend tests
- [x] T-136 Domain tests: check digits, formats, variants.
- [x] T-137 Repository, service and API tests: conflict, variants, inactive, search, export.

### 9.3 Frontend
- [x] T-138 Pure logic: barcode helpers, generator, `ScanBuffer`, cart scan rules (+ unit tests) (FR-95, FR-97, FR-98).
- [x] T-139 Scanner hook and POS integration: scan field, global capture, feedback and beep (FR-94, FR-96).
- [x] T-140 Products: barcode column, form field and *Generate* (FR-98, UI-10).

### 9.4 Delivery
- [x] T-141 Playwright: simulated scanner (fast keys), manual typing not a scan, unknown code, stock limit, duplicates; screenshots.
- [x] T-142 README update, final audit, commit and push.

## Phase 10 - Store settings and receipt printing (v1.5)

### 10.0 Specification
- [x] T-150 Specify FR-110..FR-119 and UI-11 in `SPEC.md`; update `ARCHITECTURE.md`.

### 10.1 Backend
- [x] T-151 Domain: `StoreSettings` with defaults, normalization and validation (FR-110).
- [x] T-152 Migration 4, `SettingsRepository`, `SettingsService` (FR-110).
- [x] T-153 HTTP: `GET/PUT /api/settings` with roles; demo settings in the seed (FR-110).
- [x] T-154 Backend tests: domain, repository, API (roles, validation, persistence).

### 10.2 Frontend logic
- [x] T-155 Pure logic: tax breakdown by rate, device print preferences (+ unit tests) (FR-113, FR-114, FR-116).
- [x] T-156 Settings context and API client (FR-110).

### 10.3 Frontend UI
- [x] T-157 Printable receipt and refund slip in a print portal; print CSS for 58/80 mm and A4 (FR-111, FR-112, FR-115, FR-117).
- [x] T-158 Receipt dialog: *Print*, refund slips, paper size and auto-print (FR-112..FR-115).
- [x] T-159 Settings page with test receipt (FR-118, UI-11).

### 10.4 Delivery
- [x] T-160 Playwright: print media emulation, widths, one-page PDF, auto-print, refund slip, roles; screenshots.
- [x] T-161 README update, final audit, commit and push.

## Phase 11 - Comparison with the previous period (v1.6)

- [x] T-170 Specify FR-130..FR-137 and UI-12; update `ARCHITECTURE.md`.
- [x] T-171 Backend: `Report.Previous`, `ReportQuery.Compare`, previous-range resolution in `ReportService` (FR-130..FR-132).
- [x] T-172 HTTP: `compare=previous` parameter and `previous` in the DTO; 400 on invalid values (FR-130).
- [x] T-173 Backend tests: service (ranges, month boundaries, DST, leap year), API, consistency with a separate query (FR-131, FR-132).
- [x] T-174 Frontend pure logic: change calculation and direction (+ unit tests) (FR-133, FR-134).
- [x] T-175 Dashboard: switch, URL state, KPI deltas, chart markers (FR-135..FR-137).
- [x] T-176 Playwright: toggle, URL, values equal a separate request, empty previous period; screenshot.
- [x] T-177 README update, final audit, commit and push.

## Phase 12 - Same period last year and mandatory password change (v1.7)

- [x] T-180 Specify FR-140..FR-156 and UI-13; update `ARCHITECTURE.md`.
- [x] T-181 Backend: `compare=year` with the 29 February rule; tests (FR-140..FR-142).
- [x] T-182 Backend: `MustChangePassword` (domain, migration 5, repository, services, DTO) (FR-150, FR-152, FR-153).
- [x] T-183 HTTP: enforcement in the middleware, error mapping, create-user option; tests for every route (FR-151, FR-155).
- [x] T-184 Frontend: compare selector with the year option; forced password screen; Users form and status (FR-143, FR-154, UI-13).
- [x] T-185 Playwright: year comparison, forced change flow (restricted API, wrong/same password, success), screenshots.
- [x] T-186 README update, final audit, commit and push.

## Future
- Camera-based barcode scanning, label printing, direct ESC/POS/USB printing and a scannable receipt barcode,
  multi-store, comparison with the same period last year,
  PostgreSQL adapter, password recovery, two-factor authentication.
