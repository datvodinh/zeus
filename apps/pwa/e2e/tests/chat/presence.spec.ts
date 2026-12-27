// The last line of a chat: while the coordinator works its Glass acts out the work and says it in words, and once the
// turn ends the line is gone and the last message comes down in one move.
import { MOVES } from "../../support/pictures.ts";
import { expect, test } from "../../support/stack.ts";

test.use(MOVES);

const coordinator = JSON.stringify({
  rules: [
    {
      match: ["chat.message", "slow"],
      steps: [
        { sleep_ms: 4000 },
        { tool: "Bash", input: { command: "sleep 5; echo ok", description: "Run the checkout tests" } },
        { mcp: "post_message", args: { text: "All green." } },
      ],
    },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

test("the last line: thinking, then the running step in words, gone once the coordinator answered", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("slow");
  await box.press("Enter");

  const line = app.getByTestId("tail");
  const words = line.getByTestId("presence");
  await expect(line).toHaveAttribute("data-mood", "think");
  await expect(words).toHaveText("Thinking");
  await expect(line).toHaveAttribute("data-mood", "work", { timeout: 20_000 });
  await expect(words).toHaveText("Running the checkout tests");
  const leaves = app.evaluate(async () => {
    const tail = document.querySelector("[data-testid=tail]");
    for (;;) {
      if (!tail?.isConnected || tail.classList.contains("goes")) break;
      await new Promise(requestAnimationFrame);
    }
    const notes = document.querySelectorAll("[data-testid=coordinator-message]");
    const at = () => notes[notes.length - 1]?.getBoundingClientRect().bottom ?? 0;
    const from = at();
    let [low, back, gone] = [from, 0, 0];
    while (!gone || performance.now() - gone < 1200) {
      if (!gone && !tail?.isConnected) gone = performance.now();
      await new Promise(requestAnimationFrame);
      low = Math.max(low, at());
      back = Math.max(back, low - at());
    }
    return { down: at() - from, back };
  });
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "All green." })).toBeVisible({
    timeout: 30_000,
  });
  await expect(line).toHaveCount(0);
  const { down, back } = await leaves;
  expect(down).toBeGreaterThan(20);
  expect(back).toBeLessThan(2);
});
