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

## Future (not in v1)
- Authentication and roles, refunds/returns, barcode scanning, receipt printing, CSV export,
  multi-store, PostgreSQL adapter.
