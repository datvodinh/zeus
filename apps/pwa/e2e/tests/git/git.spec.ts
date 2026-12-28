// Git in the chat on a wide window: pull requests by name, the change beside the chat, asking about its lines, merging,
// and the change in a tab of its own. With GIT_SHOTS=<dir> it saves pictures.
import type { Page } from "@playwright/test";
import { gitProject, refund } from "../../support/git.ts";
import { check, expect, startThread, test } from "../../support/stack.ts";

test.use({ codeHost: true });

const shot = async (app: Page, name: string) => {
  if (process.env.GIT_SHOTS) await app.screenshot({ path: `${process.env.GIT_SHOTS}/${name}.png` });
};

test("a thread's pull request: its row, its page, checks, lines to ask about, merge", async ({
  app,
  broker,
}) => {
  const p = await gitProject(broker);
  await startThread(app, broker, p, "start: fix the rounding");
  const row = app.getByTestId("git-row").getByTestId("pull-row");
  await expect(row).toContainText("#1, open");
  await expect(app.getByTestId("changes-chip")).toHaveCount(0);
  await expect(app.getByTestId("output-chip")).toHaveCount(0);

  // A check fails: the page says which by itself, and cannot merge.
  await broker.pull(
    "acme/web#1",
    refund({ runs: [check("lint", "success"), check("e2e", "failure", "2 tests failed")] }),
  );
  await expect(row).toContainText("#1, open, a check failed");
  await row.click();
  const page = app.getByTestId("pane").getByTestId("change");
  const state = page.getByTestId("change-state");
  const merge = page.getByTestId("merge");
  await expect(page.getByTestId("change-title")).toHaveText("Refund in the invoice currency");
  await expect(state).toContainText("#1 into main. 1 check failed");
  await expect(page.getByTestId("check")).toHaveText(["e2e2 tests failed", "lintPassed"]);
  await expect(merge).toBeDisabled();

  // It passes.
  await broker.pull("acme/web#1", refund());
  await expect(state).toHaveText("#1 into main. 2 checks passed. 3 files +8 −5");
  await expect(page.getByTestId("check")).toHaveCount(0);
  await page.getByTestId("checks-row").click();
  await expect(page.getByTestId("check")).toHaveCount(2);
  await expect(page.getByTestId("file-head")).toHaveText([
    "refunds.tssrc/billing+7 −4",
    "currency.tssrc/billing+1 −1",
    "logo.png",
  ]);
  await shot(app, "w-pane");

  // Hold some lines by their numbers and ask the thread about them.
  const diff = page.getByTestId("diff").first();
  const number = (text: string) =>
    diff.getByTestId("diff-line").filter({ hasText: text }).last().locator("i").first();
  await number("total = round(total").scrollIntoViewIfNeeded();
  await number("for (const l of lines) {").scrollIntoViewIfNeeded();
  const from = await number("for (const l of lines) {").boundingBox();
  const to = await number("total = round(total").boundingBox();
  if (!from || !to) throw new Error("no lines");
  await app.mouse.move(from.x + 8, from.y + 8);
  await app.mouse.down();
  await app.mouse.move(to.x + 8, to.y + 8, { steps: 4 });
  await app.mouse.up();
  await expect(diff.locator("[data-held]")).toHaveCount(4);
  await shot(app, "w-hold");
  await app.getByTestId("ask-thread").click();
  const thread = app.getByTestId("pane").getByTestId("thread-page");
  const asks = thread.locator("form").getByTestId("quote-chip");
  await expect(asks).toHaveText("refunds.ts lines 46–49");
  const box = thread.getByRole("textbox", { name: "Message" });
  await box.fill("Why not round each line?");
  await box.press("Enter");
  await expect(thread.getByTestId("thread-feed").getByTestId("quote-chip")).toHaveText(
    "refunds.ts lines 46–49",
  );
  await expect(asks).toHaveCount(0);
  await expect(app.getByTestId("agent-text").last()).toHaveText("Each line would lose a cent.");
  const prompts = JSON.stringify(await broker.calls("linux-01"));
  expect(prompts).toContain("(About src/billing/refunds.ts, lines 46-49)");
  expect(prompts).toContain("total = round(total, invoice.currency)");

  // Merge waits a moment, as an answer does: its button is Undo until it goes.
  await app.evaluate(() => localStorage.setItem("e2eUndoSeconds", "60"));
  await row.click();
  await merge.click();
  await expect(merge).toHaveText("Undo");
  await merge.click();
  await expect(merge).toHaveText("Merge");
  await app.evaluate(() => localStorage.setItem("e2eUndoSeconds", "0.2"));
  await merge.click();
  await expect(state).toContainText("Merged just now");
  await expect(merge).toBeHidden();
  // Back on the thread's page, its row says so too.
  await page.getByTestId("back").click();
  await expect(row).toContainText("#1, merged");
  expect(await broker.merges()).toHaveLength(1);
});

