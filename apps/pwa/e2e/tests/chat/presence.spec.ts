// The last line of a chat: while the coordinator works its Glass acts out the work and says it in words, and once the
// turn ends it rests without any.
import { expect, test } from "../../support/stack.ts";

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

test("the last line: thinking, then the running step in words, at rest once the coordinator answered", async ({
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
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "All green." })).toBeVisible({
    timeout: 30_000,
  });
  await expect(line).toHaveAttribute("data-mood", "ready");
  await expect(words).toHaveCount(0);
});
