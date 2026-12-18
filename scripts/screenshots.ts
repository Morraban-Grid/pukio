// Drives the real UI with Chromium, asserts the main flows and writes docs/screenshots/*.png.
// Usage: BASE_URL=http://localhost:8080 node scripts/screenshots.ts (Node 22.18+ runs TypeScript natively)
import { createRequire } from "node:module";
import { mkdirSync } from "node:fs";
import assert from "node:assert/strict";

const require = createRequire(new URL("../frontend/package.json", import.meta.url));
const { chromium } = require("playwright");

const base = process.env.BASE_URL ?? "http://localhost:8080";
const out = new URL("../docs/screenshots/", import.meta.url).pathname;
mkdirSync(out, { recursive: true });

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1 });
const shot = (name: string) => page.screenshot({ path: `${out}${name}.png` });

// Dashboard
await page.goto(base);
await page.waitForSelector(".bar");
assert.equal(await page.locator(".kpi").count(), 4);
await shot("dashboard");

// Point of sale: build a cart, apply a discount, pay by card
await page.getByRole("link", { name: "Point of Sale" }).click();
await page.waitForSelector(".tile");
await page.getByRole("button", { name: /Cappuccino/ }).click();
await page.getByRole("button", { name: /Cappuccino/ }).click();
await page.getByRole("button", { name: /Butter Croissant/ }).click();
await page.getByRole("button", { name: /Sourdough Loaf/ }).click();
await page.getByLabel("Discount (%)").fill("10");
// Cappuccino 2x3.20 and Croissant 2.75 (18% tax), Sourdough 6.50 (0% tax), 10% off
// net = 5.76 + 2.48(2.475) + 5.85 ; the UI preview must match the backend response below.
const charge = await page.getByRole("button", { name: /^Charge/ }).textContent();
await shot("pos");

await page.getByRole("button", { name: /^Charge/ }).click();
await page.waitForSelector(".receipt");
const receiptTotal = await page.locator(".receipt .grand dd").textContent();
assert.equal(`Charge ${receiptTotal}`, charge, "client preview must equal the server total");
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
// Deactivate it again so repeated runs stay clean
page.once("dialog", (d: { accept: () => Promise<void> }) => d.accept());
await page.getByRole("button", { name: "Deactivate" }).click();
await page.waitForFunction(() => document.querySelectorAll("table.data tbody tr").length === 0);
await page.getByPlaceholder("Search by name or SKU…").fill("");
await page.waitForSelector("table.data tbody tr");
await shot("products");

// Sales history
await page.getByRole("link", { name: "Sales" }).click();
await page.waitForSelector("table.data tbody tr");
await shot("sales");
await page.locator("tr.clickable").first().click();
await page.waitForSelector(".receipt");
// Dialogs must be closable with the × button
await page.getByRole("button", { name: "Close", exact: true }).first().click();
await page.waitForSelector(".modal", { state: "detached" });
// ... and with the Escape key
await page.locator("tr.clickable").first().click();
await page.waitForSelector(".receipt");
await page.keyboard.press("Escape");
await page.waitForSelector(".modal", { state: "detached" });

await browser.close();
console.log("UI flows verified and screenshots written to", out);
