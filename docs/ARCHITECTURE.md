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

- **Inbound (driving):** `ProductUseCases`, `SaleUseCases`, `ReportUseCases`.
- **Outbound (driven):** `ProductRepository`, `SaleRepository`, `ReportRepository`,
  `TxManager`, `Clock`.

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

## Checkout flow

1. `POST /api/sales` -> HTTP adapter validates the DTO and calls `SaleUseCases.Checkout`.
2. `SaleService` opens a transaction through `TxManager`.
3. Products are loaded, `domain.NewSale` applies the rules and decrements stock.
4. Updated stock and the sale are persisted atomically; on any error everything rolls back.

## REST API

| Method | Path | Description |
|---|---|---|
| GET | `/api/health` | Liveness probe |
| GET / POST | `/api/products` | List (`search`, `category`) / create |
| GET / PUT / DELETE | `/api/products/{id}` | Read / update / deactivate |
| POST | `/api/sales` | Checkout |
| GET | `/api/sales`, `/api/sales/{id}` | History and receipt |
| GET | `/api/reports/summary?days=7` | KPIs, daily series, top products, low stock |

Errors use `{ "error": "message" }` with 400 (validation), 404, 409 (duplicate SKU or
insufficient stock) and 500.

## Frontend

`frontend/src` is organized by responsibility: `api/` (typed HTTP client, the frontend's
outbound adapter), `domain/` (money and cart calculations mirroring the backend, pure and
unit-tested), `pages/` (Dashboard, POS, Products, Sales) and `components/`.
The client-side cart totals are a preview only; the backend is the source of truth.

## Repository layout

```
backend/    Go service (hexagonal)
frontend/   React + TypeScript SPA
docs/       STACK.md, ARCHITECTURE.md, screenshots/
```
