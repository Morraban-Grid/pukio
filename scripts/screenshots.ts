// Drives the real UI with Chromium, asserts the main flows and writes docs/screenshots/*.png.
// Usage: BASE_URL=http://localhost:8080 node scripts/screenshots.ts (Node 22.18+ runs TypeScript natively)
// Requires a database started with PUKIO_SEED=true (demo users admin/admin123 and cashier/cashier123).
import { createRequire } from "node:module";
import { mkdirSync, readFileSync } from "node:fs";
import assert from "node:assert/strict";

const require = createRequire(new URL("../frontend/package.json", import.meta.url));
const { chromium } = require("playwright");

const base = process.env.BASE_URL ?? "http://localhost:8080";
const out = new URL("../docs/screenshots/", import.meta.url).pathname;
mkdirSync(out, { recursive: true });

const browser = await chromium.launch();
const newPage = async () => {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  return ctx.newPage();
};
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const shotOf = (page: any) => (name: string) => page.screenshot({ path: `${out}${name}.png` });
// eslint-disable-next-line @typescript-eslint/no-explicit-any
async function signIn(page: any, user: string, pass: string) {
  await page.getByLabel("Username").fill(user);
  await page.getByLabel("Password").fill(pass);
  await page.getByRole("button", { name: "Sign in" }).click();
}

// ---------------------------------------------------------------- login screen
const anon = await newPage();
await anon.goto(base);
await anon.getByRole("button", { name: "Sign in" }).waitFor();
await shotOf(anon)("login");
await signIn(anon, "admin", "wrong-password");
await anon.getByRole("alert").waitFor();
assert.match(await anon.getByRole("alert").textContent(), /invalid username or password/);
// protected data is not reachable without a session
const status = await anon.evaluate(async () => (await fetch("/api/products")).status);
assert.equal(status, 401);
await anon.close();

// ---------------------------------------------------------------- cashier
const cashier = await newPage();
await cashier.goto(base);
await signIn(cashier, "cashier", "cashier123");
await cashier.waitForSelector(".tile"); // cashiers land on the POS
assert.ok(cashier.url().endsWith("/pos"));
assert.equal(await cashier.getByRole("link", { name: "Dashboard" }).count(), 0, "cashier must not see the dashboard");
assert.equal(await cashier.getByRole("link", { name: "Users" }).count(), 0, "cashier must not see users");
await cashier.goto(`${base}/users`);
await cashier.waitForSelector(".tile");
assert.ok(cashier.url().endsWith("/pos"), "cashier is redirected away from /users");
await cashier.getByRole("link", { name: "Products" }).click();
await cashier.waitForSelector("table.data");
assert.equal(await cashier.getByRole("button", { name: "+ New product" }).count(), 0, "products are read-only for cashiers");
assert.equal(await cashier.getByRole("button", { name: "Edit" }).count(), 0);
assert.equal(await cashier.getByRole("button", { name: "Export CSV" }).count(), 0, "export is admin only");
assert.equal(await cashier.evaluate(async () => (await fetch("/api/export/sales.csv")).status), 403);
assert.equal(await cashier.evaluate(async () => (await fetch("/api/reports/summary")).status), 403);
await cashier.getByRole("link", { name: "Sales" }).click();
await cashier.waitForSelector("tr.clickable");
await cashier.locator("tr.clickable").first().click();
await cashier.waitForSelector(".receipt");
assert.equal(await cashier.getByRole("button", { name: "Refund…" }).count(), 0, "cashiers cannot refund");
assert.equal(await cashier.getByRole("button", { name: "Export sales" }).count(), 0, "cashiers cannot export");
await cashier.keyboard.press("Escape");
await cashier.getByRole("button", { name: "Log out" }).click();
await cashier.getByRole("button", { name: "Sign in" }).waitFor();
assert.equal(await cashier.evaluate(async () => (await fetch("/api/auth/me")).status), 401, "logout ends the session");
await cashier.close();

// ---------------------------------------------------------------- admin
const page = await newPage();
const shot = shotOf(page);
await page.goto(base);
await signIn(page, "admin", "admin123");

