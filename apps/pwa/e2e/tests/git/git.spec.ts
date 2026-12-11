// Git in the chat on a wide screen: chips, the pull request beside the chat, its diff, asking about lines, merging.

import type { Locator } from "@playwright/test";
import { gitProject, refund } from "../../support/git.ts";
import { check, expect, startThread, test } from "../../support/stack.ts";

test.use({ codeHost: true });

test("a thread's pull request: chip, page, checks, lines to ask about, merge", async ({ app, broker }) => {
  const p = await gitProject(broker);
  await startThread(app, broker, p, "start: fix the rounding");
  const row = app.getByTestId("git-row");
  await expect(row.getByTestId("pull-chip")).toHaveText("#1");
  await expect(row.getByTestId("changes-chip")).toHaveText("2 files+3 −0");
  await expect(app.getByTestId("output-chip")).toHaveCount(0);

  // A check fails: the page says which by itself, and cannot merge.
  await broker.pull(
    "acme/web#1",
    refund({ runs: [check("lint", "success"), check("e2e", "failure", "2 tests failed")] }),
  );
  await row.getByTestId("pull-chip").click();
  const pane = app.getByTestId("change-pane");
  await expect(pane.getByTestId("pane-title")).toHaveText("Pull Request");
  await expect(pane.getByTestId("change-title")).toHaveText("Refund in the invoice currency");
  await expect(pane.getByTestId("change-state")).toContainText("Open·#1·start: fix the rounding");
  await expect(pane.getByTestId("change-branch")).toHaveText("fix-rounding → main");
  await expect(pane.getByTestId("checks-row")).toContainText("1 failed");
  await expect(pane.getByTestId("check")).toHaveText(["e2e2 tests failed", "lintPassed"]);
  await expect(pane.getByTestId("merge")).toBeDisabled();

  // It passes.
  await broker.pull("acme/web#1", refund());
  await expect(pane.getByTestId("checks-row")).toContainText("2 passed");
  await expect(pane.getByTestId("check")).toHaveCount(0);
  await pane.getByTestId("checks-row").click();
  await expect(pane.getByTestId("check")).toHaveCount(2);
  await expect(pane.getByTestId("change-counts")).toHaveText("Changes +8 −5");
  await expect(pane.getByTestId("file")).toHaveText([
    "refunds.tssrc/billing+7 −4",
    "currency.tssrc/billing+1 −1",
    "logo.png",
  ]);

  if (process.env.GIT_SHOTS) await app.screenshot({ path: `${process.env.GIT_SHOTS}/w-pane.png` });

  // Every file's lines are under the list. Hold some and ask the thread.
  const diff = pane.getByTestId("diff").first();
  const line = (text: string) => diff.getByTestId("diff-line").filter({ hasText: text });
  await line("for (const l of lines) {")
    .last()
    .evaluate((el) => el.scrollIntoView({ block: "center" }));
  const from = await line("for (const l of lines) {").last().locator(".no").boundingBox();
  const to = await line("total = round(total").locator(".no").boundingBox();
  if (!from || !to) throw new Error("no lines");
  await app.mouse.move(from.x + 10, from.y + 10);
  await app.mouse.down();
  await app.mouse.move(to.x + 10, to.y + 10, { steps: 4 });
  await app.mouse.up();
  await expect(diff.locator(".gl.held")).toHaveCount(4);
  if (process.env.GIT_SHOTS) await app.screenshot({ path: `${process.env.GIT_SHOTS}/w-hold.png` });
  await app.getByTestId("ask-thread").click();
  const composer = app.locator(".composer");
  await expect(composer.getByTestId("quote-chip")).toHaveText("refunds.ts46–49");
  const box = app.getByTestId("pane").getByRole("textbox", { name: "Message" });
  await box.fill("Why not round each line?");
  await box.press("Enter");
  await expect(app.getByTestId("thread-feed").getByTestId("quote-chip")).toHaveText("refunds.ts46–49");
  await expect(composer.getByTestId("quote-chip")).toHaveCount(0);
  await expect(app.getByTestId("agent-text").last()).toHaveText("Each line would lose a cent.");
  const prompts = JSON.stringify(await broker.calls("linux-01"));
  expect(prompts).toContain("(About src/billing/refunds.ts, lines 46-49)");
  expect(prompts).toContain("total = round(total, invoice.currency)");

  // Merge asks once; tapping outside backs out.
  await row.getByTestId("pull-chip").click();
  await pane.getByTestId("merge").click();
  await expect(pane.getByTestId("merge-confirm")).toHaveText("Merge into main");
  await app.keyboard.press("Escape");
  await expect(pane.getByTestId("merge-confirm")).toHaveCount(0);
  await pane.getByTestId("merge").click();
  await pane.getByTestId("merge-confirm").click();
  await expect(pane.getByTestId("change-state")).toContainText("Merged");
  await expect(pane.getByTestId("merge")).toHaveCount(0);
  // Back on the thread's page, its row says so too.
  await pane.getByRole("button", { name: "Back" }).click();
  await expect(row.getByTestId("git-mark")).toHaveAttribute("data-state", "merged");
  expect(await broker.merges()).toHaveLength(1);
});

