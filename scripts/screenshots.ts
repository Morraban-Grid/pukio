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
// A hardware scanner emulates a keyboard: the code is typed with no pause between keys, then Enter.
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const scan = async (page: any, code: string) => {
  await page.keyboard.type(code);
  await page.keyboard.press("Enter");
};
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
const cashierProducts = await cashier.evaluate(async () => (await fetch("/api/products")).json());
await scan(cashier, cashierProducts.find((p: { name: string }) => p.name === "Espresso").barcode);
await cashier.locator(".scan-status", { hasText: "Added Espresso (×1)" }).waitFor();
await cashier.getByRole("button", { name: "Clear" }).click();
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
assert.equal(await cashier.getByRole("button", { name: "Print", exact: true }).count(), 1, "cashiers can print receipts");
assert.equal(await cashier.getByRole("link", { name: "Settings" }).count(), 0, "settings are admin only");
assert.equal(await cashier.evaluate(async () => (await fetch("/api/settings")).status), 200, "any user can read the store info");
assert.equal(await cashier.evaluate(async () => (await fetch("/api/settings", { method: "PUT", headers: { "Content-Type": "application/json" }, body: "{\"name\":\"x\"}" })).status), 403);
assert.equal(await cashier.getByRole("button", { name: "Export sales" }).count(), 0, "cashiers cannot export");
await cashier.keyboard.press("Escape");
await cashier.getByRole("button", { name: "Log out" }).click();
await cashier.getByRole("button", { name: "Sign in" }).waitFor();
assert.equal(await cashier.evaluate(async () => (await fetch("/api/auth/me")).status), 401, "logout ends the session");
await cashier.close();

// ---------------------------------------------------------------- admin
const page = await newPage();
const shot = shotOf(page);
const shot_of = (p: unknown, name: string) => shotOf(p)(name);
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

// Comparison with the previous period
assert.equal(await page.getByTestId("delta").count(), 0, "no comparison by default");
assert.equal(await page.getByLabel("Compare with").inputValue(), "none");
await page.getByLabel("Compare with").selectOption("previous");
await page.waitForFunction(() => document.querySelectorAll("[data-testid=delta]").length === 5);
assert.ok(page.url().includes("compare=previous"), "the switch lives in the URL");
assert.equal(await page.getByTestId("prev-marker").count(), 7, "one marker per day");
const week = await page.evaluate(async () => (await fetch("/api/reports/summary?compare=previous")).json());
assert.ok((await page.getByTestId("range-label").textContent())?.includes("vs"), "the header names the compared period");
const money = (c: number) => `$${(c / 100).toLocaleString("en-US", { minimumFractionDigits: 2 })}`;
const pctText = (cur: number, was: number) => {
  const v = Math.round(Math.abs((cur - was) / Math.abs(was)) * 1000) / 10;
  return `${cur >= was ? "+" : "−"}${v.toFixed(1)}%`;
};
const revenueCard = (await page.locator(".kpi").first().textContent()) ?? "";
assert.ok(week.previous.revenue > 0, "the demo data has sales in the previous week");
assert.ok(revenueCard.includes(pctText(week.revenue, week.previous.revenue)), `revenue change ${pctText(week.revenue, week.previous.revenue)} in "${revenueCard}"`);
assert.ok(revenueCard.includes(`vs ${money(week.previous.revenue)}`), "shows the previous value");
const separate = await page.evaluate(async ([f, t]) => (await fetch(`/api/reports/summary?from=${f}&to=${t}`)).json(), [week.previous.from, week.previous.to]);
assert.equal(week.previous.revenue, separate.revenue, "previous equals a separate request for those dates");
await shot("dashboard-compare");
// the switch survives presets and reloads, and turns off cleanly
await page.getByRole("button", { name: "Last 30 days" }).click();
await page.waitForFunction(() => document.querySelectorAll("[data-testid=prev-marker]").length === 30 && document.querySelectorAll(".bar-col").length === 30);
assert.ok(page.url().includes("compare=previous"));
await page.reload();
await page.waitForSelector("[data-testid=delta]");
assert.equal(await page.getByLabel("Compare with").inputValue(), "previous");
await page.getByLabel("Compare with").selectOption("none");
await page.waitForFunction(() => document.querySelectorAll("[data-testid=delta]").length === 0);
assert.ok(!page.url().includes("compare"));
// nothing sold in either period: no change, never NaN or Infinity
await page.goto(`${base}/?from=2020-01-08&to=2020-01-14&compare=previous`);
await page.waitForFunction(() => document.querySelectorAll("[data-testid=delta]").length === 5);
assert.ok((await page.locator(".kpis").first().textContent())?.includes("no change"));
assert.doesNotMatch((await page.locator(".kpis").first().textContent()) ?? "", /NaN|Infinity/);
// invalid values in the URL are ignored
await page.goto(`${base}/?compare=bogus`);
await waitBars(7);
assert.equal(await page.getByLabel("Compare with").inputValue(), "none");
assert.equal(await page.getByTestId("delta").count(), 0);

