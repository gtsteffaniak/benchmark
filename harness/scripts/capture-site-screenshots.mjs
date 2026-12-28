import { chromium } from "playwright";
import { mkdir } from "fs/promises";

const BASE = "http://127.0.0.1:8765/";
const OUT = "/opt/cursor/artifacts";
const views = [
  { name: "overview", view: "overview", w: 1440, h: 900 },
  { name: "tables", view: "tables", w: 1440, h: 900 },
  { name: "graphs-all", view: "graphs", w: 1440, h: 900, setup: async (page) => {
    await page.evaluate(() => { location.hash = "view=graphs"; });
    await page.reload({ waitUntil: "networkidle" });
    await page.click('input[type="checkbox"]');
    await page.waitForTimeout(600);
  }},
  { name: "trends", view: "trends", w: 1440, h: 900 },
  { name: "matrix", view: "matrix", w: 1440, h: 900 },
  { name: "tradeoffs", view: "tradeoffs", w: 1440, h: 900 },
  { name: "overview-mobile", view: "overview", w: 390, h: 844 },
];

await mkdir(OUT, { recursive: true });
const browser = await chromium.launch();
const errors = [];

for (const spec of views) {
  const page = await browser.newPage({ viewport: { width: spec.w, height: spec.h } });
  page.on("pageerror", (e) => errors.push(String(e)));
  page.on("console", (msg) => { if (msg.type() === "error") errors.push(msg.text()); });
  await page.goto(BASE, { waitUntil: "networkidle" });
  if (spec.setup) await spec.setup(page);
  else {
    if (spec.view !== "overview") await page.click(`button.nav-btn[data-view="${spec.view}"]`);
    await page.waitForTimeout(700);
  }
  await page.screenshot({ path: `${OUT}/${spec.name}.png`, fullPage: false });
  await page.close();
}

await browser.close();
if (errors.length) {
  console.error("errors", errors);
  process.exit(1);
}
console.log("OK screenshots in", OUT);