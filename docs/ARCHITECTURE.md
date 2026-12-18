# Architecture

Pukio follows **Hexagonal Architecture** (Ports & Adapters). Business rules live in the
center and know nothing about HTTP, SQL or the UI. Everything else plugs in through ports.

```mermaid
flowchart LR
    UI[React + TypeScript SPA] -->|JSON / HTTP| HTTP
    subgraph Backend [Go backend]
        direction LR
        HTTP[Inbound adapter<br/>httpapi] --> IN((Inbound ports<br/>use cases))
        IN --> APP[Application services]
        APP --> DOM[(Domain<br/>Product, Sale, Money, Report)]
        APP --> OUT((Outbound ports<br/>repositories, TxManager, Clock))
        OUT --> SQL[Outbound adapter<br/>sqlite]
    end
    SQL --> DB[(SQLite file)]
```

## Layers and the dependency rule

Dependencies point **inward only**: adapters -> application -> domain.

| Layer | Path | Responsibility | May import |
|---|---|---|---|
| Domain | `backend/internal/domain` | Entities, value objects, business rules (tax, discount, stock, totals) | standard library only |
| Application | `backend/internal/application` | Use cases, inbound and outbound port interfaces | domain |
| Inbound adapter | `backend/internal/adapters/inbound/httpapi` | HTTP routing, DTOs, error mapping | application, domain |
| Outbound adapter | `backend/internal/adapters/outbound/sqlite` | Repositories, transactions, migrations, demo seed | application, domain |
| Composition root | `backend/cmd/pukio` | Wires adapters to ports, starts the server | everything |

## Ports

- **Inbound (driving):** `ProductUseCases`, `SaleUseCases`, `RefundUseCases`, `ReportUseCases`,
  `AuthUseCases`, `UserUseCases`, `ExportUseCases`, `SettingsUseCases`.
- **Outbound (driven):** `ProductRepository`, `SaleRepository`, `RefundRepository`,
  `ReportRepository`, `ExportRepository`, `SettingsRepository`, `UserRepository`, `SessionRepository`, `PasswordHasher`,
  `TokenGenerator`, `TxManager`, `Clock`.

Swapping SQLite for PostgreSQL, or HTTP for gRPC or a CLI, means writing a new adapter;
the domain and application layers do not change.

## Domain rules

For each sale line:

```
gross    = unit price x quantity
discount = gross x discount%        (rounded half up)
net      = gross - discount
tax      = net x product tax rate   (rounded half up)
total    = sum(net) + sum(tax)
```

- Stock can never go negative; the sale is rejected with `insufficient stock`.
- Cash payments require `tendered >= total`; change is computed.
- Sale items are snapshots (name, price, tax rate) so history is immutable.
- Products are soft-deleted (deactivated) to preserve sale history.

## Authentication and authorization

- **Sessions, not JWT.** Login verifies the password with bcrypt (`PasswordHasher` port) and
  creates a random 256-bit token (`TokenGenerator` port). Only the SHA-256 hash of the token
  is stored (`SessionRepository`), so a leaked database does not leak usable sessions.
- The token travels in an `HttpOnly`, `SameSite=Strict` cookie (`Secure` when
  `PUKIO_COOKIE_SECURE=true`). Because the SPA and API share an origin, CORS is not needed
  and is not enabled; `SameSite=Strict` is the CSRF defense.
- The HTTP adapter has two middlewares: `authenticate` (cookie -> `AuthUseCases.Authenticate`
  -> user placed in the request context) and `requireRole`. Authorization rules live in the
  route table; business invariants (e.g. "keep one admin") live in the application layer.
- `AuthService` throttles repeated failures per username (in memory) and always returns the
  same error for wrong password, unknown user and inactive user.
- Roles: `admin`, `cashier` (permission matrix in `SPEC.md`).

## Refund flow

1. `POST /api/sales/{id}/refunds` (admin) -> `RefundUseCases.Refund`.
2. `RefundService` opens a transaction, loads the sale and its previous refunds.
3. `domain.NewRefund` validates quantities against `sold - already refunded` and computes
   amounts from the sale snapshot (per-unit proportional, exact remainder on the last unit).
4. If `restock` is true the products' stock is increased; the refund is saved atomically.
5. Sale status (`completed`, `partially_refunded`, `refunded`) is derived, never stored, so it
   cannot drift. Reports subtract refunds by refund date.

## Reports by date range

`ReportUseCases.Summary` takes a `ReportQuery` (`Days` or `From`/`To`). `ReportService` turns it
into a validated pair of local calendar days (at most 366 days) and calls the `ReportRepository`
port, which returns the net-of-refunds read model. The repository is range-agnostic; all
range rules live in the application layer. The frontend keeps the range in the URL and groups
the daily series into days, weeks or months for display (pure, unit-tested logic in
`frontend/src/domain/dateRange.ts`).

### Comparison with the previous period

`ReportQuery.Compare` makes `ReportService` resolve a second range (same length, ending the day
before `from`) and run the same `ReportRepository.Summary` for it, keeping only the KPIs in
`Report.Previous`. No new port or query is needed, so both periods follow identical rules. The
percentage, the "new" and "no change" cases and the direction (good or bad) are pure client
functions (`frontend/src/domain/compare.ts`, unit-tested).