test("a message names pull requests that follow the code host; one opens beside the chat, and in a tab of its own", async ({
  app,
  broker,
}) => {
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
  const tags = msg.getByTestId("pull-chip");
  await expect(tags).toHaveText(["#142", "#139", "#143", "#137"]);
  const states = () => tags.evaluateAll((xs) => xs.map((x) => (x as HTMLElement).dataset.state));
  await expect.poll(states).toEqual(["open", "merged", "draft", "closed"]);
  await expect(msg.getByTestId("commit-chip")).toHaveText("a1b2c3d");
  // A pull request of another repository stays a plain link.
  await expect(msg.getByRole("link", { name: "elsewhere" })).toHaveAttribute(
    "href",
    "https://github.com/other/place/pull/9",
  );
  await shot(app, "w-chips");
  await broker.pull("acme/web#142", refund({ merged: true }));
  await expect.poll(states).toEqual(["merged", "merged", "draft", "closed"]);

  // A pull request no thread opened: no thread to ask, only Copy; a draft cannot be merged.
  await tags.nth(2).click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/pr/acme/web/143$`));
  const page = app.getByTestId("pane").getByTestId("change");
  await expect(page.getByTestId("change-state")).toContainText("#143 into main. A draft");
  await expect(page.getByTestId("merge")).toBeDisabled();
  await page.getByTestId("diff").first().getByTestId("diff-line").nth(1).locator("i").first().click();
  await expect(app.getByTestId("copy-lines")).toBeVisible();
  await expect(app.getByTestId("ask-thread")).toHaveCount(0);
  await app.keyboard.press("Escape");

  // A tab of its own: every file, its lines unified or side by side, and the title lists the files.
  const opened = app.context().waitForEvent("page");
  await page.getByTestId("expand").click();
  const tab = await opened;
  const alone = tab.getByTestId("change");
  await expect(alone.getByTestId("change-title")).toHaveText("Refund in the invoice currency");
  await expect(alone.locator(".halves")).toHaveCount(0);
  for (const width of [700, 900, 1360]) {
    await tab.setViewportSize({ width, height: 860 });
    await expect.poll(() => clashes(tab), { message: `at ${width}` }).toEqual([]);
  }
  await alone.getByTestId("view-split").click();
  await expect(alone.locator(".halves")).toHaveCount(14);
  await shot(tab, "w-split");
  await tab.getByRole("button", { name: "What changed, 3 files" }).click();
  await expect(tab.getByTestId("change-file")).toHaveCount(3);
  await tab.getByTestId("change-file").nth(2).click();
  await expect(alone.getByTestId("file").nth(2)).toBeInViewport();
  await expect(alone.getByTestId("file").nth(2)).toContainText("Binary file");
  await tab.close();
  await page.getByTestId("back").click();
  await expect(page).toHaveCount(0);
});

test("a thread's work before it is a pull request, live and after its machine went off", async ({
  app,
  broker,
}) => {
  const p = await gitProject(broker);
  await startThread(app, broker, p, "start: draft the fix");
  await expect(app.getByTestId("changes-chip")).toHaveText("What changed2 files, +3");
  await app.getByTestId("changes-chip").click();
  const page = app.getByTestId("pane").getByTestId("change");
  await expect(page.getByTestId("change-title")).toHaveText("start: draft the fix");
  await expect(page.getByTestId("change-state")).toContainText("not pushed yet");
  await expect(page.getByTestId("file-head")).toHaveText(["README.md+2", "fee.tssrc/billing+1"]);
  await expect(page.getByTestId("diff").last()).toContainText("export const fee = 1;");
  await expect(page.getByTestId("merge")).toHaveCount(0);

  await broker.turnOff("linux-01");
  await expect
    .poll(
      async () => {
        await app.reload();
        await expect(page.getByTestId("change-state")).not.toHaveText("");
        return page.getByTestId("change-state").textContent();
      },
      { timeout: 60_000, intervals: [2000] },
    )
    .toMatch(/^linux-01 is offline\. As of \d+:\d\d/);
  await expect(page.getByTestId("file")).toHaveCount(2);
});

/** The parts of the page's bar that overlap, or that stick out of the window. */
async function clashes(tab: Page): Promise<string[]> {
  const parts = {
    title: tab.getByRole("button", { name: "What changed, 3 files" }),
    views: tab.getByRole("radiogroup", { name: "Lines" }).or(tab.getByRole("tablist", { name: "Lines" })),
    more: tab.getByTestId("change-more"),
  };
  const width = tab.viewportSize()?.width ?? 0;
  const at = await Promise.all(
    Object.entries(parts).map(async ([name, part]) => ({ name, box: await part.boundingBox() })),
  );
  return at.flatMap(({ name, box }, i) => {
    if (!box) return [`no ${name}`];
    const out = box.x < 0 || box.x + box.width > width ? [`${name} outside`] : [];
    const next = at[i + 1]?.box;
    return next && box.x + box.width > next.x ? out.concat(`${name} over ${at[i + 1]?.name}`) : out;
  });
}