// same period last year: the same dates one year earlier (the demo data has no sales then)
await page.goto(`${base}/?compare=year`);
await page.waitForFunction(() => document.querySelectorAll("[data-testid=delta]").length === 5);
assert.equal(await page.getByLabel("Compare with").inputValue(), "year");
const yoy = await page.evaluate(async () => (await fetch("/api/reports/summary?compare=year")).json());
const yearAgo = (iso: string) => `${Number(iso.slice(0, 4)) - 1}${iso.slice(4)}`;
assert.equal(yoy.previous.from, yearAgo(yoy.from));
assert.equal(yoy.previous.to, yearAgo(yoy.to));
assert.equal(yoy.previous.salesCount, 0);
assert.ok((await page.locator(".kpi").first().textContent())?.includes("new"), "no sales a year ago reads as new, not infinity");
assert.ok((await page.locator(".chart-legend").textContent())?.includes("Same period last year"));
assert.ok(page.url().includes("compare=year"));
await page.getByRole("button", { name: "Last 30 days" }).click();
await page.waitForFunction(() => document.querySelectorAll("[data-testid=prev-marker]").length === 30);
assert.ok(page.url().includes("compare=year"), "presets keep the comparison");
await shot("dashboard-compare-year");
await page.goto(`${base}/?compare=bogus`);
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

// Barcode scanner
await page.reload(); // a fresh POS focuses the scan field
await page.waitForSelector(".tile");
assert.equal(await page.evaluate(() => document.activeElement?.getAttribute("aria-label")), "Scan barcode");
const catalog = await page.evaluate(async () => (await fetch("/api/products")).json());
const codeOf = (name: string): string => catalog.find((p: { name: string }) => p.name === name).barcode;
const [capCode, granolaCode] = [codeOf("Cappuccino"), codeOf("Granola Bar")];
assert.match(capCode, /^200\d{10}$/, "demo products have valid EAN-13 barcodes");
const scanMsg = (text: string) => page.locator(".scan-status", { hasText: text }).waitFor();
const qtyOf = async (name: string) => Number(await page.locator(".cart-lines li", { hasText: name }).locator(".qty span").textContent());

await scan(page, capCode); // scan field focused
await scanMsg("Added Cappuccino (×1)");
await page.getByRole("button", { name: /Espresso/ }).click(); // the focus is now on a product tile
await scan(page, capCode); // global capture; its Enter must NOT click the focused tile
await scanMsg("Added Cappuccino (×2)");
assert.equal(await qtyOf("Cappuccino"), 2);
assert.equal(await qtyOf("Espresso"), 1, "the scanner's Enter does not press the focused button");

// a person typing is not a scan
const searchBox = page.getByPlaceholder("Search by name, SKU or barcode…");
await searchBox.click();
await searchBox.pressSequentially(capCode, { delay: 90 });
await page.keyboard.press("Enter");
assert.equal(await qtyOf("Cappuccino"), 2, "typing in another field never adds to the cart");
assert.equal(await page.locator(".tile").count(), 1, "the typed barcode filters the products");
await searchBox.fill("");

// unknown code, and manual entry in the scan field at human speed
await page.getByLabel("Scan barcode").fill("9999999999999");
await page.keyboard.press("Enter");
await scanMsg("Unknown barcode 9999999999999");
await page.getByLabel("Scan barcode").pressSequentially(granolaCode, { delay: 80 });
await page.keyboard.press("Enter");
await scanMsg("Added Granola Bar (×1)");

// stock limit: Granola Bar has 5 units
for (let i = 2; i <= 5; i++) {
  await scan(page, granolaCode);
  await scanMsg(`Added Granola Bar (×${i})`);
}
await scan(page, granolaCode);
await scanMsg("Only 5 in stock for Granola Bar");
assert.equal(await qtyOf("Granola Bar"), 5, "the cart never exceeds the stock");
await shot("pos-scan");

