import { expect, test } from "../../support/stack.ts";

type Req = Record<string, Record<string, unknown> | undefined>;

test("Control on a phone: the trackpad moves and clicks, the key bar holds ⌃ for one key, typing goes through, and a hidden tab starts the hand-back", async ({
  app,
  broker,
}) => {
  await broker.project("Desk");
  const id = await broker.screenMachine("desk");
  const desk = `host:${id}`;
  // The real screen is the only one a person drives: turned on behind a step-up, which also covers taking control.
  await broker.stepUp();
  await broker.do({ machineDecide: { machine: id, decision: "update", harnesses: [], hostScreen: true } });
  await broker.do({ desktopOpen: { machine: id, kind: "host" } });
  const reqs: Req[] = [];
  app.on("websocket", (ws) =>
    ws.on("framesent", (f) => {
      if (typeof f.payload !== "string") return;
      const m = JSON.parse(f.payload) as { req?: Req };
      if (m.req) reqs.push(m.req);
    }),
  );
  const inputs = () => reqs.map((r) => r.screenInput).filter((x) => x?.desktop === desk);
  const controls = () => reqs.map((r) => r.screenControl).filter((x) => x?.desktop === desk);

  await app.goto(`${broker.url}/machines/${id}/desktops/${encodeURIComponent(desk)}`);
  await expect(app.getByTestId("desktop-driver")).toHaveText("Nobody · ready · desk", { timeout: 60_000 });
  await app.getByTestId("desktop-control").click();
  await expect(app).toHaveURL(/\/control$/);
  const status = app.getByTestId("control-status");
  await expect(status).toHaveText("You’re in control");
  await expect(app.getByTestId("live-screen").locator("img")).toHaveAttribute("src", /^data:image\/jpeg/, {
    timeout: 30_000,
  });
  await expect.poll(() => controls().filter((c) => c?.takeOver).length).toBe(1);

  // One finger on the trackpad moves the cursor; the desktop hears where it ended. A tap clicks there.
  // Raw touches skip Playwright's wait for a still page: let the slide-in view transition end first.
  await app.waitForFunction(() => document.getAnimations().length === 0);
  const pad = app.getByTestId("trackpad");
  const box = await pad.boundingBox();
  if (!box) throw new Error("no trackpad");
  const cursor = app.getByTestId("control-cursor");
  const left = await cursor.evaluate((e) => (e as HTMLElement).style.left);
  const cdp = await app.context().newCDPSession(app);
  const touch = (type: "touchStart" | "touchMove" | "touchEnd", x: number, y: number) =>
    cdp.send("Input.dispatchTouchEvent", {
      type,
      touchPoints: type === "touchEnd" ? [] : [{ x: box.x + x, y: box.y + y }],
    });
  await touch("touchStart", 60, 60);
  await touch("touchMove", 80, 64);
  await touch("touchMove", 120, 72);
  await touch("touchMove", 160, 80);
  await touch("touchEnd", 160, 80);
  await expect.poll(() => cursor.evaluate((e) => (e as HTMLElement).style.left)).not.toBe(left);
  await expect.poll(() => inputs().map((i) => i?.action)).toEqual(["move"]);
  const moved = inputs()[0];
  expect(Number(moved?.x)).toBeGreaterThan(640);
  await pad.click({ position: { x: 40, y: 40 } });
  await expect.poll(() => inputs().map((i) => i?.action)).toEqual(["move", "click"]);
  expect(inputs()[1]).toMatchObject({ x: moved?.x, y: moved?.y });

  // The key bar: ⌃ holds for the next key only; typing goes through the field that keeps the keyboard up.
  await app.getByTestId("control-keyboard").click();
  await expect(app.getByTestId("key-bar")).toBeVisible();
  await expect(app.getByTestId("trackpad")).toHaveCount(0);
  await expect(app.getByTestId("screen-keys")).toBeFocused();
  await app.getByTestId("key-ctrl").click();
  await expect(status).toHaveText("You’re in control · ⌃ held");
  await app.getByTestId("key-esc").click();
  await expect.poll(() => inputs().at(-1)).toMatchObject({ action: "key", text: "esc", mods: ["ctrl"] });
  await expect(status).toHaveText("You’re in control");
  await expect(app.getByTestId("screen-keys")).toBeFocused();
  await app.keyboard.type("hi");
  await app.keyboard.press("Enter");
  await expect
    .poll(() =>
      inputs()
        .slice(-3)
        .map((i) => [i?.action, i?.text]),
    )
    .toEqual([
      ["type", "h"],
      ["type", "i"],
      ["key", "enter"],
    ]);

  // The tab goes to the background: the broker's two-minute hand-back starts; back in front, you take it again.
  const seen = (state: "hidden" | "visible") =>
    app.evaluate((s) => {
      Object.defineProperty(document, "visibilityState", { value: s, configurable: true });
      document.dispatchEvent(new Event("visibilitychange"));
    }, state);
  await seen("hidden");
  await expect.poll(() => controls().some((c) => c?.background)).toBe(true);
  await seen("visible");
  await expect.poll(() => controls().filter((c) => c?.takeOver).length).toBe(2);
  await expect(status).toHaveText("You’re in control");

  await app.getByTestId("hand-back").click();
  await expect(app).toHaveURL(new RegExp(`/desktops/${encodeURIComponent(desk)}$`));
  await expect(app.getByTestId("desktop-driver")).toHaveText("Nobody · ready · desk");
});
