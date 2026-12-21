// Settings > Appearance (design system 57): the mode and the accent apply at once, move nothing, stay on this device
// and are on <html> before the first paint. With SHOTS=<dir> it also saves pictures in dark and in light.
import { coordinator, worker } from "../support/scenarios.ts";
import { expect, test } from "../support/stack.ts";

const look = (app: import("@playwright/test").Page) =>
  app.evaluate(() => {
    const d = document.documentElement;
    const s = getComputedStyle(d);
    return {
      theme: d.dataset.theme,
      accent: d.dataset.accent,
      bg: getComputedStyle(document.body).backgroundColor,
      fill: s.getPropertyValue("--accent").trim(),
      mint: [
        s.getPropertyValue("--native-accent-mint-dark").trim(),
        s.getPropertyValue("--native-accent-mint-light").trim(),
      ],
      stored: [localStorage.getItem("appearance"), localStorage.getItem("accent")],
    };
  });

const boxes = async (app: import("@playwright/test").Page) => {
  const out: string[] = [];
  for (const id of ["appearance", "appearance-mode", "accent-default", "accent-sand", "settings"]) {
    const b = await app.getByTestId(id).boundingBox();
    out.push(`${id} ${JSON.stringify(b)}`);
  }
  return out;
};

test("Appearance: System follows the computer, a choice applies at once, moves nothing and is kept on this device", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.emulateMedia({ colorScheme: "light" });
  await app.goto(`${broker.url}/settings/appearance`);
  await expect(app.getByTestId("appearance")).toBeVisible();
  // System is the default: the page is light because the computer is.
  const mode = app.getByTestId("appearance-mode");
  await expect(mode).toHaveAttribute("data-mode", "system");
  await expect(mode.getByRole("tab", { name: "System" })).toHaveAttribute("aria-selected", "true");
  await expect(app.getByTestId("accent-default")).toHaveAttribute("aria-checked", "true");
  expect((await look(app)).theme).toBe("light");
  expect((await look(app)).bg).toBe("rgb(255, 255, 255)");
  await app.emulateMedia({ colorScheme: "dark" });
  await expect.poll(async () => (await look(app)).theme).toBe("dark");
  expect((await look(app)).bg).toBe("rgb(22, 22, 24)");

  const before = await boxes(app);
  await mode.getByRole("tab", { name: "Light" }).click();
  await expect.poll(async () => (await look(app)).theme).toBe("light");
  expect(await boxes(app)).toEqual(before);
  await app.getByTestId("accent-mint").click();
  await expect(app.getByTestId("accent-mint")).toHaveAttribute("aria-checked", "true");
  const chosen = await look(app);
  expect(chosen.accent).toBe("mint");
  expect(chosen.fill).toBe(chosen.mint[1]);
  expect(chosen.stored).toEqual(["light", "mint"]);
  expect(await boxes(app)).toEqual(before);
  await expect(app.getByTestId("accent-mint")).toHaveAttribute("title", "Mint");

  // Nothing went to the broker: the account's settings know no appearance.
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
  await expect(mode).toHaveAttribute("data-mode", "light");
  expect(await app.evaluate(() => (window as unknown as { firstLook: string }).firstLook)).toBe("light mint");
  await mode.getByRole("tab", { name: "Dark" }).click();
  const dark = await look(app);
  expect(dark.theme).toBe("dark");
  expect(dark.fill).toBe(dark.mint[0]);
});

test("Appearance: the recommended answer, Send and your message are the accent; pictures in dark and light", async ({
  app,
  broker,
}) => {
  const dir = process.env.SHOTS;
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("which account for refunds?");
  await box.press("Enter");
  const rec = app.locator(".qopt.rec, .chip.pri").first();
  await expect(rec).toBeVisible();
  const paint = () =>
    app.evaluate(() => {
      const s = getComputedStyle(document.documentElement);
      const probe = document.createElement("i");
      probe.style.background = "var(--accent)";
      document.body.append(probe);
      const accent = getComputedStyle(probe).backgroundColor;
      probe.remove();
      const rec = document.querySelector(".qopt.rec, .chip.pri");
      const send = document.querySelector(".csend");
      const mine = document.querySelector(".me");
      return {
        mine: mine && getComputedStyle(mine).backgroundColor,
        accent,
        scheme: s.colorScheme,
        rec: rec && getComputedStyle(rec).backgroundColor,
        send: send && getComputedStyle(send).backgroundColor,
      };
    });
  await box.fill("Use the US one");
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
    const now = await paint();
    expect(now.scheme).toBe(mode);
    expect(now.rec).toBe(now.accent);
    expect(now.send).toBe(now.accent);
    // Your message is the accent too: white in dark and near-black in light by default.
    expect(now.mine).toBe(now.accent);
    if (accent === "default")
      expect(now.accent).toBe(mode === "dark" ? "rgb(250, 250, 250)" : "rgb(24, 24, 27)");
    if (dir) {
      await app.waitForTimeout(400);
      await app.screenshot({ path: `${dir}/appearance-chat-${mode}-${accent}.png` });
    }
  }
  if (!dir) return;
  for (const mode of ["dark", "light"] as const) {
    await app.evaluate((m) => {
      localStorage.setItem("appearance", m);
      localStorage.setItem("accent", "default");
    }, mode);
    for (const [path, name] of [
      ["/", "projects"],
      ["/inbox", "inbox"],
      ["/machines", "machines"],
      ["/settings", "settings"],
    ] as const) {
      await app.goto(`${broker.url}${path}`);
      await app.waitForTimeout(1200);
      await app.screenshot({ path: `${dir}/appearance-${name}-${mode}.png` });
    }
  }
});
