// Settings, Appearance: the look and your color apply at once, move nothing, stay in this browser and are on <html>
// before the first paint.
import type { Page } from "@playwright/test";
import { coordinator, worker } from "../support/scenarios.ts";
import { expect, test } from "../support/stack.ts";

const look = (app: Page) =>
  app.evaluate(() => {
    const d = document.documentElement;
    const s = getComputedStyle(d);
    return {
      theme: d.dataset.theme,
      accent: d.dataset.accent,
      page: getComputedStyle(document.body).backgroundColor,
      you: s.getPropertyValue("--you").trim(),
      mint: [
        s.getPropertyValue("--native-accent-mint-dark").trim(),
        s.getPropertyValue("--native-accent-mint-light").trim(),
      ],
      stored: [localStorage.getItem("appearance"), localStorage.getItem("accent")],
    };
  });

const boxes = (app: Page) =>
  app.evaluate(() =>
    ["appearance", "appearance-mode", "accent-default", "accent-sand", "settings"].map((id) => {
      const b = document.querySelector(`[data-testid="${id}"]`)?.getBoundingClientRect();
      return `${id} ${b?.x} ${b?.y} ${b?.width} ${b?.height}`;
    }),
  );

test("Appearance: System follows the machine, a choice applies at once, moves nothing and is kept in this browser", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await app.goto(`${broker.url}/settings/appearance`);
  await expect(app.getByTestId("appearance")).toBeVisible();
  await expect(app.getByTestId("appearance-mode")).toHaveAttribute("data-mode", "system");
  await expect(app.getByRole("radio", { name: "System" })).toBeChecked();
  await expect(app.getByRole("radio", { name: "Default" })).toBeChecked();
  const light = await look(app);
  expect(light.theme).toBe("light");
  await app.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await expect.poll(async () => (await look(app)).theme).toBe("dark");
  await expect.poll(async () => (await look(app)).page).not.toBe(light.page);

  const before = await boxes(app);
  await app.getByRole("radio", { name: "Light" }).click();
  await expect.poll(async () => (await look(app)).theme).toBe("light");
  expect(await boxes(app)).toEqual(before);
  await app.getByRole("radio", { name: "Mint" }).click();
  await expect(app.getByRole("radio", { name: "Mint" })).toBeChecked();
  const chosen = await look(app);
  expect(chosen.accent).toBe("mint");
  expect(chosen.you).toBe(chosen.mint[1]);
  expect(chosen.stored).toEqual(["light", "mint"]);
  expect(await boxes(app)).toEqual(before);

  // Nothing went to the broker: the account's settings know no look.
  const st = await broker.do<{ settings: Record<string, unknown> }>({ settingsGet: {} });
  expect(JSON.stringify(st.settings)).not.toMatch(/appearance|accent|mint/i);

  // After a reload the look is on <html> before the app's own script has run.
  await app.addInitScript(() => {
    document.addEventListener("readystatechange", () => {
      if (document.readyState !== "interactive") return;
      const d = document.documentElement;
      (window as unknown as { firstLook: string }).firstLook = `${d.dataset.theme} ${d.dataset.accent}`;
    });
  });
  await app.reload();
  await expect(app.getByTestId("appearance-mode")).toHaveAttribute("data-mode", "light");
  expect(await app.evaluate(() => (window as unknown as { firstLook: string }).firstLook)).toBe("light mint");
  await app.getByRole("radio", { name: "Dark" }).click();
  await expect.poll(async () => (await look(app)).theme).toBe("dark");
  const dark = await look(app);
  expect(dark.you).toBe(dark.mint[0]);
});

test("your messages, Send and the recommended answer carry your color, in dark and in light", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("which account for refunds?");
  await box.press("Enter");
  await expect(app.locator(".choice.main")).toBeVisible();
  const paint = () =>
    app.evaluate(() => {
      const probe = document.createElement("i");
      probe.style.background = "var(--you)";
      document.body.append(probe);
      const you = getComputedStyle(probe).backgroundColor;
      probe.remove();
      return {
        you,
        scheme: getComputedStyle(document.documentElement).colorScheme,
        painted: [".choice.main", ".me"].map((sel) => {
          const el = document.querySelector(sel);
          return el && getComputedStyle(el).backgroundColor;
        }),
      };
    });
  const seen = new Set<string>();
  for (const [mode, accent] of [
    ["dark", "default"],
    ["light", "default"],
    ["dark", "mint"],
    ["light", "mint"],
  ] as const) {
    await app.evaluate(
      (to) => {
        localStorage.setItem("appearance", to.mode);
        localStorage.setItem("accent", to.accent);
        dispatchEvent(new StorageEvent("storage", { key: "appearance" }));
      },
      { mode, accent },
    );
    await expect.poll(async () => (await look(app)).theme).toBe(mode);
    await expect.poll(async () => new Set((await paint()).painted).size).toBe(1);
    const now = await paint();
    expect(now.scheme).toBe(mode);
    expect(now.painted).toEqual([now.you, now.you]);
    seen.add(now.you);
  }
  expect(seen.size).toBe(4);
});
