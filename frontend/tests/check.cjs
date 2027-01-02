const { chromium } = require("playwright-core");
const assert = require("node:assert/strict");
const url = process.env.SITE || "http://frontend:8080";
(async () => {
  const browser = await chromium.launch({
    executablePath: "/usr/bin/chromium",
    args: ["--no-sandbox", "--disable-dev-shm-usage"],
  });
  try {
    for (const width of process.env.SITE
      ? [1145]
      : [1145, 390, 768, 320, 1600]) {
      const page = await browser.newPage({
        viewport: { width, height: width === 1145 ? 1374 : 880 },
        reducedMotion: width === 390 ? "reduce" : "no-preference",
      });
      const errors = [];
      page.on("pageerror", (error) => errors.push(error.message));
      await page.goto(url, { waitUntil: "networkidle" });
      if (await page.getByText("Visit Site", { exact: true }).count()) {
        await page.getByText("Visit Site", { exact: true }).first().click();
        await page.waitForLoadState("networkidle");
      }
      await page.evaluate(() => document.fonts.ready);
      await page.waitForTimeout(950);
      if (process.env.CAPTURE)
        await page.screenshot({ path: "/out/site-" + width + ".png" });
      assert.equal(
        await page.evaluate(() => document.documentElement.scrollWidth),
        width,
      );
      for (const button of [".lead .gold", "header .gold", "footer .gold"]) {
        await page.locator(button).click();
        assert.equal(await page.locator("dialog[open] .release").count(), 3);
        if (width === 1145 && button === ".lead .gold" && !process.env.SITE) {
          const download = page.waitForEvent("download");
          await page
            .locator("dialog[open] .release")
            .filter({ hasText: "Windows" })
            .click();
          const file = await download;
          assert.equal(file.suggestedFilename(), "LeGenZ-Windows.zip");
          assert.equal(await file.failure(), null);
        } else await page.keyboard.press("Escape");
      }
      if (width <= 740) await page.locator(".menu").click();
      await page.locator("nav a[href='#roles']").click();
      await page.waitForTimeout(750);
      for (const role of [
        "Duelist",
        "Strategist",
        "Guardian",
        "Tactician",
        "Scholar",
      ]) {
        await page.getByRole("button", { name: role, exact: true }).click();
        assert.equal(
          await page.locator(".focus h3").first().textContent(),
          role,
        );
      }
      if (process.env.CAPTURE && width === 1145) {
        await page.waitForTimeout(850);
        await page.screenshot({ path: "/out/site-roles.png" });
      }
      assert.deepEqual(errors, []);
      console.log("PASS", width);
      await page.close();
    }
  } finally {
    await browser.close();
  }
})().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
