# Pukio Specification

Pukio is a Point-of-Sale (POS) system for a single store. It manages the product catalog,
registers sales, calculates discounts and taxes, tracks stock, and reports sales indicators.

This document is the **source of truth**. Code and tests must satisfy it; tasks in
[TASKS.md](TASKS.md) reference requirement IDs. Architecture and stack:
[ARCHITECTURE.md](ARCHITECTURE.md), [STACK.md](STACK.md).

## 1. Scope

**In scope:** product catalog, checkout, tax and discount calculation, stock control, sales
history and receipts, dashboard reports, single-currency (USD display) single-store operation.

**Added in v1.1:** authentication, roles and user management; full and partial refunds.

**Out of scope:** multi-store, hardware (printers, barcode scanners), offline mode,
multi-currency, payment gateway integration, password recovery by email, two-factor auth.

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
| FR-49 | Cashier on every sale | A sale stores the id and display name (snapshot) of the user who made it. |

### Authentication and users (v1.1)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-40 | Users and roles | Roles: `admin` and `cashier`. Username 3-32 chars (`a-z 0-9 . _ -`, stored lowercase, unique); display name required; password at least 8 characters. Violations -> 400, duplicate username -> 409. |
| FR-41 | Login | `POST /api/auth/login` with username and password creates a session and sets a cookie. Wrong password, unknown user and inactive user all return the same 401 message. |
| FR-42 | Logout | Invalidates the session on the server; the old cookie stops working immediately. |
| FR-43 | Session | Lasts 12 hours. `GET /api/auth/me` returns the current user, or 401. All `/api` routes except health and login require a session. |
| FR-44 | Brute-force protection | After 5 consecutive failed logins for a username, further attempts return 429 for 60 seconds. A successful login resets the counter. |
| FR-45 | Authorization | See the permission matrix below. A missing session -> 401; insufficient role -> 403. |
| FR-46 | User management (admin) | Create users, list users, change display name, role, active flag, and reset a password. An admin cannot deactivate or demote themselves; the system always keeps at least one active admin. Deactivating or resetting a password ends that user's sessions. |
| FR-47 | Change own password | Requires the current password; the new one must meet FR-40. Other sessions of that user are ended. |
| FR-48 | Bootstrap | If no users exist at startup: create an admin from `PUKIO_ADMIN_USER` / `PUKIO_ADMIN_PASSWORD`; if unset, create `admin` with a random password printed once in the log. With `PUKIO_SEED=true` the demo users `admin / admin123` and `cashier / cashier123` are created instead (demo only). |

**Permission matrix**

| Capability | cashier | admin |
|---|---|---|
| List/search products | yes | yes |
| Create, edit, deactivate products | no | yes |
| Checkout, list and view sales | yes | yes |
| Refund a sale | no | yes |
| Dashboard reports | no | yes |
| Manage users | no | yes |
| Change own password | yes | yes |

### Refunds (v1.1)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-50 | Refund a sale | An admin refunds a sale fully or partially, choosing items and quantities. |
| FR-51 | Refund limits | Quantity must be > 0 and cannot exceed `sold - already refunded` for that item; a reason (1-200 chars) is required. Violations -> 400 (limits) or 409 (nothing left to refund). |
| FR-52 | Refund amounts | Per unit, the net amount and tax come from the original sale snapshot (so discounts are respected), rounded half up. Refunding the last remaining units of an item returns the exact remaining amounts, so refunding everything equals the original total to the cent. |
| FR-53 | Restock | Refunded units return to stock by default; `restock: false` skips it (e.g. damaged goods). |
| FR-54 | Atomic refund | Stock and refund are persisted in one transaction. |
| FR-55 | Refund record | Number `R-YYYYMMDD-NNNNN`, sale reference, items snapshot, subtotal, tax, total, reason, restock flag, user, timestamp, and the original payment method as the refund method. |
| FR-56 | Sale status | `completed`, `partially_refunded` or `refunded`, derived from refunded quantities. The sale detail includes its refunds. |
| FR-57 | Reports net of refunds | Revenue, tax, average ticket and the daily series subtract refunds (by refund date). A `refunded` KPI shows the total refunded. Top-product units are net of refunded units. |
| FR-58 | Immutable sales | A refund never modifies the original sale or its items. |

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
| NFR-10 | Passwords are hashed with bcrypt. Session tokens are random (256 bits) and only their SHA-256 hash is stored. The cookie is `HttpOnly`, `SameSite=Strict`, and `Secure` when `PUKIO_COOKIE_SECURE=true`. Wildcard CORS is removed. |
| NFR-11 | Authentication errors never reveal whether a username exists; secrets are never logged or returned by the API. |

## 4. User interface

| ID | Screen | Contents |
|---|---|---|
| UI-01 | Dashboard | KPI cards, daily revenue chart, top products, low-stock alerts. |
| UI-02 | Point of Sale | Product grid with search and category filter, cart, discount, payment selector, totals, charge button, receipt dialog. |
| UI-03 | Products | Table with search, create/edit dialog, deactivate action. |
| UI-04 | Sales | History table with status; click a row to see the receipt, its refunds and (admin) the Refund action. |
| UI-05 | Login | Username and password form; shows a generic error; redirects to the app. |
| UI-06 | Users (admin) | Table of users, create/edit dialog, role, active flag, password reset. |
| UI-07 | Refund dialog (admin) | Per-item quantity selectors limited to refundable units, reason, restock checkbox, live refund total preview from the server rules. |
| UI-08 | Session | Sidebar shows the current user and role, a change-password action and Log out. Navigation hides what the role cannot use; a 401 returns to the login screen. |

## 5. API contract

See the table in [ARCHITECTURE.md](ARCHITECTURE.md#rest-api). Amounts are integer cents,
rates are basis points, timestamps are RFC 3339.

## 6. Worked examples (used as test cases)

### 6.1 Checkout

Lines: 2 x $10.00 at 18% tax, 3 x $3.33 at 0% tax; order discount 10%.

| Line | Gross | Discount | Net | Tax |
|---|---|---|---|---|
| 1 | 2000 | 200 | 1800 | 324 |
| 2 | 999 | 100 | 899 | 0 |

Subtotal 2699, discount 300, tax 324, **total 3023** (cents).

### 6.2 Refund
Sale above, first line (2 x $10.00, 10% discount, 18% tax): net 1800, tax 324.

- Refund 1 unit: net `round(1800 / 2) = 900`, tax `round(324 / 2) = 162`, total 1062.
- Refund the remaining unit: remaining net `1800 - 900 = 900`, remaining tax `324 - 162 = 162`.
- Three-unit item with net 1000 and tax 180: refunding 1 + 1 + 1 returns 333 + 333 + 334 net and
  60 + 60 + 60 tax; the sum equals the original exactly.