// Dashboard (net of refunds)
await page.waitForSelector(".bar");
assert.equal(await page.locator(".kpi").count(), 5);
assert.ok((await page.locator(".kpi").last().textContent())?.includes("Refunded"));
await shot("dashboard");

// Dashboard by date range
const bars = () => page.locator(".bar-col").count();
const waitBars = (n: number) => page.waitForFunction((x: number) => document.querySelectorAll(".bar-col").length === x, n);
const isoToday = new Date().toLocaleDateString("en-CA");
const daysAgo = (n: number) => new Date(Date.now() - n * 864e5).toLocaleDateString("en-CA");
assert.equal(await bars(), 7, "default range is the last 7 days");
assert.ok((await page.getByTestId("range-label").textContent())?.includes("7 days"));
assert.equal(await page.getByRole("button", { name: "Last 7 days" }).getAttribute("aria-pressed"), "true");

await page.getByRole("button", { name: "Today" }).click();
await waitBars(1);
assert.ok(page.url().includes(`from=${isoToday}`) && page.url().includes(`to=${isoToday}`), "range is kept in the URL");
assert.ok((await page.getByTestId("range-label").textContent())?.includes("1 day"));

await page.getByRole("button", { name: "Last 30 days" }).click();
await waitBars(30);
await shot("dashboard-range");
await page.reload();
await waitBars(30); // the URL survives a reload
assert.equal(await page.getByRole("button", { name: "Last 30 days" }).getAttribute("aria-pressed"), "true");

const dayOfYear = Math.floor((Date.now() - new Date(new Date().getFullYear(), 0, 0).getTime()) / 864e5);
await page.getByRole("button", { name: "Year to date" }).click();
if (dayOfYear > 120) {
  await waitBars(new Date().getMonth() + 1); // grouped by month
  await page.getByRole("heading", { name: "Revenue by month" }).waitFor();
}

// custom range, validation and the back button
await page.getByLabel("From").fill(daysAgo(4));
await page.getByLabel("To").fill(daysAgo(2));
await page.getByRole("button", { name: "Apply" }).click();
await waitBars(3);
const customUrl = page.url();
await page.getByLabel("From").fill(isoToday);
await page.getByLabel("To").fill(daysAgo(5));
await page.getByRole("button", { name: "Apply" }).click();
assert.match((await page.getByRole("alert").textContent()) ?? "", /must not be after/);
assert.equal(page.url(), customUrl, "an invalid range is not applied");
await page.getByLabel("From").fill("2020-01-01");
await page.getByLabel("To").fill(isoToday);
await page.getByRole("button", { name: "Apply" }).click();
assert.match((await page.getByRole("alert").textContent()) ?? "", /366/);
await page.goBack(); // back to the year-to-date entry in the history
await page.waitForFunction(() => document.querySelectorAll(".bar-col").length !== 3);
assert.notEqual(page.url(), customUrl);

// garbage in the URL falls back to the default range
await page.goto(`${base}/?from=garbage&to=2026-01-01`);
await waitBars(7);

// export exactly what the dashboard shows
await page.getByRole("button", { name: "Today" }).click();
await waitBars(1);
const [dl] = await Promise.all([page.waitForEvent("download"), page.getByRole("button", { name: "Export sales" }).click()]);
assert.equal(dl.suggestedFilename(), `pukio-sales-${isoToday}_${isoToday}.csv`);
await page.getByRole("button", { name: "Last 7 days" }).click();
await waitBars(7);

