// The presence bubble (design system 63): while an agent works, the end of its feed is three dots in a soft
// capsule. Thinking is the dots alone, a running call adds its words, and it goes when the turn ends.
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

test("presence: dots while the coordinator thinks, the running step in words, gone when it answers", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("slow");
  await box.press("Enter");

  const bubble = app.getByTestId("presence");
  await expect(bubble).toHaveAttribute("data-mode", "think");
  await expect(bubble).toHaveText("");
  await expect(bubble.locator(".dots i")).toHaveCount(3);
  await expect(bubble).toHaveAttribute("data-mode", "tool", { timeout: 20_000 });
  await expect(bubble).toContainText("Run the checkout tests");
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "All green." })).toBeVisible({
    timeout: 30_000,
  });
  await expect(bubble).toHaveCount(0);
});
