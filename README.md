# Pukio

Pukio is an open-source **Point-of-Sale (POS)** system. It manages products and stock,
registers sales, calculates discounts and taxes, and reports sales indicators.

- **Backend:** Go, hexagonal architecture (ports & adapters), SQLite
- **Frontend:** TypeScript, React, Vite
- **100% free stack**, no external services. See [docs/STACK.md](docs/STACK.md).

## Screenshots

### Sign in
Every screen and API route requires a session.

![Sign in](docs/screenshots/login.png)

### Dashboard (admin)
Net revenue (after refunds), average ticket, tax collected, refunds, revenue chart, top products and low-stock alerts
for any date range: presets (today, last 7/30 days, this month, last month, year to date) or a custom From/To.
The range lives in the URL, so reloads and shared links keep it.

![Dashboard](docs/screenshots/dashboard.png)

A longer range groups the chart by week or month so it stays readable.

![Dashboard, last 30 days](docs/screenshots/dashboard-range.png)

### Point of Sale
Searchable product grid, cart, order discount, payment method and live totals with tax.

![Point of Sale](docs/screenshots/pos.png)

### Comparison with the previous period
Choose **Previous period** in **Compare with** to see every KPI against the period of the same length right before it,
with the change, the previous value and the previous period drawn on the chart.

![Dashboard compared with the previous period](docs/screenshots/dashboard-compare.png)

### First sign-in
Accounts created with a temporary password must choose their own before doing anything else.

<img src="docs/screenshots/force-password.png" alt="Forced password change" width="520">

### Receipt printing
Print any receipt or refund slip from the receipt dialog on 58 mm or 80 mm thermal paper or A4. The paper size and
auto-print are remembered per device. Admins set the store name, address, phone, tax ID and footer in **Settings**.

<p>
  <img src="docs/screenshots/print-receipt.png" alt="Printed 80 mm receipt" width="260">
  <img src="docs/screenshots/settings.png" alt="Settings page" width="640">
</p>

### Barcode scanner
A USB or Bluetooth scanner in keyboard mode (the common default) adds products to the cart. The status line confirms
every scan and refuses unknown codes and anything beyond the available stock.

![Barcode scan in the POS](docs/screenshots/pos-scan.png)

### Receipt
Every sale produces an itemized receipt with subtotal, discount, tax, total, change and the cashier.

![Receipt](docs/screenshots/receipt.png)

### Sales history and refunds (admin)
Sales show their status. An admin can refund any item and quantity; the refund dialog previews the amount.

![Sales history](docs/screenshots/sales.png)

![Refund dialog](docs/screenshots/refund.png)

![Receipt after a refund](docs/screenshots/sale-refunded.png)

### CSV export (admin)
Export sales (one row per line), refunds and the product catalog, optionally for a date range.

![CSV export](docs/screenshots/export.png)

### Products
Catalog management with search, stock levels and per-product tax rates (read-only for cashiers).

![Products](docs/screenshots/products.png)

![Product form](docs/screenshots/product-form.png)

### Users (admin)

![Users](docs/screenshots/users.png)

![User form](docs/screenshots/user-form.png)

## Features

- Product catalog with SKU, category, price, tax rate and stock
- Cart with quantity limits based on stock
- **Barcode scanner support**: EAN-13/EAN-8/UPC-A/GTIN-14 with check-digit validation, internal codes, a generator for products without a printed code
- Per-line tax and order-level percentage discount, rounded to the cent
- Cash (with change), card and transfer payments
- Atomic checkout: the sale and the stock update succeed or fail together
- **Authentication and roles** (`admin`, `cashier`), user management, change password
- **Full and partial refunds** by item and quantity, with optional restock, reason and audit trail
- Immutable sales history and receipts; reports are net of refunds
- **Dashboard by date range** (up to 366 days) with presets, a shareable URL and one-click export of the range
- Dashboard with revenue, average ticket, tax collected, refunds, top products and low stock
- **CSV export** of products, sale lines and refunds with a date-range filter (opens correctly in Excel and Sheets)