// Point of sale: build a cart, apply a discount, pay by card
await page.getByRole("link", { name: "Point of Sale" }).click();
await page.waitForSelector(".tile");
const stockText = await page.getByRole("button", { name: /Cappuccino/ }).textContent();
const stockBefore = Number(/(\d+) in stock/.exec(stockText ?? "")?.[1]);
await page.getByRole("button", { name: /Cappuccino/ }).click();
await page.getByRole("button", { name: /Cappuccino/ }).click();
await page.getByRole("button", { name: /Butter Croissant/ }).click();
await page.getByRole("button", { name: /Sourdough Loaf/ }).click();
await page.getByLabel("Discount (%)").fill("10");
const charge = await page.getByRole("button", { name: /^Charge/ }).textContent();
await shot("pos");
await page.getByRole("button", { name: /^Charge/ }).click();
await page.waitForSelector(".receipt");
const receiptTotal = await page.locator(".receipt .grand dd").textContent();
assert.equal(`Charge ${receiptTotal}`, charge, "client preview must equal the server total");
assert.ok((await page.locator(".receipt").textContent())?.includes("Demo Admin"), "the receipt shows the cashier");
await shot("receipt");
await page.getByRole("button", { name: "New sale" }).click();

// Cash payment requires enough money
await page.getByRole("button", { name: /Espresso/ }).click();
await page.getByRole("button", { name: "cash" }).click();
assert.ok(await page.getByRole("button", { name: /^Charge/ }).isDisabled(), "cash needs tendered amount");
await page.getByLabel("Cash tendered").fill("5");
assert.ok(await page.getByRole("button", { name: /^Charge/ }).isEnabled());
await page.getByRole("button", { name: "Clear" }).click();

// Products: create through the form, then see it in the list
await page.getByRole("link", { name: "Products" }).click();
await page.waitForSelector("table.data");
await page.getByRole("button", { name: "+ New product" }).click();
await page.getByLabel("SKU").fill("tst-001");
await page.getByLabel("Name").fill("Test Matcha Latte");
await page.getByLabel("Category").fill("Beverages");
await page.getByLabel("Price").fill("4.20");
await page.getByLabel("Stock").fill("25");
await shot("product-form");
await page.getByRole("button", { name: "Save" }).click();
await page.getByText("Test Matcha Latte").waitFor();
await page.getByPlaceholder("Search by name or SKU…").fill("matcha");
await page.waitForFunction(() => document.querySelectorAll("table.data tbody tr").length === 1);
page.once("dialog", (d: { accept: () => Promise<void> }) => d.accept());
await page.getByRole("button", { name: "Deactivate" }).click();
await page.waitForFunction(() => document.querySelectorAll("table.data tbody tr").length === 0);
await page.getByPlaceholder("Search by name or SKU…").fill("");
await page.waitForSelector("table.data tbody tr");
await shot("products");

// Sales history -> refund the sale we just made
await page.getByRole("link", { name: "Sales" }).click();
await page.waitForSelector("table.data tbody tr");
await shot("sales");
await page.locator("tr.clickable").first().click(); // newest sale
await page.waitForSelector(".receipt");
assert.ok((await page.locator(".receipt").textContent())?.includes("Completed"));
await page.getByRole("button", { name: "Refund…" }).click();
await page.getByRole("button", { name: "Increase Cappuccino" }).click();
await page.getByLabel("Reason (required)").fill("Customer changed their mind");
assert.ok(await page.getByRole("button", { name: /^Refund \$/ }).isEnabled());
await shot("refund");
// 2 x $3.20, 10% off, 18% tax: one unit refunds 2.88 + 0.52 = $3.40 (backend rounding rules)
assert.ok((await page.getByRole("button", { name: /^Refund \$/ }).textContent())?.includes("$3.40"));
await page.getByRole("button", { name: /^Refund \$/ }).click();
await page.getByText("Partially refunded").first().waitFor();
assert.ok((await page.locator(".receipt").textContent())?.includes("Customer changed their mind"));
await shot("sale-refunded");
await page.getByRole("button", { name: "Close", exact: true }).first().click();
await page.waitForSelector(".modal", { state: "detached" });

// The refunded unit went back to stock: sold 2, refunded 1
await page.getByRole("link", { name: "Point of Sale" }).click();
await page.waitForSelector(".tile");
const stockAfter = Number(/(\d+) in stock/.exec((await page.getByRole("button", { name: /Cappuccino/ }).textContent()) ?? "")?.[1]);
assert.equal(stockAfter, stockBefore - 1, "refund restocks the returned unit");

