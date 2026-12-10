import type { Page } from "@playwright/test";
import { coordinator, screenWorker } from "../../support/scenarios.ts";
import { expect, startThread, test, virtualPasskey } from "../../support/stack.ts";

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

test("a computer's Screen grid: the sandbox's tile, its page, Open, Control and Hand Back, one watch per desktop", async ({
  app,
  broker,
}) => {
  await broker.project("Desk");
  const id = await broker.machine("desk");
  const reqs = sent(app);
  await app.goto(`${broker.url}/machines/${id}`);

  const grid = app.getByTestId("desktops");
  await expect(grid.getByText("Screen")).toBeVisible();
  const tile = grid.getByTestId("desktop-sandbox");
  await expect(tile).toContainText("Sandbox");
  await expect(tile.getByTestId("desktop-status")).toHaveText("Off");
  await tile.click();

  const desk = `sandbox:${id}`;
  await expect(app).toHaveURL(new RegExp(`/machines/${id}/desktops/${encodeURIComponent(desk)}$`));
  await expect(app.getByTestId("desktop-driver")).toHaveText("Off · desk");
  await app.getByTestId("desktop-open").click();
  await expect(app.getByTestId("desktop-driver")).toHaveText("Nobody · ready · desk", { timeout: 60_000 });
  await expect(app.getByTestId("live-screen").locator("img")).toHaveAttribute("src", /^data:image\/jpeg/, {
    timeout: 30_000,
  });
  expect(watches(reqs, desk).some((w) => w?.on && w.frames)).toBe(true);

  await app.getByTestId("desktop-control").click();
  await expect(app).toHaveURL(/\/control$/);
  const screen = app.getByTestId("live-screen");
  await expect(screen).toHaveClass(/drive/);
  await screen.click({ position: { x: 200, y: 150 } });
  await app.keyboard.type("hi");
  await expect
    .poll(() => reqs.filter((r) => r.screenInput?.desktop === desk).map((r) => r.screenInput?.action))
    .toEqual(expect.arrayContaining(["click", "type"]));
  expect(reqs.some((r) => r.screenControl?.desktop === desk && r.screenControl.takeOver)).toBe(true);

  await app.getByTestId("hand-back").click();
  await expect(app).toHaveURL(new RegExp(`/desktops/${encodeURIComponent(desk)}$`));
  await expect
    .poll(() => reqs.some((r) => r.screenControl?.desktop === desk && !r.screenControl.takeOver))
    .toBe(true);
  await expect(app.getByTestId("desktop-driver")).toHaveText("Nobody · ready · desk");

  // Back on the grid, the tile shows a live thumbnail: the full view steps down to one thumbnail watch.
  await app.getByRole("button", { name: "desk", exact: true }).click();
  await expect(tile.getByTestId("desktop-thumb").locator("img")).toHaveAttribute("src", /^data:image\/jpeg/, {
    timeout: 30_000,
  });
  await expect(tile.getByTestId("desktop-status")).toHaveText("Nobody · ready");
  await expect.poll(() => watches(reqs, desk).filter((w) => w?.on && w.thumb).length).toBe(1);
});

test("an agent's desktop: who drives it and its steps; Control asks first, then the thread waits until you hand back", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  const id = await broker.machine("mac-studio", screenWorker);
  await startThread(app, broker, p, "start: screen check");
  const thread = new URL(app.url()).pathname.split("/").pop() ?? "";

  await app.goto(`${broker.url}/machines/${id}`);
  const tile = app.getByTestId(`desktop-${thread}`);
  await expect(tile.getByTestId("desktop-status")).toHaveText(/driving$/, { timeout: 60_000 });
  await expect(tile.getByTestId("desktop-thumb").locator("img")).toHaveAttribute("src", /^data:image\/jpeg/, {
    timeout: 30_000,
  });
  await tile.click();

  await expect(app.getByTestId("desktop-driver")).toContainText("driving · mac-studio");
  await expect(app.getByTestId("desktop-steps")).toBeVisible();
  await expect(app.getByTestId("open-thread")).toBeVisible();
  await app.getByTestId("desktop-control").click();
  await expect(app.getByRole("dialog")).toContainText("Take control from");
  await expect(app.getByRole("dialog")).toContainText("start: screen check waits until you hand back");
  await app.getByTestId("take-control").click();
  await expect(app).toHaveURL(/\/control$/);
  await expect(app.getByTestId("live-screen")).toHaveClass(/drive/);
  await app.getByTestId("hand-back").click();
  await expect(app).toHaveURL(/\/desktops\/[^/]+$/);
  await app.getByTestId("open-thread").click();
  await expect(app).toHaveURL(new RegExp(`/t/${thread}$`));
});

test("Show Real Screen asks for your passkey, then the real screen's tile unlocks and you can control it", async ({
  page,
  context,
  newBroker,
}) => {
  const b = await newBroker();
  await virtualPasskey(page);
  await page.goto(`${b.url}/#setup=${b.setupToken}`);
  await page.getByTestId("welcome").getByRole("button", { name: "Create a Passkey" }).click();
  await page.getByTestId("codes-continue").click();
  await b.adopt(context);
  await b.project("Desk");
  const id = await b.screenMachine("desk");
  await page.goto(`${b.url}/machines/${id}`);

  const host = page.getByTestId("desktop-host");
  await expect(host.getByTestId("desktop-status")).toHaveText("Off");
  const group = page.getByTestId("real-screen");
  const agents = group.getByRole("switch", { name: "Let Agents Use It" });
  await expect(agents).toBeDisabled();

  // Cancel changes nothing.
  await group.getByRole("switch", { name: "Show Real Screen" }).click();
  await expect(page.getByRole("dialog")).toContainText("Turn on the real screen of desk?");
  await page.getByTestId("host-cancel").click();
  await expect(page.getByTestId("host-sheet")).toHaveCount(0);
  await expect(group.getByRole("switch", { name: "Show Real Screen" })).toHaveAttribute(
    "aria-checked",
    "false",
  );

  await group.getByRole("switch", { name: "Show Real Screen" }).click();
  const stepped = page.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await page.getByTestId("host-continue").click();
  await stepped;
  await expect(page.getByTestId("host-sheet")).toHaveCount(0);
  await expect(group.getByRole("switch", { name: "Show Real Screen" })).toHaveAttribute(
    "aria-checked",
    "true",
  );
  await expect(agents).toBeEnabled();

  await host.click();
  await page.getByTestId("desktop-open").click();
  await expect(page.getByTestId("desktop-driver")).toHaveText("Nobody · ready · desk", { timeout: 60_000 });
  await page.getByTestId("desktop-control").click();
  await expect(page).toHaveURL(/\/control$/);
  await expect(page.getByTestId("live-screen")).toHaveClass(/drive/);
  await expect(page.getByTestId("live-screen").locator("img")).toHaveAttribute("src", /^data:image\/jpeg/, {
    timeout: 30_000,
  });
  await page.getByTestId("hand-back").click();
  await expect(page).toHaveURL(/\/desktops\/[^/]+$/);
});