### Same period last year

`ReportQuery.Compare` also accepts `year`; the only difference is how `ReportService` derives the
second range (a pure date function in the application layer that handles 29 February). The
repository and the frontend overlay are the same as for the previous period.

## Mandatory password change

`domain.User.MustChangePassword` is stored in the `users` table. The rule "who must change" lives in
`UserService` (create, reset, bootstrap) and "how it is cleared" in `AuthService.ChangePassword`.
The HTTP adapter enforces it in one place, the authentication middleware: a user with the flag
reaches only `me`, `logout` and `password`; everything else answers 403. The SPA mirrors this
with a full-page form but is not trusted to enforce anything.

## Barcode scanning

Barcode rules (normalization, GTIN check digit, equivalent forms) are pure domain code
(`domain/barcode.go`, mirrored in `frontend/src/domain/barcode.ts`). The repository only stores
and looks up the normalized code, trying the equivalent GTIN variants the domain produces. In the
browser, a pure `ScanBuffer` decides what is a scan (speed and Enter) and a hook feeds it key
events; the POS then calls the lookup endpoint and applies the same cart rules as a click.
Camera scanning would be one more input adapter producing the same `onScan(code)` event.

## Receipt printing

Printing is a **browser adapter**, not a backend feature: the server only stores the store
information (`StoreSettings` in the domain, validated and normalized there). The frontend renders
the receipt into a dedicated `#print-root` element (a React portal) that is hidden on screen;
`@media print` hides the whole application and shows only that element, sized for 58 mm, 80 mm or
A4. The pure part (tax breakdown by rate, device preferences) is unit-tested; the print CSS is
verified in a real browser with print-media emulation and a generated PDF. A future ESC/POS or
WebUSB printer would be one more adapter that consumes the same receipt data.

## CSV export

The *data* is a use case; the *format* is an adapter concern. `ExportService` validates the
`DateRange` (domain) and returns read models (`SaleLine`, `RefundLine`, products) from the
`ExportRepository` port. The HTTP adapter encodes them as CSV (`csv.go`): BOM, CRLF, decimal
money, and the spreadsheet-formula guard. Adding another format (e.g. XLSX) means another
adapter over the same use case.

## Checkout flow

1. `POST /api/sales` -> HTTP adapter validates the DTO and calls `SaleUseCases.Checkout`.
2. `SaleService` opens a transaction through `TxManager`.
3. Products are loaded, `domain.NewSale` applies the rules and decrements stock.
4. Updated stock and the sale are persisted atomically; on any error everything rolls back.

## REST API

| Method | Path | Description |
|---|---|---|
| GET | `/api/health` | Liveness probe |
| POST | `/api/auth/login` | Start a session (public) |
| POST | `/api/auth/logout` | End the session |
| GET | `/api/auth/me` | Current user |
| POST | `/api/auth/password` | Change own password |
| GET | `/api/products` | List (`search`, `category`) - any user |
| POST / PUT / DELETE | `/api/products`, `/api/products/{id}` | Create / update / deactivate - admin |
| GET | `/api/products/{id}` | Read - any user |
| GET | `/api/products/by-barcode/{code}` | Find an active product by barcode - any user |
| POST | `/api/sales` | Checkout - any user |
| GET | `/api/sales`, `/api/sales/{id}` | History and receipt (with status and refunds) - any user |
| POST | `/api/sales/{id}/refunds` | Refund items - admin |
| GET | `/api/reports/summary?from=&to=` (or `?days=7`) | KPIs, daily series, top products, low stock for the range - admin |
| GET / PUT | `/api/settings` | Store information for receipts - read: any user, write: admin |
| GET | `/api/export/products.csv` | CSV of all products - admin |
| GET | `/api/export/sales.csv?from=&to=` | CSV of sale lines - admin |
| GET | `/api/export/refunds.csv?from=&to=` | CSV of refunded lines - admin |
| GET / POST | `/api/users` | List / create users - admin |
| PUT | `/api/users/{id}` | Update name, role, active, reset password - admin |

Errors use `{ "error": "message" }` with 400 (validation), 401 (no/invalid session), 403 (role),
404, 409 (duplicate SKU/username, insufficient stock, nothing left to refund), 429 (login
throttled) and 500. Every route except `/api/health` and `/api/auth/login` requires a session.

## Frontend

`frontend/src` is organized by responsibility: `api/` (typed HTTP client, the frontend's
outbound adapter), `auth/` (session context and route guards), `domain/` (money and cart
calculations mirroring the backend, pure and unit-tested), `pages/` (Login, Dashboard, POS,
Products, Sales, Users) and `components/`. The UI hides what a role cannot use, but the
backend is what enforces permissions.
The client-side cart totals are a preview only; the backend is the source of truth.

## Repository layout

```
backend/    Go service (hexagonal)
frontend/   React + TypeScript SPA
docs/       STACK.md, ARCHITECTURE.md, screenshots/
```
