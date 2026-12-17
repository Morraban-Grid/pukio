# Pukio Specification

Pukio is a Point-of-Sale (POS) system for a single store. It manages the product catalog,
registers sales, calculates discounts and taxes, tracks stock, and reports sales indicators.

This document is the **source of truth**. Code and tests must satisfy it; tasks in
[TASKS.md](TASKS.md) reference requirement IDs. Architecture and stack:
[ARCHITECTURE.md](ARCHITECTURE.md), [STACK.md](STACK.md).

## 1. Scope

**In scope:** product catalog, checkout, tax and discount calculation, stock control, sales
history and receipts, dashboard reports, single-currency (USD display) single-store operation.

**Out of scope (v1):** authentication and roles, multi-store, refunds, hardware (printers,
barcode scanners), offline mode, multi-currency, payment gateway integration.

## 2. Functional requirements

### Products
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-01 | Create a product | SKU (unique, stored uppercase), name, category (default "General"), price, tax rate, initial stock. Missing SKU/name -> 400. Duplicate SKU -> 409. |
| FR-02 | Edit a product | All fields editable; unknown id -> 404; SKU collision -> 409. |
| FR-03 | Deactivate a product | Soft delete: hidden from the catalog and POS, kept in sales history. |
| FR-04 | List and search products | Filter by text (name or SKU) and category; ordered by name. |
| FR-05 | Product validation | Price >= 0, tax rate 0-100%, stock >= 0; otherwise 400. |

### Sales
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-10 | Build a cart | Add products, change quantity, remove lines; quantity cannot exceed stock; out-of-stock products cannot be added. |
| FR-11 | Per-line calculation | `gross = price x qty`; `discount = gross x discount%`; `net = gross - discount`; `tax = net x tax rate`; all rounded half up to the cent. |
| FR-12 | Totals | `subtotal = sum(net)`, `tax = sum(line tax)`, `total = subtotal + tax`. |
| FR-13 | Order discount | One percentage (0-100%) applied to all lines. |
| FR-14 | Payment methods | cash, card, transfer. Cash requires `tendered >= total` and returns change; other methods are paid exactly. |
| FR-15 | Atomic checkout | Sale and stock decrements are persisted in one transaction. Insufficient stock -> 409 and nothing changes. |
| FR-16 | Duplicate lines | Repeated products in one request are merged before checking stock. |
| FR-17 | Immutable history | Sale items store a snapshot (SKU, name, unit price, tax rate). Editing a product never alters past sales. |
| FR-18 | Sale number | Human-readable, unique: `S-YYYYMMDD-NNNNN`. |
| FR-19 | Receipt | Shows lines, subtotal, discount, tax, total, payment and change. |
| FR-20 | Sales history | Newest first, limit 1-200 (default 50); open any sale to view its receipt. |

### Reports
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-30 | KPIs | Revenue, number of sales, average ticket, tax collected, discounts for the last N days (default 7). |
| FR-31 | Daily series | One entry per day, zero-filled. |
| FR-32 | Top products | Top 5 by units sold. |
| FR-33 | Low stock | Active products with stock <= 10. |

## 3. Non-functional requirements

| ID | Requirement |
|---|---|
| NFR-01 | Money is an integer in cents; rates in basis points. No floating point for money. |
| NFR-02 | Hexagonal architecture; the domain imports only the standard library. |
| NFR-03 | 100% free and open-source stack; no external services. |
| NFR-04 | All code, docs and UI text in English. |
| NFR-05 | Backend and frontend written in Go and TypeScript (strict). |
| NFR-06 | Single-command setup; production build served by one Go binary. |
| NFR-07 | Errors are `{ "error": "..." }` with 400/404/409/500; internals are never leaked. |
| NFR-08 | Tests for domain rules, use cases, API flow and frontend calculations; CI runs them. |
| NFR-09 | README shows screenshots of the UI. |

## 4. User interface

| ID | Screen | Contents |
|---|---|---|
| UI-01 | Dashboard | KPI cards, daily revenue chart, top products, low-stock alerts. |
| UI-02 | Point of Sale | Product grid with search and category filter, cart, discount, payment selector, totals, charge button, receipt dialog. |
| UI-03 | Products | Table with search, create/edit dialog, deactivate action. |
| UI-04 | Sales | History table; click a row to see the receipt. |

## 5. API contract

See the table in [ARCHITECTURE.md](ARCHITECTURE.md#rest-api). Amounts are integer cents,
rates are basis points, timestamps are RFC 3339.

## 6. Worked example (used as a test case)

Lines: 2 x $10.00 at 18% tax, 3 x $3.33 at 0% tax; order discount 10%.

| Line | Gross | Discount | Net | Tax |
|---|---|---|---|---|
| 1 | 2000 | 200 | 1800 | 324 |
| 2 | 999 | 100 | 899 | 0 |

Subtotal 2699, discount 300, tax 324, **total 3023** (cents).
