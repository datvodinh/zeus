import type { Page } from "@playwright/test";
import { coordinator, screenWorker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

type Req = Record<string, Record<string, unknown> | undefined>;

/** What the app asks the broker over its socket, from the next page load on. */
function sent(page: Page): Req[] {
  const out: Req[] = [];
  page.on("websocket", (ws) =>
    ws.on("framesent", (f) => {
      if (typeof f.payload !== "string") return;
      const m = JSON.parse(f.payload) as { req?: Req };
      if (m.req) out.push(m.req);
    }),
  );
  return out;
}

const watches = (reqs: Req[], desktop: string) =>
  reqs.map((r) => r.screenWatch).filter((w) => w?.desktop === desktop);

test("a machine's own screen: Open Screen, Open, Take Control and End Control, watched only while it is open", async ({
  app,
  broker,
}) => {
  await broker.project("Desk");
  const id = await broker.screenMachine("desk");
  const desk = `host:${id}`;
  // Its real screen is yours to open and drive from the moment it is added; taking it is behind a step-up.
  await broker.stepUp();
  const reqs = sent(app);
  await app.goto(`${broker.url}/machines/${id}`);
  await app.getByTestId("machine-screen").click();

  await expect(app).toHaveURL(new RegExp(`/machines/${id}/desktops/${encodeURIComponent(desk)}$`));
  const page = app.getByTestId("desktop-page");
  await expect(page.getByTestId("title")).toHaveText("desk");
  await expect(page.locator(".ts")).toHaveText("Off");
  await page.getByTestId("desktop-open").click();
  await expect(page.locator(".ts")).toHaveText("Nothing running", { timeout: 60_000 });
  const screen = page.getByTestId("live-screen");
  await expect(screen.locator("img")).toHaveAttribute("src", /^data:image\/jpeg/, { timeout: 30_000 });
  expect(watches(reqs, desk).some((w) => w?.on && w.frames)).toBe(true);

  await page.getByTestId("desktop-control").click();
  await expect(app).toHaveURL(/\/control$/);
  await expect(page.getByTestId("control-status")).toHaveText("You have control");
  await expect(screen).toHaveClass(/drive/);
  await screen.click({ position: { x: 200, y: 150 } });
  await app.keyboard.type("hi");
  await expect
    .poll(() => reqs.filter((r) => r.screenInput?.desktop === desk).map((r) => r.screenInput?.action))
    .toEqual(expect.arrayContaining(["click", "type"]));
  expect(reqs.some((r) => r.screenControl?.desktop === desk && r.screenControl.takeOver)).toBe(true);

  await page.getByTestId("hand-back").click();
  await expect(app).toHaveURL(new RegExp(`/desktops/${encodeURIComponent(desk)}$`));
  await expect
    .poll(() => reqs.some((r) => r.screenControl?.desktop === desk && !r.screenControl.takeOver))
    .toBe(true);
  await expect(page.locator(".ts")).toHaveText("Nothing running");

  // Left for the machine's page, only its tile's small picture is still asked for.
  await page.getByTestId("back").click();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}$`));
  await expect.poll(() => watches(reqs, desk).at(-1)).toMatchObject({ on: true, thumb: true });
});

test("an agent's screen is only watched: its thread's title, no control, and Open Thread", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  const id = await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen check");
  const thread = new URL(app.url()).pathname.split("/").pop() ?? "";

  // The machine's page lists the thread, and its screen opens from there.
  await app.goto(`${broker.url}/machines/${id}`);
  await expect(app.getByTestId("machine-threads")).toContainText("start: screen check");
  await app.getByTestId("machine-screen").click();
  const page = app.getByTestId("desktop-page");
  await expect(page.locator(".ts")).toHaveText("start: screen check", { timeout: 60_000 });
  await expect(page.getByTestId("live-screen").locator("img")).toHaveAttribute("src", /^data:image\/jpeg/, {
    timeout: 30_000,
  });
  await expect(page.getByTestId("desktop-control")).toHaveCount(0);
  await expect(page.getByTestId("desktop-open")).toHaveCount(0);
  await page.getByTestId("desktop-thread").click();
  await expect(app).toHaveURL(new RegExp(`/t/${thread}$`));
});
