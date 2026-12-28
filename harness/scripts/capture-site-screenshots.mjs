import { chromium } from "playwright";
import { mkdir } from "fs/promises";

const BASE = "http://127.0.0.1:8765/";
const OUT = "/opt/cursor/artifacts";
const views = [
  { name: "overview", view: "overview" },
  { name: "trends", view: "trends" },
  { name: "matrix", view: "matrix" },
  { name: "tradeoffs", view: "tradeoffs" },
];

await mkdir(OUT, { recursive: true });
const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
const errors = [];
page.on("pageerror", (e) => errors.push(String(e)));
page.on("console", (msg) => {
  if (msg.type() === "error") errors.push(msg.text());
});

await page.goto(BASE, { waitUntil: "networkidle" });
await page.waitForSelector("#main .panel", { timeout: 15000 });

for (const { name, view } of views) {
  await page.click(`button.nav-btn[data-view="${view}"]`);
  await page.waitForTimeout(800);
  await page.screenshot({
    path: `${OUT}/${name}.png`,
    fullPage: false,
  });
}

await browser.close();
if (errors.length) {
  console.error("Console/page errors:", errors);
  process.exit(1);
}
console.log("OK", views.map((v) => `${OUT}/${v.name}.png`).join(" "));