## Mandatory password change

A user has to choose a new password at the first sign-in when: the initial admin was created from the environment or
with a generated password; an admin created the account (the *Require a password change at first sign-in* box is on by
default); or an admin set a new password for them. Until then the session can only read `GET /api/auth/me`, change the
password and sign out; every other API call answers `403 you must change your password first`, so it is enforced by
the server, not only by the screen. The new password must differ from the temporary one. Demo users (`PUKIO_SEED=true`)
and accounts that existed before this feature are not affected. Admins see *must change password* in the Users list.

## Comparing periods

On the dashboard, **Compare with** (off by default, kept in the URL as `compare=previous` or `compare=year`) adds to each
KPI an arrow, the percentage change and the previous value. For `Mar 8 - Mar 14` the previous period is
`Mar 1 - Mar 7`. More revenue, sales, ticket or tax is green; more refunds is red; both come with an arrow and a sign,
so colour is never the only signal. When the previous value is 0 it says *new* (or *no change* if both are 0) instead
of an infinite percentage. The chart marks the previous period with a dark line per bar, matched by position.

The **Compare with** selector also offers **Same period last year**: the same calendar dates one year earlier
(`2024-02-29` becomes `2023-02-28`). A year without sales reads as *new* instead of an infinite percentage.

`GET /api/reports/summary?compare=previous` or `compare=year` returns the extra `previous` object (KPIs and daily series).

## Printing receipts

Printing goes through the browser's print dialog, so it works with any printer the operating system knows (USB,
network, Bluetooth thermal printers with their driver, or "Save as PDF"). Pukio only prepares the page: the receipt
fills the paper width, with zero margins for thermal rolls, and nothing else of the application is printed.

1. **Settings** (admin): enter the store information shown on receipts and press **Print test receipt** to check
   the layout on your printer.
2. In the receipt dialog choose the **paper size**. Tick **Print automatically after each sale** to print right
   after every checkout (off by default). Both choices are stored in this browser only.
3. **Print** prints the receipt; each refund has a **Print slip** button. Past receipts print the same data, so a
   reprint is identical to the original.

The receipt shows the lines, subtotal, discount, tax, total, payment, change and a **tax breakdown by rate**. In the
browser print dialog turn off "Headers and footers" for a clean result. Tip for a thermal printer: pick its driver and
a paper size that matches the roll (58 or 80 mm) in the dialog. Not supported: direct ESC/POS or USB printing, cash
drawer kick and a barcode on the receipt.

`GET /api/settings` (any user) and `PUT /api/settings` (admin) manage the store information.

## Barcode scanning

1. Give products a barcode in **Products** (type it, scan it into the field, or press **Generate** for an in-store EAN-13).
2. Open the **Point of Sale** and scan. It works while the *Scan barcode* field is focused (the default) and also when the
   focus is anywhere else on the page, even on a product button.
3. Each scan adds one unit. Unknown codes, out-of-stock products and scans beyond the stock are refused with a message
   and a different beep (mute it with the button; the choice is remembered).

A scan is recognized as characters typed at most 50 ms apart and ended with Enter, so typing by hand in the search,
discount or any other field is never mistaken for a scan. No scanner at hand? Type a code in the scan field and press
Enter. The demo products have barcodes `2000000000015`, `2000000000022`, ... shown on their tiles.

`GET /api/products/by-barcode/{code}` finds an active product; UPC-A and EAN-13 spellings of the same GTIN match each
other. Barcodes are unique (409 otherwise). Not supported yet: camera scanning and label printing.

## Reports by date range

`GET /api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` (admin only). Both dates are inclusive and required
together, up to 366 days; `?days=N` still returns the last N days, and with no parameters the last 7.
The response includes the range actually used (`from`, `to`, `days`) and a zero-filled daily series. Sales count
on the sale date and refunds on the refund date. Days are calendar days of the server's time zone.