test("chips say the state with their mark alone, in the sentence", async ({ app, broker }) => {
  const p = await gitProject(broker);
  await broker.pull("acme/web#142", refund());
  await broker.pull("acme/web#139", refund({ merged: true, sha: "s139" }));
  await broker.pull("acme/web#143", refund({ draft: true, sha: "s143" }));
  await broker.pull("acme/web#137", refund({ closed: true, sha: "s137" }));
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("what is open");
  await box.press("Enter");
  const msg = app.getByTestId("coordinator-message").last();
  await expect(msg.getByTestId("pull-chip")).toHaveText(["#142", "#139", "#143", "#137"]);
  const states = () =>
    msg
      .getByTestId("pull-chip")
      .getByTestId("git-mark")
      .evaluateAll((xs) => xs.map((x) => (x as HTMLElement).dataset.state));
  await expect.poll(states).toEqual(["open", "merged", "draft", "closed"]);
  await expect(msg.getByTestId("commit-chip")).toHaveText("a1b2c3d");
  // A pull request of another repository stays a plain link.
  await expect(msg.getByRole("link", { name: "elsewhere" })).toHaveAttribute(
    "href",
    "https://github.com/other/place/pull/9",
  );

  if (process.env.GIT_SHOTS) await app.screenshot({ path: `${process.env.GIT_SHOTS}/w-chips.png` });

  // The chip follows the code host.
  await broker.pull("acme/web#142", refund({ merged: true }));
  await expect.poll(states).toEqual(["merged", "merged", "draft", "closed"]);

  // A pull request nobody's thread opened: no thread to ask, only Copy; a draft cannot be merged.
  await msg.getByTestId("pull-chip").nth(2).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/pr/acme/web/143$`));
  const pane = app.getByTestId("change-pane");
  await expect(pane.getByTestId("change-state")).toHaveText("Draft·#143");
  await expect(pane.getByTestId("merge")).toBeDisabled();
  await pane.getByTestId("diff").first().locator(".no").nth(1).click();
  await expect(app.getByTestId("copy-lines")).toBeVisible();
  await expect(app.getByTestId("ask-thread")).toHaveCount(0);
  await app.keyboard.press("Escape");

  // Expand: every file with a list of them, unified or side by side.
  await pane.getByTestId("expand").click();
  const win = app.getByTestId("diff-window");
  await expect(win.getByTestId("title")).toHaveText("Refund in the invoice currency");
  await expect(win.getByTestId("side-file")).toHaveCount(3);
  await expect(win.getByTestId("side-checks")).toHaveText("2 checks passed");
  await expect(win.locator(".gpair")).toHaveCount(0);
  // The toolbar's title, tabs and Merge sit apart and inside it at every Mac width.
  for (const width of [700, 900, 1360]) {
    await app.setViewportSize({ width, height: 860 });
    await expect.poll(() => toolbarClashes(win), { message: `at ${width}` }).toEqual([]);
  }
  await win.getByTestId("view-split").click();
  await expect(win.locator(".gpair")).toHaveCount(13);
  if (process.env.GIT_SHOTS) await app.screenshot({ path: `${process.env.GIT_SHOTS}/w-split.png` });
  await win.getByTestId("side-file").nth(1).click();
  await expect(win.getByTestId("diff")).toContainText("digits('USD')");
  await win.getByTestId("side-file").nth(2).click();
  await expect(win.getByTestId("diff")).toHaveText("Binary file");
  await win.getByRole("button", { name: "Back" }).click();
  await expect(pane).toBeVisible();
  await pane.getByRole("button", { name: "Back" }).click();
  await expect(app.getByTestId("chat-status")).toBeVisible();
});

test("a thread's work before it is a pull request, live and after its computer went off", async ({
  app,
  broker,
}) => {
  const p = await gitProject(broker);
  await startThread(app, broker, p, "start: draft the fix");
  await app.getByTestId("changes-chip").click();
  const pane = app.getByTestId("change-pane");
  await expect(pane.getByTestId("pane-title")).toHaveText("Changes");
  await expect(pane.getByTestId("change-title")).toHaveText("start: draft the fix");
  await expect(pane.getByTestId("change-branch")).toContainText("not pushed yet");
  await expect(pane.getByTestId("file")).toHaveText(["README.md+2 −0", "fee.tssrc/billing+1 −0"]);
  await expect(pane.getByTestId("diff").last()).toContainText("export const fee = 1;");
  await expect(pane.getByTestId("merge")).toHaveCount(0);

  await broker.turnOff("linux-01");
  await expect
    .poll(
      async () => {
        await app.reload();
        return pane.getByTestId("change-state").textContent();
      },
      { timeout: 60_000, intervals: [2000] },
    )
    .toContain("linux-01 is offline");
  await expect(pane.getByTestId("change-branch")).toContainText("as of");
  await expect(pane.getByTestId("file")).toHaveCount(2);
});

/** The pairs of the diff window's toolbar parts that overlap, or that stick out of the toolbar. */
async function toolbarClashes(win: Locator): Promise<string[]> {
  return win.locator(".tbar").evaluate((bar) => {
    const box = (q: string) => bar.querySelector(q)?.getBoundingClientRect();
    const outer = bar.getBoundingClientRect();
    const parts = { title: box(".tl"), tabs: box(".seg"), merge: box('[data-testid="merge"]') };
    const named = Object.entries(parts).filter((e): e is [string, DOMRect] => e[1] !== undefined);
    const out: string[] = [];
    for (const [a, ra] of named) {
      if (ra.left < outer.left || ra.right > outer.right) out.push(`${a} outside`);
      for (const [b, rb] of named)
        if (a < b && ra.left < rb.right && rb.left < ra.right && ra.top < rb.bottom && rb.top < ra.bottom)
          out.push(`${a} over ${b}`);
    }
    return named.length === 3 ? out : ["a part is missing"];
  });
}
