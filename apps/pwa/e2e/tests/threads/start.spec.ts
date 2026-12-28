import { MOVES } from "../../support/pictures.ts";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

test.use(MOVES);

test("a thread opens on your own message and the coordinator's brief; in the chat it is its name under the words that started it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: fix Safari checkout");
  await box.press("Enter");

  const row = app.getByTestId("thread-chip").filter({ hasText: "start: fix Safari checkout" });
  await expect(row).toBeVisible({ timeout: 60_000 });
  const said = app.getByTestId("coordinator-message").first();
  await expect(said).toHaveText("On it.");
  const [over, name] = [await said.boundingBox(), await row.boundingBox()];
  expect(name?.y ?? 0).toBeGreaterThanOrEqual((over?.y ?? 0) + (over?.height ?? 0));

  // The column slides in while the chat narrows: the window says it is moving, then rests.
  const moves = app.evaluate(
    () =>
      new Promise<string[]>((done) => {
        const win = document.querySelector('[data-testid="mac-window"]') as HTMLElement;
        const seen: string[] = [];
        new MutationObserver(() => {
          seen.push(win.dataset.moving ?? "rest");
          if (!win.dataset.moving) done(seen);
        }).observe(win, { attributes: true, attributeFilter: ["data-moving"] });
      }),
  );
  await row.click();
  expect(await moves).toEqual(["in", "rest"]);

  const pane = app.getByTestId("pane");
  const start = pane.getByTestId("thread-start");
  await expect(start.getByTestId("you-message")).toHaveText("start: fix Safari checkout");
  await expect(start.getByTestId("thread-brief")).toContainText("start: fix Safari checkout");
  // It is the page's first row, above the agent's first words.
  const first = await start.boundingBox();
  const words = await pane.getByTestId("agent-text").first().boundingBox();
  expect(first?.y ?? 0).toBeLessThan(words?.y ?? 0);

  // Closing: the column stays on screen while it slides out, then it is gone.
  await app.getByTestId("open-threads").click();
  await expect(app.getByTestId("mac-window")).toHaveAttribute("data-moving", "out");
  await expect(pane).toHaveCount(0);
  await expect(app.getByTestId("mac-window")).not.toHaveAttribute("data-moving");
});

test("a long brief is folded to a few lines until you ask for the rest", async ({ app, broker }) => {
  const goal = Array.from(
    { length: 14 },
    (_, i) => `Step ${i + 1}: read what the checkout does on Safari and write down each place it differs.`,
  ).join("\n\n");
  const p = await broker.project("Billing web");
  await broker.coordinator(
    JSON.stringify({
      rules: [
        {
          match: ["chat.message", "start:"],
          steps: [
            { mcp: "start_thread", args: { title: "{{env.text}}", goal, needs: { kind: "code" } } },
            { mcp: "post_message", args: { text: "On it. I started [it](thread:{{last.thread}}) for you." } },
          ],
        },
      ],
    }),
  );
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("start: long brief");
  await box.press("Enter");
  await app.getByTestId("thread-chip").filter({ hasText: "start: long brief" }).click({ timeout: 60_000 });

  const brief = app.getByTestId("pane").getByTestId("thread-brief");
  const text = brief.getByTestId("brief-text");
  const more = brief.getByTestId("brief-more");
  await expect(more).toHaveText("More");
  const line = await text.evaluate((el) => Number.parseFloat(getComputedStyle(el).lineHeight));
  const folded = (await text.boundingBox())?.height ?? 0;
  expect(Math.round(folded)).toBe(Math.round(line * 6));
  await expect(text).toContainText("Step 14");

  await more.click();
  await expect(more).toHaveText("Less");
  await expect.poll(async () => (await text.boundingBox())?.height ?? 0).toBeGreaterThan(folded * 2);
  await more.click();
  await expect(more).toHaveText("More");
  await expect.poll(async () => Math.round((await text.boundingBox())?.height ?? 0)).toBe(Math.round(folded));
});