// mute toggle is remembered
await page.getByRole("button", { name: /Sound on/ }).click();
await page.reload();
await page.getByRole("button", { name: /Muted/ }).waitFor();
await page.getByRole("button", { name: /Muted/ }).click();
await page.getByRole("button", { name: /Sound on/ }).waitFor();
await page.getByRole("button", { name: "Clear" }).click().catch(() => undefined);

// Products: create through the form, then see it in the list
await page.getByRole("link", { name: "Products" }).click();
await page.waitForSelector("table.data");
await page.getByRole("button", { name: "+ New product" }).click();
await page.getByLabel("SKU").fill("tst-001");
await page.getByLabel("Name").fill("Test Matcha Latte");
await page.getByLabel("Category").fill("Beverages");
await page.getByLabel("Price").fill("4.20");
await page.getByLabel("Stock").fill("25");
await page.getByRole("button", { name: "Generate" }).click();
const generated = await page.getByLabel("Barcode (optional)").inputValue();
assert.match(generated, /^200\d{10}$/, "Generate fills an in-store EAN-13");
await shot("product-form");
await page.getByRole("button", { name: "Save" }).click();
await page.getByText("Test Matcha Latte").waitFor();
// the new barcode is shown and searchable
assert.ok((await page.locator("table.data tbody tr", { hasText: "Test Matcha Latte" }).textContent())?.includes(generated));
// a second product cannot reuse it, and a wrong check digit is rejected
await page.getByRole("button", { name: "+ New product" }).click();
await page.getByLabel("SKU").fill("tst-002");
await page.getByLabel("Name").fill("Barcode Clash");
await page.getByLabel("Price").fill("1");
await page.getByLabel("Barcode (optional)").fill(generated);
await page.getByRole("button", { name: "Save" }).click();
assert.match((await page.getByRole("alert").textContent()) ?? "", /already used/);
await page.getByLabel("Barcode (optional)").fill("5901234123458");
await page.getByRole("button", { name: "Save" }).click();
assert.match((await page.getByRole("alert").textContent()) ?? "", /check digit/);
await page.getByLabel("Barcode (optional)").press("Enter"); // a scanner's Enter must not submit the form
assert.ok(await page.getByRole("alert").isVisible());
await page.keyboard.press("Escape");
await page.getByPlaceholder("Search by name, SKU or barcode…").fill("matcha");
await page.waitForFunction(() => document.querySelectorAll("table.data tbody tr").length === 1);
page.once("dialog", (d: { accept: () => Promise<void> }) => d.accept());
await page.getByRole("button", { name: "Deactivate" }).click();
await page.waitForFunction(() => document.querySelectorAll("table.data tbody tr").length === 0);
await page.getByPlaceholder("Search by name, SKU or barcode…").fill("");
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

// ---------------------------------------------------------------- printing
// window.print() is replaced by a recorder of what the print area contains at that moment.
const stubPrint = () => page.evaluate(() => {
  const w = window as unknown as { __prints: string[] };
  w.__prints = [];
  window.print = () => { w.__prints.push(document.getElementById("print-root")?.textContent ?? ""); };
});
const prints = (): Promise<string[]> => page.evaluate(() => (window as unknown as { __prints: string[] }).__prints);
await stubPrint();

await page.getByRole("link", { name: "Sales" }).click();
await page.waitForSelector("tr.clickable");
await page.locator("tr.clickable").first().click(); // the partially refunded sale
await page.waitForSelector(".receipt");
const dialogTotal = (await page.locator(".receipt .grand dd").textContent()) ?? "";
await page.getByRole("button", { name: "Print", exact: true }).click();
let printed = await prints();
assert.equal(printed.length, 1);
for (const text of ["Pukio Demo Store", "123 Market Street", "Tel 555-0100", "Receipt S-", "Cashier: Demo Admin", "Cappuccino", "TOTAL", "Tax 18%", "Thank you for your purchase!"])
  assert.ok(printed[0].includes(text), `printed receipt has "${text}"`);
assert.ok(printed[0].includes(dialogTotal), "the printed total is the stored total");
assert.ok(!printed[0].includes("Refund…") && !printed[0].includes("Dashboard"), "no application chrome is printed");

// paper size and the refund slip
await page.getByLabel("Paper").selectOption("58mm");
await page.getByRole("button", { name: "Print slip" }).click();
printed = await prints();
assert.equal(printed.length, 2);
for (const text of ["REFUND", "R-", "Customer changed their mind", "TOTAL REFUNDED", "Returned by"]) assert.ok(printed[1].includes(text), `refund slip has "${text}"`);
assert.equal(await page.locator("#print-root").getAttribute("data-paper"), "58mm");

