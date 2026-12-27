// An empty chat on a phone: the greeting and the first messages stand over the box, and over the keyboard under it.
// Glass gives way when the room gets small and comes back with it, and nothing lies over anything on the way. With the
// first message the greeting fades where it stands.
import type { Page } from "@playwright/test";
import { MOVES } from "../../support/pictures.ts";
import { worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

test.use(MOVES);

type Frame = Record<string, { top: number; bottom: number }>;

const parts = {
  header: ".nav",
  face: ".center.first .face",
  name: ".center.first b",
  first: ".starts",
  box: ".dock",
};
const high = (at?: Frame) => (at?.face?.bottom ?? 0) - (at?.face?.top ?? 0);

const film = (app: Page, keys: string) =>
  app.evaluate(
    async ([parts, keys]) => {
      const seen: Record<string, { top: number; bottom: number }>[] = [];
      document.documentElement.toggleAttribute("data-keys", keys !== "0px");
      document.documentElement.style.setProperty("--keys", keys);
      const until = performance.now() + 1000;
      while (performance.now() < until) {
        await new Promise((drawn) => requestAnimationFrame(() => setTimeout(drawn)));
        const now: Record<string, { top: number; bottom: number }> = {};
        for (const [name, at] of Object.entries(parts)) {
          const box = document.querySelector(at)?.getBoundingClientRect();
          if (box) now[name] = { top: box.top, bottom: box.bottom };
        }
        seen.push(now);
      }
      return seen;
    },
    [parts, keys] as const,
  );

test("the greeting gives way to the keyboard and comes back, and never lies under the first messages", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.machine("linux-01", worker);
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("first-message")).toHaveCount(3);
  const rests = (await film(app, "0px")).at(-1);

  await app.getByRole("textbox", { name: "Message" }).tap();
  await expect(app.getByTestId("model-capsule")).toBeVisible();
  const up = await film(app, "336px");
  await app.getByRole("textbox", { name: "Message" }).blur();
  const down = await film(app, "0px");

  for (const at of [...up, ...down]) {
    expect(at.face?.top).toBeGreaterThan(at.header?.bottom ?? 0);
    expect(at.name?.top).toBeGreaterThan(at.face?.bottom ?? 0);
    expect(at.first?.top).toBeGreaterThan(at.name?.bottom ?? 0);
    expect(at.box?.top).toBeGreaterThan(at.first?.bottom ?? 0);
  }
  expect(up.at(-1)?.box?.bottom).toBeLessThan(852 - 336);
  expect(high(up.at(-1))).toBeGreaterThan(56);
  expect(high(up.at(-1))).toBeLessThan(high(rests) - 20);
  expect(down.at(-1)).toEqual(rests);

  await app.setViewportSize({ width: 360, height: 300 });
  await expect(app.getByTestId("first-messages")).toBeHidden();
  await expect(app.getByTestId("new-chat-line")).toBeVisible();

  await app.setViewportSize({ width: 393, height: 852 });
  expect((await film(app, "0px")).at(-1)).toEqual(rests);
  const leaves = film(app, "0px");
  await app.getByTestId("first-message").first().tap();
  const tops = (await leaves).flatMap((at) => at.name?.top ?? []);
  expect(Math.max(...tops) - Math.min(...tops)).toBeLessThan(1);
  await expect(app.getByTestId("chat-feed")).toContainText("Look around the code");
  await expect(app.locator(".center.first, .starts")).toHaveCount(0);
});
