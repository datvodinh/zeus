// Markdown in a chat message (design system 58): headings, lists, tasks, code, quotes and tables are drawn as blocks,
// inline marks as marks, and none of the Markdown's own signs are left on screen. With SHOTS=<dir> it saves pictures
// in dark and in light.
import { worker } from "../support/scenarios.ts";
import { expect, test } from "../support/stack.ts";

const text = [
  "## Refund plan",
  "Two accounts hold refunds. **acct_1Nx** is the main one, and `pay.ts` reads it.",
  "The second line of the same paragraph stays right under the first.",
  "",
  "1. Move the EU refunds",
  "2. Check the totals",
  "   - by day",
  "   - by currency",
  "",
  "- [x] Export October",
  "- [ ] Tell finance",
  "",
  "```ts",
  "const total = refunds.reduce((sum, r) => sum + r.amount, 0);",
  "```",
  "",
  "> Refunds older than 90 days need a manual review.",
  "",
  "| Account | Region | Refunds |",
  "| --- | :-: | --: |",
  "| acct_1Nx | US | 128 |",
  "| acct_9Qa | EU | 41 |",
  "",
  "---",
  "See [the Stripe docs](https://stripe.com/docs/refunds) for the rest.",
].join("\n");

const scenario = JSON.stringify({
  rules: [{ match: ["chat.message", "plan"], steps: [{ mcp: "post_message", args: { text } }] }],
});

test("Markdown in chat: blocks are drawn, the signs are gone, and the lines sit close", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(scenario);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("plan the refunds");
  await box.press("Enter");

  const msg = app.getByTestId("coordinator-message").filter({ hasText: "Refund plan" });
  await expect(msg).toBeVisible();
  await expect(msg.getByRole("heading", { name: "Refund plan" })).toBeVisible();
  await expect(msg.locator("strong")).toHaveText("acct_1Nx");
  await expect(msg.locator("p code")).toHaveText("pay.ts");
  await expect(msg.getByRole("listitem")).toHaveCount(6);
  await expect(msg.getByRole("img", { name: "Done", exact: true })).toHaveCount(1);
  await expect(msg.getByRole("img", { name: "Not done" })).toHaveCount(1);
  await expect(msg.getByTestId("markdown-code").locator("pre")).toHaveText(
    "const total = refunds.reduce((sum, r) => sum + r.amount, 0);",
  );
  await expect(msg.getByTestId("markdown-quote")).toHaveText(
    "Refunds older than 90 days need a manual review.",
  );
  await expect(msg.getByRole("columnheader")).toHaveText(["Account", "Region", "Refunds"]);
  await expect(msg.getByRole("row")).toHaveCount(3);
  await expect(msg.getByRole("cell", { name: "128" })).toHaveCSS("text-align", "right");
  await expect(msg.getByRole("link", { name: "the Stripe docs" })).toHaveAttribute(
    "href",
    "https://stripe.com/docs/refunds",
  );
  // No sign of the Markdown itself is left.
  const shown = await msg.locator(".ctext").innerText();
  for (const sign of ["##", "**", "```", "| ---", "- [", "> Refunds", "]("])
    expect(shown).not.toContain(sign);

  // A paragraph's two lines are one line height apart, and blocks are two thirds of the text size apart.
  const look = await msg.locator(".md").evaluate((md) => {
    const para = md.querySelector(".md-p") as HTMLElement;
    const s = getComputedStyle(para);
    const all = getComputedStyle(md);
    return {
      gap: Number.parseFloat(all.rowGap) / Number.parseFloat(all.fontSize),
      line: Number.parseFloat(s.lineHeight) / Number.parseFloat(s.fontSize),
      lines: para.getClientRects().length,
    };
  });
  expect(look.gap).toBeCloseTo(0.667, 2);
  expect(look.line).toBeLessThan(1.55);

  const dir = process.env.SHOTS;
  if (dir) {
    for (const mode of ["dark", "light"]) {
      await app.evaluate((m) => {
        document.documentElement.dataset.theme = m;
      }, mode);
      await app.screenshot({ path: `${dir}/markdown-${mode}.png` });
    }
  }
});
