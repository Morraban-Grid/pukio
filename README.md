# Pukio

Pukio is an open-source **Point-of-Sale (POS)** system. It manages products and stock,
registers sales, calculates discounts and taxes, and reports sales indicators.

- **Backend:** Go, hexagonal architecture (ports & adapters), SQLite
- **Frontend:** TypeScript, React, Vite
- **100% free stack**, no external services. See [docs/STACK.md](docs/STACK.md).

## Screenshots

### Dashboard
KPIs for the last 7 days, daily revenue, top products and low-stock alerts.

![Dashboard](docs/screenshots/dashboard.png)

### Point of Sale
Searchable product grid, cart, order discount, payment method and live totals with tax.

![Point of Sale](docs/screenshots/pos.png)

### Receipt
Every sale produces an itemized receipt with subtotal, discount, tax, total and change.

![Receipt](docs/screenshots/receipt.png)

### Products
Catalog management with search, stock levels and per-product tax rates.

![Products](docs/screenshots/products.png)

![Product form](docs/screenshots/product-form.png)

### Sales history

![Sales history](docs/screenshots/sales.png)

## Features

- Product catalog with SKU, category, price, tax rate and stock
- Cart with quantity limits based on stock
- Per-line tax and order-level percentage discount, rounded to the cent
- Cash (with change), card and transfer payments
- Atomic checkout: the sale and the stock update succeed or fail together
- Immutable sales history and receipts
- Dashboard with revenue, average ticket, tax collected, top products and low stock

## Quick start

Requirements: Go 1.24+ and Node.js 22+ (or just Docker).

```bash
# Development (two terminals)
make dev-backend     # API on http://localhost:8080 with demo data
make dev-frontend    # UI on http://localhost:5173

# Production-style: one binary serving the API and the UI
make run             # http://localhost:8080

# Docker
docker build -t pukio . && docker run -p 8080:8080 -v pukio-data:/data pukio

# Tests
make test
```

Configuration (environment variables):

| Variable | Default | Description |
|---|---|---|
| `PUKIO_ADDR` | `:8080` | Listen address |
| `PUKIO_DB` | `file:pukio.db` | SQLite DSN |
| `PUKIO_SEED` | `false` | Load demo products and a week of sales into an empty database |
| `PUKIO_STATIC_DIR` | empty | Directory with the built SPA to serve |

## Architecture

```
backend/
  cmd/pukio/                      composition root
  internal/domain/                entities and business rules (standard library only)
  internal/application/           use cases and ports
  internal/adapters/inbound/httpapi/    REST adapter
  internal/adapters/outbound/sqlite/    persistence adapter
frontend/src/                     api client, pure domain logic, pages, components
docs/                             SPEC, TASKS, STACK, ARCHITECTURE, screenshots
```

Money is stored as integer cents and tax rates as basis points, so no floating point is
used in any calculation. Details in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Project documents (Spec Driven Development)

| Document | Purpose |
|---|---|
| [docs/SPEC.md](docs/SPEC.md) | Requirements and acceptance criteria |
| [docs/TASKS.md](docs/TASKS.md) | Task breakdown and progress |
| [docs/STACK.md](docs/STACK.md) | Technology choices |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Hexagonal design, ports, API |

## Regenerating the screenshots

`make screenshots` drives the UI with Playwright (a TypeScript script that asserts the main flows) and rewrites
`docs/screenshots/`. Start the app first with demo data and set `BASE_URL` if needed.

## License

MIT