// what the paper looks like: print media hides the app and shows only the receipt, within the paper width
const widths: Record<string, number> = { "58mm": 219, "80mm": 302 };
for (const paper of ["58mm", "80mm"]) {
  await page.getByLabel("Paper").selectOption(paper);
  await page.getByRole("button", { name: "Print", exact: true }).click();
  await page.setViewportSize({ width: widths[paper], height: 900 });
  await page.emulateMedia({ media: "print" });
  assert.equal(await page.locator("#root").isVisible(), false, "the application is hidden when printing");
  assert.equal(await page.locator("#print-root").isVisible(), true);
  const overflow = await page.evaluate(() => {
    const box = document.querySelector(".printable")!.getBoundingClientRect();
    const out = [...document.querySelectorAll(".printable *")].filter((e) => e.getBoundingClientRect().right > box.right + 0.5).length;
    return { out, wider: box.width > window.innerWidth + 0.5, scroll: document.documentElement.scrollWidth > window.innerWidth + 1 };
  });
  assert.deepEqual(overflow, { out: 0, wider: false, scroll: false }, `${paper}: nothing overflows the paper width`);
  if (paper === "80mm") await page.locator(".printable").screenshot({ path: `${out}print-receipt.png` });
  const pdf: Buffer = await page.pdf({ width: paper, height: "2000mm", margin: { top: "0", bottom: "0", left: "0", right: "0" } });
  const pages = (pdf.toString("latin1").match(/\/Type\s*\/Page[^s]/g) ?? []).length;
  assert.equal(pages, 1, `${paper}: the receipt fits one page`);
  await page.emulateMedia({ media: "screen" });
  await page.setViewportSize({ width: 1440, height: 900 });
}
await page.getByLabel("Paper").selectOption("80mm");
await page.getByRole("button", { name: "Close", exact: true }).first().click();
await page.waitForSelector(".modal", { state: "detached" });

// auto-print: only right after a sale, and only when switched on
await page.getByRole("link", { name: "Point of Sale" }).click();
await page.waitForSelector(".tile");
await page.getByRole("button", { name: /Espresso/ }).click();
await page.getByRole("button", { name: /^Charge/ }).click();
await page.waitForSelector(".receipt");
assert.equal((await prints()).length, 4, "no auto-print while the option is off");
await page.getByLabel("Print automatically after each sale").check();
await page.getByRole("button", { name: "New sale" }).click();
await page.getByRole("button", { name: /Espresso/ }).click();
await page.getByRole("button", { name: /^Charge/ }).click();
await page.waitForSelector(".receipt");
printed = await prints();
assert.equal(printed.length, 5, "auto-print fires once per sale");
assert.ok(printed[4].includes("Espresso") && printed[4].includes("TOTAL"));
await page.getByLabel("Print automatically after each sale").uncheck();
await page.getByRole("button", { name: "New sale" }).click();
await page.getByRole("link", { name: "Sales" }).click();
await page.waitForSelector("tr.clickable");
await page.locator("tr.clickable").first().click();
await page.waitForSelector(".receipt");
assert.equal((await prints()).length, 5, "opening a past receipt never prints");
await page.keyboard.press("Escape");

// Settings: store information, plain-text safety, validation, test receipt
await page.getByRole("link", { name: "Settings" }).click();
await page.getByRole("heading", { name: "Settings" }).waitFor();
await page.getByLabel("Store name").fill("<b>Bold</b> & Co");
await page.getByLabel("Address").fill("1 Main St\nSuite <i>2</i>");
await page.getByRole("button", { name: "Save", exact: true }).click();
await page.getByRole("status").filter({ hasText: "Saved" }).waitFor();
await page.getByRole("button", { name: "Print test receipt" }).click();
printed = await prints();
assert.equal(printed.length, 6);
assert.ok(printed[5].includes("<b>Bold</b> & Co") && printed[5].includes("Suite <i>2</i>") && printed[5].includes("TEST-0001"));
assert.equal(await page.locator("#print-root b, #print-root i").count(), 0, "store text is never interpreted as HTML");
await page.getByLabel("Store name").fill("   ");
await page.getByRole("button", { name: "Save", exact: true }).click();
assert.match((await page.getByRole("alert").textContent()) ?? "", /store name is required/);
await page.getByLabel("Store name").fill("Pukio Demo Store");
await page.getByLabel("Address").fill("123 Market Street\nSpringfield");
await shot("settings");
await page.getByRole("button", { name: "Save", exact: true }).click();
await page.getByRole("status").filter({ hasText: "Saved" }).waitFor();
await page.reload();
await page.getByLabel("Store name").waitFor();
assert.equal(await page.getByLabel("Store name").inputValue(), "Pukio Demo Store", "settings persist");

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
assert.ok(file.text.startsWith("\uFEFFsku,barcode,name,category,price,tax_rate_percent,stock,active,created_at"));
assert.ok(file.text.includes(`BEV-002,${capCode},Cappuccino,Beverages,3.20,18.00,`), "barcode, money and rate are decimals");
assert.ok(file.text.includes("TST-001"), "inactive products are exported too");

