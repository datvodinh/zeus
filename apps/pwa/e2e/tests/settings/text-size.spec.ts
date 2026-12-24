import { expect, test } from "../../support/stack.ts";

test("Text size has five steps, applies live, survives a reload, and a right-click menu still opens at the pointer", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.emulateMedia({ reducedMotion: "reduce" });
  await app.goto(`${broker.url}/settings/appearance`);
  const slider = app.getByTestId("text-size");
  await expect(slider).toHaveAttribute("max", "4");
  await expect(slider).toHaveValue("1");
  const zoom = () => app.evaluate(() => document.documentElement.style.zoom);
  const sizeRow = app.getByTestId("text-size-row");
  const before = await sizeRow.evaluate((row: HTMLElement) => row.offsetHeight);

  await slider.fill("4");
  expect(await zoom()).toBe("1.47");
  expect((await sizeRow.boundingBox())?.height ?? 0).toBeCloseTo(before * 1.47, 0);
  await app.reload();
  await expect(app.getByTestId("text-size")).toHaveValue("4");
  expect(await zoom()).toBe("1.47");

  // Spike S2 in the app: a click and the glass menu land where the pointer is at a step other than the default (the
  // fourth, so the project's row still clears the account button in this window).
  await app.getByTestId("text-size").fill("3");
  expect(await zoom()).toBe("1.21");
  await app.goto(`${broker.url}/p/${p}`);
  // Measured in the page, as the spike did: boxes and the pointer are on the screen's scale.
  const rect = (sel: string) =>
    app.evaluate((s) => {
      const r = document.querySelector(s)?.getBoundingClientRect();
      return r ? { x: r.x, y: r.y, h: r.height } : null;
    }, sel);
  await expect(app.getByTestId("project-row")).toBeVisible();
  const row = await rect('[data-testid="project-row"]');
  const at = { x: (row?.x ?? 0) + 20, y: (row?.y ?? 0) + (row?.h ?? 0) / 2 };
  await app.mouse.click(at.x, at.y, { button: "right" });
  await expect(app.getByTestId("project-menu")).toBeVisible();
  const menu = await rect('[data-testid="project-menu"]');
  expect(Math.abs((menu?.x ?? -99) - at.x)).toBeLessThan(2);
  expect(Math.abs((menu?.y ?? -99) - at.y)).toBeLessThan(2);

  await app.keyboard.press("Escape");
  await app.goto(`${broker.url}/settings/appearance`);
  await app.getByTestId("text-size").fill("1");
  expect(await zoom()).toBe("");
});
