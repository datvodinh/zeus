// Git in the chat on a phone: the pull request and each file's lines are pages, and lines are held to ask about.
import { gitProject, refund } from "../../support/git.ts";
import { check, expect, startThread, test } from "../../support/stack.ts";

test.use({ codeHost: true });

test("phone: a pull request's page, a file a page, hold lines to ask the thread, merge", async ({
  app,
  broker,
}) => {
  const shot = async (name: string) => {
    if (process.env.GIT_SHOTS) await app.screenshot({ path: `${process.env.GIT_SHOTS}/${name}.png` });
  };
  const p = await gitProject(broker);
  await startThread(app, broker, p, "start: fix the rounding");
  const chip = app.getByTestId("git-row").getByTestId("pull-chip");
  await expect(chip).toHaveText("#1");
  await broker.pull(
    "acme/web#1",
    refund({ runs: [check("e2e", "failure", "2 tests failed"), check("lint", "success")] }),
  );
  await shot("p-thread");
  await chip.click();
  await expect(app.getByTestId("title")).toHaveText("Pull Request");
  await expect(app.getByTestId("checks-row")).toContainText("1 failed");
  await expect(app.getByTestId("check")).toHaveCount(2);
  await expect(app.getByTestId("merge")).toBeDisabled();
  await expect(app.getByTestId("file")).toHaveCount(3);
  await shot("p-fail");
  await broker.pull("acme/web#1", refund());
  await expect(app.getByTestId("checks-row")).toContainText("2 passed");
  await expect(app.getByTestId("merge")).toBeEnabled();

  await app.getByTestId("file").first().click();
  await expect(app.getByTestId("title")).toHaveText("refunds.ts");
  const step = app.getByTestId("file-step");
  await expect(step).toHaveText("1/3");
  await step.getByRole("button", { name: "Next file" }).click();
  await expect(app.getByTestId("title")).toHaveText("currency.ts");
  await expect(step).toHaveText("2/3");
  await step.getByRole("button", { name: "Previous file" }).click();
  await expect(app.getByTestId("title")).toHaveText("refunds.ts");
  await shot("p-diff");

  // A long line scrolls the well sideways; the numbers stay put.
  const well = app.getByTestId("diff");
  expect(await app.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

  // Hold a line, then pull to the last one wanted.
  const line = (text: string) => well.getByTestId("diff-line").filter({ hasText: text });
  const from = await line("total += l.amount * l.rate").boundingBox();
  const to = await line("total = round(total").boundingBox();
  if (!from || !to) throw new Error("no lines");
  const cdp = await app.context().newCDPSession(app);
  const touch = (type: "touchStart" | "touchMove" | "touchEnd", y: number) =>
    cdp.send("Input.dispatchTouchEvent", { type, touchPoints: type === "touchEnd" ? [] : [{ x: 150, y }] });
  await touch("touchStart", from.y + 8);
  await expect(well.locator(".gl.held")).toHaveCount(1);
  await touch("touchMove", (from.y + to.y) / 2 + 8);
  await touch("touchMove", to.y + 8);
  await touch("touchEnd", to.y + 8);
  await expect(well.locator(".gl.held")).toHaveCount(3);
  await shot("p-hold");
  await app.getByTestId("ask-thread").click();
  await expect(app.locator(".composer").getByTestId("quote-chip")).toHaveText("refunds.ts47–49");
  await shot("p-asked");
  await app.getByTestId("quote-drop").click();
  await expect(app.getByTestId("quote-chip")).toHaveCount(0);

  await chip.click();
  await app.getByTestId("merge").click();
  await shot("p-confirm");
  await app.getByTestId("merge-confirm").click();
  await expect(app.getByTestId("change-state")).toContainText("Merged");
  await expect(app.getByTestId("merge")).toHaveCount(0);
});