// Users
await page.getByRole("link", { name: "Users" }).click();
await page.getByRole("heading", { name: "Users" }).waitFor();
await page.waitForSelector("table.data tbody tr");
await shot("users");
await page.getByRole("button", { name: "+ New user" }).click();
const tempUser = `temp.${Date.now() % 100000}`;
await page.getByLabel("Username").fill(tempUser);
await page.getByLabel("Display name").fill("Temporary Cashier");
await page.getByLabel(/^Password/).fill("temp-pass-1");
assert.equal(await page.getByLabel("Require a password change at first sign-in").isChecked(), true, "on by default");
await shot("user-form");
await page.getByRole("button", { name: "Save" }).click();
await page.getByText("Temporary Cashier").waitFor();
assert.ok((await page.locator("tr", { hasText: tempUser }).textContent())?.includes("must change password"), "admins see who still has a temporary password");

// First sign-in: the new user can only choose a new password
const fresh = await newPage();
await fresh.goto(base);
await signIn(fresh, tempUser, "temp-pass-1");
await fresh.getByRole("heading", { name: "Choose a new password" }).waitFor();
assert.equal(await fresh.getByRole("link").count(), 0, "no navigation while the password is temporary");
assert.equal(await fresh.evaluate(async () => (await fetch("/api/products")).status), 403, "the server enforces it too");
assert.equal(await fresh.evaluate(async () => (await fetch("/api/auth/me")).status), 200);
await fresh.getByLabel(/^Current/).fill("temp-pass-1");
await fresh.getByLabel(/^New password/).fill("temp-pass-1");
await fresh.getByLabel("Repeat new password").fill("temp-pass-1");
await fresh.getByRole("button", { name: "Save and continue" }).click();
assert.match((await fresh.getByRole("alert").textContent()) ?? "", /must be different/);
await fresh.getByLabel(/^New password/).fill("a-better-pass-1");
await fresh.getByLabel("Repeat new password").fill("something-else-1");
await fresh.getByRole("button", { name: "Save and continue" }).click();
assert.match((await fresh.getByRole("alert").textContent()) ?? "", /do not match/);
await fresh.getByLabel(/^Current/).fill("wrong-temp-pass");
await fresh.getByLabel("Repeat new password").fill("a-better-pass-1");
await fresh.getByRole("button", { name: "Save and continue" }).click();
await fresh.getByText("current password is incorrect").waitFor();
await shot_of(fresh, "force-password");
await fresh.getByLabel(/^Current/).fill("temp-pass-1");
await fresh.getByRole("button", { name: "Save and continue" }).click();
await fresh.waitForSelector(".tile"); // a cashier lands on the point of sale
assert.equal(await fresh.evaluate(async () => (await fetch("/api/products")).status), 200, "the restriction is lifted");
await fresh.getByRole("button", { name: "Log out" }).click();
await fresh.getByRole("button", { name: "Sign in" }).waitFor();
await signIn(fresh, tempUser, "a-better-pass-1");
await fresh.waitForSelector(".tile");
await fresh.close();
await page.reload();
await page.getByRole("heading", { name: "Users" }).waitFor();
await page.waitForSelector("table.data tbody tr");
assert.ok(!(await page.locator("tr", { hasText: tempUser }).textContent())?.includes("must change password"), "the mark disappears once they changed it");
// an admin cannot demote themselves
await page.locator("tr", { hasText: "(you)" }).getByRole("button", { name: "Edit" }).click();
assert.ok(await page.getByLabel("Role").isDisabled());
await page.keyboard.press("Escape");

await browser.close();
console.log("UI flows verified and screenshots written to", out);
