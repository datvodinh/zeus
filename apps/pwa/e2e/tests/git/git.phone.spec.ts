// Git in the chat on a phone: the change is a page with every file's lines, held to ask about. With GIT_SHOTS=<dir>
// it saves pictures.
import { gitProject, refund } from "../../support/git.ts";
import { check, expect, startThread, test } from "../../support/stack.ts";

test.use({ codeHost: true });

test("phone: a pull request's page, its files from the title, hold lines to ask the thread, merge", async ({
  app,
  broker,
}) => {
  const shot = async (name: string) => {
    if (process.env.GIT_SHOTS) await app.screenshot({ path: `${process.env.GIT_SHOTS}/${name}.png` });
  };
  const p = await gitProject(broker);
  await startThread(app, broker, p, "start: fix the rounding");
  const row = app.getByTestId("git-row").getByTestId("pull-row");
  await expect(row).toContainText("#1, open");
  await broker.pull(
    "acme/web#1",
    refund({ runs: [check("e2e", "failure", "2 tests failed"), check("lint", "success")] }),
  );
  await shot("p-thread");
  await row.tap();
  const page = app.getByTestId("change");
  await expect(page.getByTestId("change-title")).toHaveText("Refund in the invoice currency");
  await expect(page.getByTestId("change-state")).toContainText("1 check failed");
  await expect(page.getByTestId("check")).toHaveCount(2);
  await expect(page.getByTestId("merge")).toBeDisabled();
  await expect(page.getByTestId("file")).toHaveCount(3);
  await shot("p-fail");
  await broker.pull("acme/web#1", refund());
  await expect(page.getByTestId("change-state")).toContainText("2 checks passed");
  await expect(page.getByTestId("merge")).toBeEnabled();

  // The title lists the files and goes to the one pressed.
  await page.getByRole("button", { name: /, 3 files$/ }).tap();
  await app.getByTestId("change-file").nth(2).tap();
  await expect(page.getByTestId("file").nth(2)).toBeInViewport();
  await page.getByTestId("file").nth(2).scrollIntoViewIfNeeded();
  // Long lines scroll inside their card, never the page.
  expect(await app.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await shot("p-diff");

  // Hold a line, then pull to the last one wanted.
  const diff = page.getByTestId("diff").first();
  const line = (text: string) => diff.getByTestId("diff-line").filter({ hasText: text });
  await line("total = round(total").evaluate((el) => el.scrollIntoView({ block: "center" }));
  const from = await line("total += l.amount * l.rate").boundingBox();
  const to = await line("total = round(total").boundingBox();
  if (!from || !to) throw new Error("no lines");
  const cdp = await app.context().newCDPSession(app);
  const touch = (type: "touchStart" | "touchMove" | "touchEnd", y: number) =>
    cdp.send("Input.dispatchTouchEvent", { type, touchPoints: type === "touchEnd" ? [] : [{ x: 150, y }] });
  await touch("touchStart", from.y + 8);
  await expect(diff.locator("[data-held]")).toHaveCount(1);
  await touch("touchMove", (from.y + to.y) / 2 + 8);
  await touch("touchMove", to.y + 8);
  await touch("touchEnd", to.y + 8);
  await expect(diff.locator("[data-held]")).toHaveCount(3);
  await shot("p-hold");
  await app.getByTestId("ask-thread").tap();
  const asks = app.getByTestId("thread-page").locator("form").getByTestId("quote-chip");
  await expect(asks).toHaveText("refunds.ts lines 47–49");
  await shot("p-asked");
  await app.getByTestId("quote-drop").tap();
  await expect(asks).toHaveCount(0);

  await app.evaluate(() => localStorage.setItem("e2eUndoSeconds", "1"));
  await row.tap();
  await page.getByTestId("merge").tap();
  await expect(page.getByTestId("merge")).toHaveText("Undo");
  await shot("p-merge");
  await expect(page.getByTestId("change-state")).toContainText("Merged just now");
  await expect(page.getByTestId("merge")).toBeHidden();
});