// Dialogs can be closed with the Escape key too
await page.getByRole("link", { name: "Sales" }).click();
await page.waitForSelector("tr.clickable");
await page.locator("tr.clickable").first().click();
await page.waitForSelector(".receipt");
await page.keyboard.press("Escape");
await page.waitForSelector(".modal", { state: "detached" });

// CSV export: real downloads, checked byte by byte
const download = async (click: () => Promise<void>) => {
  const [dl] = await Promise.all([page.waitForEvent("download"), click()]);
  return { name: dl.suggestedFilename() as string, text: readFileSync(await dl.path(), "utf8") as string };
};
await page.getByRole("link", { name: "Sales" }).click();
await page.getByRole("heading", { name: "Sales" }).waitFor();
let file = await download(() => page.getByRole("button", { name: "Export sales" }).click());
assert.equal(file.name, "pukio-sales.csv");
assert.ok(file.text.startsWith("\uFEFFsale_number,sale_date,cashier,payment,status,sku,product,quantity"), "BOM and header");
assert.ok(file.text.includes("partially_refunded") && file.text.includes("Cappuccino"), "exports the sale we refunded");
assert.ok(file.text.includes("\r\n"), "CRLF line endings");
assert.equal(file.text.trim().split("\r\n").length - 1 > 100, true, "one row per sale line");
await page.getByText("Downloaded pukio-sales.csv").waitFor();

const today = new Date().toLocaleDateString("en-CA"); // YYYY-MM-DD in local time
await page.getByLabel("From").fill(today);
await page.getByLabel("To").fill(today);
file = await download(() => page.getByRole("button", { name: "Export sales" }).click());
assert.equal(file.name, `pukio-sales-${today}_${today}.csv`);
assert.ok(file.text.includes("Cappuccino") && !file.text.includes("S-" + new Date(Date.now() - 3 * 864e5).toLocaleDateString("en-CA").replaceAll("-", "")), "range keeps only today");
file = await download(() => page.getByRole("button", { name: "Export refunds" }).click());
assert.ok(file.text.startsWith("\uFEFFrefund_number,refund_date,sale_number,user,method"), "refund header");
assert.ok(file.text.includes("Customer changed their mind"), "today's refund is exported");
await shot("export");
await page.getByLabel("From").fill("2026-12-31");
await page.getByLabel("To").fill("2026-01-01");
await page.getByRole("button", { name: "Export sales" }).click();
assert.match((await page.getByRole("alert").textContent()) ?? "", /'from' must not be after 'to'/);
await page.getByLabel("From").fill("");
await page.getByLabel("To").fill("");

await page.getByRole("link", { name: "Products" }).click();
await page.getByRole("heading", { name: "Products" }).waitFor();
file = await download(() => page.getByRole("button", { name: "Export CSV" }).click());
assert.equal(file.name, "pukio-products.csv");
assert.ok(file.text.startsWith("\uFEFFsku,name,category,price,tax_rate_percent,stock,active,created_at"));
assert.ok(file.text.includes("BEV-002,Cappuccino,Beverages,3.20,18.00,"), "money and rate are decimals");
assert.ok(file.text.includes("TST-001"), "inactive products are exported too");

// Users
await page.getByRole("link", { name: "Users" }).click();
await page.getByRole("heading", { name: "Users" }).waitFor();
await page.waitForSelector("table.data tbody tr");
await shot("users");
await page.getByRole("button", { name: "+ New user" }).click();
await page.getByLabel("Username").fill(`temp.${Date.now() % 100000}`);
await page.getByLabel("Display name").fill("Temporary Cashier");
await page.getByLabel(/^Password/).fill("temp-pass-1");
await shot("user-form");
await page.getByRole("button", { name: "Save" }).click();
await page.getByText("Temporary Cashier").waitFor();
// an admin cannot demote themselves
await page.locator("tr", { hasText: "(you)" }).getByRole("button", { name: "Edit" }).click();
assert.ok(await page.getByLabel("Role").isDisabled());
await page.keyboard.press("Escape");

await browser.close();
console.log("UI flows verified and screenshots written to", out);