## CSV export

| Endpoint (admin only) | Content |
|---|---|
| `GET /api/export/products.csv` | All products, inactive included, with their barcode |
| `GET /api/export/sales.csv?from=YYYY-MM-DD&to=YYYY-MM-DD` | One row per sale line, with status and refunded quantity |
| `GET /api/export/refunds.csv?from=YYYY-MM-DD&to=YYYY-MM-DD` | One row per refunded line, with reason and restock flag |

Files are UTF-8 with a BOM, CRLF line endings, decimal money (`10.62`), percentages (`18.00`) and ISO 8601
dates. Text that starts with `=`, `+`, `-` or `@` is prefixed with `'` so a spreadsheet never runs it as a
formula (CSV injection). `from`/`to` are inclusive; leave them out to export everything.

## Roles

| Capability | cashier | admin |
|---|---|---|
| Sell, view products and sales | yes | yes |
| Create/edit products | no | yes |
| Refund a sale | no | yes |
| Dashboard, users and CSV export | no | yes |

## Security

- Passwords are hashed with bcrypt; sessions are opaque random tokens and only their SHA-256 hash is stored.
- The session cookie is `HttpOnly` and `SameSite=Strict` (add `PUKIO_COOKIE_SECURE=true` behind HTTPS). No CORS is enabled.
- Failed logins are throttled (5 attempts, then a 60 second lock) and never reveal whether a username exists.
- Permissions are enforced by the backend on every route, not only hidden in the UI.
- Serve Pukio behind HTTPS in production.

## Quick start

Requirements: Go 1.24+ and Node.js 22+ (or just Docker).

```bash
# Development (two terminals) with demo data
make dev-backend     # API on http://localhost:8080
make dev-frontend    # UI on http://localhost:5173

# Production-style: one binary serving the API and the UI (demo data)
make run             # http://localhost:8080

# Docker (demo data; remove PUKIO_SEED for a real installation)
docker build -t pukio .
docker run -p 8080:8080 -e PUKIO_SEED=true -v pukio-data:/data pukio

# Tests
make test
```

**Demo credentials** (only created with `PUKIO_SEED=true`): `admin / admin123` and `cashier / cashier123`.

**Real installation:** start without `PUKIO_SEED`. The first startup creates an admin from
`PUKIO_ADMIN_USER` / `PUKIO_ADMIN_PASSWORD`; if they are not set, it creates `admin` with a random
password printed **once** in the log. Sign in and change it from the sidebar.

Configuration (environment variables):

| Variable | Default | Description |
|---|---|---|
| `PUKIO_ADDR` | `:8080` | Listen address |
| `PUKIO_DB` | `file:pukio.db` | SQLite DSN |
| `PUKIO_SEED` | `false` | Demo products, a week of sales, refunds and the demo users (empty database only) |
| `PUKIO_ADMIN_USER` | `admin` | Username of the first admin (when there are no users) |
| `PUKIO_ADMIN_PASSWORD` | random | Password of the first admin |
| `PUKIO_COOKIE_SECURE` | `false` | Mark the session cookie `Secure` (use with HTTPS) |
| `PUKIO_STATIC_DIR` | empty | Directory with the built SPA to serve |

## Architecture

```
backend/
  cmd/pukio/                      composition root
  internal/domain/                entities and business rules (standard library only)
  internal/application/           use cases and ports
  internal/adapters/inbound/httpapi/    REST adapter
  internal/adapters/outbound/sqlite/    persistence adapter (versioned migrations)
  internal/adapters/outbound/security/  bcrypt and token generation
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

`make screenshots` drives the UI with Playwright (a TypeScript script that asserts the main flows, roles and refunds) and
rewrites `docs/screenshots/`. Start the app first with `PUKIO_SEED=true` and set `BASE_URL` if needed.

## License

MIT
