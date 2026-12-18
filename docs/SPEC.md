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

**Added in v1.2:** CSV export of products, sales lines and refunds, with date-range filter.

**Added in v1.3:** the dashboard and reports accept any date range.

**Added in v1.4:** barcodes on products and barcode-scanner support in the point of sale.

**Added in v1.5:** store settings and receipt printing (thermal 58/80 mm or A4) from the browser.

**Added in v1.6:** comparison of the dashboard with the previous period.

**Added in v1.7:** comparison with the same period last year; mandatory password change at the first sign-in.

**Out of scope:** multi-store, label printing, direct ESC/POS or USB printer drivers (printing goes through the browser's print dialog), camera-based scanning, offline mode,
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

### CSV export (v1.2)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-60 | Export products | `GET /api/export/products.csv` returns every product, including inactive ones: `sku, name, category, price, tax_rate_percent, stock, active, created_at`. |
| FR-61 | Export sales | `GET /api/export/sales.csv` returns **one row per sale line**: `sale_number, sale_date, cashier, payment, status, sku, product, quantity, unit_price, discount, net, tax_rate_percent, tax, line_total, refunded_quantity`. Rows are ordered by sale, then line. |
| FR-62 | Export refunds | `GET /api/export/refunds.csv` returns one row per refunded line: `refund_number, refund_date, sale_number, user, method, sku, product, quantity, net, tax, total, reason, restocked`. |
| FR-63 | Date range | Sales and refunds accept optional `from` and `to` (`YYYY-MM-DD`, inclusive, by the sale date / refund date). Omitted means unbounded. Invalid dates or `from` after `to` -> 400. |
| FR-64 | Format | UTF-8 with a byte-order mark (opens correctly in Excel), RFC 4180 quoting, CRLF line endings, a header row. Money is a decimal with a dot (`12.34`), rates are percentages (`18.00`), dates are ISO 8601 (RFC 3339). Header and values are in English. |
| FR-65 | File name | `Content-Disposition: attachment` with `pukio-<kind>[-<from>_<to>].csv` and `Content-Type: text/csv; charset=utf-8`. |
| FR-66 | Spreadsheet-formula safety | Any text cell that starts with `=`, `+`, `-`, `@`, tab or carriage return is prefixed with `'` so spreadsheets never execute it (CSV injection). Numbers are generated by the system and are not altered. |
| FR-67 | Permissions | Admin only (401 without session, 403 for cashiers). |
| FR-68 | Consistency | Exported totals match the app: for any range, the sum of `line_total` over sale lines equals the sum of the sales totals, and the sum of refund `total` equals the refunds total. |

### Barcodes and scanner (v1.4)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-90 | Product barcode | A product may have an optional barcode: 4-32 characters `A-Z a-z 0-9 -`, stored uppercase. Numeric codes of 8, 12, 13 or 14 digits (EAN-8, UPC-A, EAN-13, GTIN-14) must have a valid GTIN check digit, otherwise 400 `invalid barcode check digit`. Other formats are accepted as internal codes. |
| FR-91 | Unique barcode | No two products share a barcode (409). The same GTIN written in different lengths counts as the same code (see 6.4). Empty barcodes never conflict. |
| FR-92 | Lookup | `GET /api/products/by-barcode/{code}` (any signed-in user) returns the active product with that barcode, matching equivalent GTIN forms; unknown or inactive -> 404. |
| FR-93 | Search | The product search (`?search=`) also matches the barcode. |
| FR-94 | Scanning in the POS | A hardware scanner (keyboard emulation: characters typed very fast, then Enter) adds the product to the cart. It works while a *Scan barcode* field is focused (default) and also when the focus is on the page but not in another field (e.g. after clicking a product). Typing by hand in the search, discount or any other field is never treated as a scan. |
| FR-95 | Cart rules for a scan | Each scan adds 1 unit; repeated scans of the same product increase the quantity. Out-of-stock products, and scans beyond the available stock, are refused with a clear message and the cart is left unchanged. An unknown code shows `Unknown barcode <code>`. |
| FR-96 | Feedback | Every scan shows a success or error message (announced to screen readers, cleared after 3 seconds) and plays a short beep (high for success, low for error). A mute toggle is remembered in the browser. |
| FR-97 | Scan detection | A scan is a sequence of at least 4 characters, each at most 50 ms after the previous one, ending with Enter. A pause longer than 100 ms starts a new sequence. Modifier shortcuts (Ctrl/Alt/Meta) are ignored. |
| FR-98 | Product form | The form has a *Barcode* field and a *Generate* button that fills a valid internal EAN-13 (prefix `200`, the range reserved for in-store use). |
| FR-99 | Export and demo data | The products CSV includes a `barcode` column right after `sku`. Demo data has a barcode for every product so scanning can be tried right away. |

### Store settings and receipt printing (v1.5)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-110 | Store settings | `GET /api/settings` (any signed-in user) and `PUT /api/settings` (admin) manage: `name` (required, max 60), `address` (max 200, line breaks allowed), `phone` (max 30), `taxId` (max 30), `footer` (max 120). Values are trimmed and line endings normalized to `\n`. Violations -> 400. Before anything is saved, the defaults are name `My Store` and empty fields. |
| FR-111 | Printable receipt | Header: store name, address, phone, tax id. Body: receipt number, date, cashier, one entry per line (name, `qty x unit price`, line net amount), then subtotal, discount (if any), tax, **total**, payment method, amount paid and change (cash). Then the **tax breakdown by rate** (rate, taxable base, tax), and the footer message. |
| FR-112 | Print action | Every signed-in user can print any receipt from the receipt dialog (*Print*). Only the receipt is printed: the application chrome, sidebar and dialogs never appear on paper. |
| FR-113 | Paper size | `58 mm`, `80 mm` (default) or `A4`, chosen per browser/device (each workstation has its own printer) and remembered. Content never overflows the paper width; long names wrap. |
| FR-114 | Auto-print | An optional per-device switch prints the receipt automatically right after a checkout. Off by default. It never prints when opening a past receipt. |
| FR-115 | Refund slip | Each refund of a sale can be printed as a refund slip: heading `REFUND`, refund number, original sale number, date, user, refunded lines, subtotal, tax, total refunded and the method the money goes back through. |
| FR-116 | Numbers agree | The printed lines, tax breakdown and totals are the stored values: the tax breakdown adds up to the sale's tax and the base plus tax to its total, to the cent. |
| FR-117 | Safe text | Store settings, product names and reasons are printed as plain text, never interpreted as HTML. |
| FR-118 | Settings page | Admins edit the store information in *Settings* and can *Print a test receipt* with sample data to check the layout and the printer. |
| FR-119 | No side effects | Printing changes no data and needs no extra server call besides loading the store settings. |

### Reports
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-30 | KPIs | Revenue, number of sales, average ticket, tax collected, discounts for the last N days (default 7). |
| FR-31 | Daily series | One entry per day, zero-filled. |
| FR-32 | Top products | Top 5 by units sold. |
| FR-33 | Low stock | Active products with stock <= 10. |

### Reports by date range (v1.3)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-70 | Range parameters | `GET /api/reports/summary` accepts `from` and `to` (`YYYY-MM-DD`, inclusive). They must be given together. `days=N` (last N days, today included) still works. If `from`/`to` are present they take precedence over `days`. With no parameters the report covers the last 7 days. |
| FR-71 | Limits | `from` must not be after `to`; the range is at most 366 days; invalid dates, a single bound or a longer range -> 400 with a clear message. Future dates are allowed (they simply have no sales). |
| FR-72 | Effective range in the response | The response includes `from`, `to` and `days` (the range actually used), so clients never have to guess. |
| FR-73 | Same rules as before | Sales count by sale date and refunds by refund date; every KPI is net of refunds. The daily series has exactly one entry per day of the range, zero-filled. |
| FR-74 | Consistency | For any range, the sum of the daily revenue (and tax, and sales count) equals the report's revenue (tax, sales count). |
| FR-75 | Presets and custom range (UI) | The dashboard offers *Today*, *Last 7 days*, *Last 30 days*, *This month*, *Last month*, *Year to date* and a custom From/To with *Apply*. The default is *Last 7 days*. |
| FR-76 | Shareable URL | The selected range lives in the URL (`/?from=...&to=...`): reload, back button and links keep it. Invalid or incomplete URL parameters fall back to the default range. |
| FR-77 | Readable chart | Up to 31 days: one bar per day. 32-120 days: one bar per week (Monday start). More than 120 days: one bar per month. Hovering a bar shows its exact period and values. Negative days (refunds larger than sales) are drawn as a minimal red bar and never break the layout. |
| FR-78 | Range-aware labels | KPI titles and the page header show the selected range. *Low stock* always shows the current stock and says so. |
| FR-79 | Export what you see | The dashboard has *Export sales* and *Export refunds* buttons that download the CSV of the selected range (same rules as FR-61..FR-63). |
| FR-80 | Calendar days | Days are calendar days of the server's local time zone, the same ones stored in `created_at`; this is documented. |

### Comparison with the previous period (v1.6)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-130 | Compare parameter | `GET /api/reports/summary?compare=previous` (combinable with `days` or `from`/`to`) adds a `previous` object to the response. Any other value of `compare` -> 400. Without the parameter the response has no `previous` (`null`). |
| FR-131 | Previous period | The period of the same length that ends the day before `from`: for `2026-03-08..2026-03-14` (7 days) it is `2026-03-01..2026-03-07`. `previous` reports its own effective `from`, `to` and `days`. The previous period is not limited to 366 days back and may be entirely before the first sale. |
| FR-132 | Same rules | `previous` holds `revenue`, `subtotal`, `tax`, `discount`, `refunded`, `refundCount`, `salesCount`, `avgTicket` and the zero-filled `daily` series, calculated exactly like the main period (net of refunds, sales by sale date, refunds by refund date). Comparing the same dates with a different pivot never changes the main period's figures. |
| FR-133 | Change calculation | The change of a KPI is `(current - previous) / |previous|` as a percentage rounded to one decimal (half away from zero), computed in the client by a pure function. Previous = 0 and current = 0 -> *no change*; previous = 0 and current <> 0 -> *new* (no percentage, never infinity or NaN). |
| FR-134 | Direction is meaningful | More revenue, sales, average ticket and tax is good (green); more refunds is bad (red). A change of 0 is neutral (grey). Colour is never the only signal: the arrow and the sign are always shown (a screen reader hears "up 12.5 %"). |
| FR-135 | Dashboard UI | A *Compare with previous period* switch (off by default, kept in the URL as `compare=previous`) shows, under each KPI, the arrow, the percentage and the previous value, and the period compared against ("vs Mar 1 - Mar 7"). |
| FR-136 | Chart overlay | With the comparison on, the chart shows the previous period as a thin outline marker per bucket (day, week or month aligned by position), with the previous value in the tooltip. |
| FR-137 | Robust | Changing the range or the switch while a request is running never shows stale data; an invalid `compare` in the URL is ignored. |

### Comparison with the same period last year (v1.7)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-140 | Compare parameter | `compare=year` is accepted besides `previous` (FR-130); `previous` in the response is then the same calendar dates one year earlier. The values of `compare` are exactly `previous` and `year`; anything else -> 400. |
| FR-141 | Date rule | Both bounds move back one year, keeping month and day. A 29 February moves to 28 February of a non-leap year (`2024-02-29` -> `2023-02-28`); `2024-02-01..2024-03-01` compares with `2023-02-01..2023-03-01`. The previous period may therefore have one day more or less (`days` reports its real length) and keeps its own zero-filled `daily` series. |
| FR-142 | Same rules | Figures follow FR-132. A year with no data compares as *new* / *no change* (FR-133), never an error. |
| FR-143 | Dashboard UI | The *Compare* control is a selector: *No comparison* (default), *Previous period*, *Same period last year*. The choice lives in the URL (`compare=previous` or `compare=year`), the header and chart legend name the compared dates, and invalid values are ignored. |

### Mandatory password change (v1.7)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| FR-150 | Flag | Every user has `mustChangePassword`. It is set when the initial admin is created from the environment or with a generated password, when an admin creates a user (unless they untick *Require a password change at first sign-in*) and every time an admin sets a new password for a user. Demo users (`PUKIO_SEED=true`) and users that existed before v1.7 do not have it. |
| FR-151 | Restricted session | While the flag is set the user can sign in, read `GET /api/auth/me`, change the password and sign out. Every other API call -> 403 with the message `you must change your password first`. The restriction is enforced by the server, not only hidden by the UI. |
| FR-152 | Changing it | `POST /api/auth/password` clears the flag. The new password must differ from the current one (400 otherwise) and meet the length rules. Other sessions of the user end, as before. |
| FR-153 | Visible state | `GET /api/auth/me` and the login response include `mustChangePassword`; the users list includes it too, and admins see *Must change password* in the status column until the user has done so. |
| FR-154 | UI | After login a user with the flag only sees a full-page *Choose a new password* form (current, new, confirm; no navigation, no close button) and *Log out*. After saving they enter the application normally. |
| FR-155 | Not a lockout | The flag never blocks the last admin: they can always change their own password. Admin resets leave the admin's own password alone. |
| FR-156 | Secrets | The generated initial password is still logged once; the log now says it must be changed at the first sign-in. |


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
| UI-01 | Dashboard | Range selector (presets and custom), KPI cards, revenue chart, top products, low-stock alerts, export buttons. |
| UI-02 | Point of Sale | Product grid with search and category filter, cart, discount, payment selector, totals, charge button, receipt dialog. |
| UI-03 | Products | Table with search, create/edit dialog, deactivate action. |
| UI-04 | Sales | History table with status; click a row to see the receipt, its refunds and (admin) the Refund action. |
| UI-05 | Login | Username and password form; shows a generic error; redirects to the app. |
| UI-06 | Users (admin) | Table of users, create/edit dialog, role, active flag, password reset. |
| UI-07 | Refund dialog (admin) | Per-item quantity selectors limited to refundable units, reason, restock checkbox, live refund total preview from the server rules. |
| UI-08 | Session | Sidebar shows the current user and role, a change-password action and Log out. Navigation hides what the role cannot use; a 401 returns to the login screen. |
| UI-09 | Export (admin) | Products page: *Export CSV*. Sales page: From/To date inputs plus *Export sales* and *Export refunds*. Errors are shown; the file downloads without leaving the page. |
| UI-10 | Barcode scan (POS) | *Scan barcode* field with a status line and a mute button; product tiles and the Products table show the barcode; the product form has the barcode field and *Generate*. |
| UI-11 | Printing | Receipt dialog: *Print*, *Print refund slip* per refund, paper size selector and *Print automatically after each sale*. *Settings* page (admin): store information and *Print test receipt*. |
| UI-12 | Comparison | Dashboard: *Compare with previous period* switch; each KPI shows arrow, percentage and previous value; the chart shows the previous period as outline markers. |
| UI-13 | First sign-in | Full-page forced password change; the Users form has *Require a password change at first sign-in* (on by default). |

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

### 6.3 CSV
A product named `=HYPERLINK("http://x")` is exported as `'=HYPERLINK(""http://x"")` (prefixed and
quote-escaped). A name `Salt, fine` is exported quoted: `"Salt, fine"`. Money `1062` cents is
exported as `10.62`; a rate of `1800` as `18.00`.

### 6.4 Barcodes
- `5901234123457` is a valid EAN-13 (check digit 7); `5901234123458` is rejected.
- UPC-A `036000291452` and EAN-13 `0036000291452` are the same GTIN: scanning either finds a
  product saved with either.
- Internal codes: `200000000001` + check digit 5 => `2000000000015`; generated codes always start with `200`.
- A fast `5901234123457` + Enter is a scan; the same digits typed with 300 ms between keys are not.

### 6.5 Printed receipt (80 mm)
```
        Pukio Demo Store
        123 Market Street
        Tel 555-0100  |  Tax ID TAX-0000000
--------------------------------
Receipt S-20261217-00084
Dec 17, 2026 8:09 PM   Cashier: Demo Admin
--------------------------------
Cappuccino
  2 x $3.20                $5.76
Butter Croissant
  1 x $2.75                $2.47
--------------------------------
Subtotal                  $14.08
Discount                  -$1.57
Tax                        $1.48
TOTAL                     $15.56
Card                      $15.56
--------------------------------
Tax 18%   base $9.68   tax $1.48
--------------------------------
    Thank you for your purchase!
```
Lines show the net amount after the discount, so the lines add up to the subtotal.
The thermal printer driver controls the roll length: Pukio only sets the width and zero margins.
