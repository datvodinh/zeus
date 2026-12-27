// Comments at phone width (docs/product/artifacts.md, Comments): a held slide opens its comments in a sheet, the
// answer and the new version come back to its pin, and the title lists the versions.
import { coordinator, worker } from "../../support/kinds.ts";
import { MOVES } from "../../support/pictures.ts";
import { expect, startThread, test } from "../../support/stack.ts";
import { hold } from "../../support/touch.ts";

test.use(MOVES);

test("a slide's comment sheet: the answer and the new version come back to its pin", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-01", worker, [], false, [], ["claude-code"]);
  await startThread(app, broker, p, "start: deck");
  await expect(app.getByTestId("thread-page").getByTestId("artifact-card")).toContainText("Q4 plan");
  await app.goto(`${broker.url}/p/${p}/artifacts/q4`);

  await hold(app, app.getByTestId("slide").nth(1));
  await app.getByTestId("hold-comment").tap();
  const sheet = app.getByRole("dialog", { name: "Slide 2 · +18%" });
  await expect(sheet.getByTestId("comment-composer")).toBeInViewport();
  await sheet.getByTestId("comment-text").fill("Measure it against Q3");
  await sheet.getByRole("button", { name: "Send" }).tap();
  await expect(sheet.getByTestId("comment-answer")).toContainText("Revenue is measured against Q3 now.");
  await sheet.getByTestId("comment-show-live").tap();
  await expect(sheet).toHaveCount(0);
  await expect(app.getByTestId("artifact-version")).toHaveText("v2");
  await expect(app.getByTestId("slide").nth(1)).toContainText("against $1.17M in Q3");
  await expect(app.getByTestId("comment-pin")).toHaveAttribute("aria-label", "1 comment, answered");

  // A comment on the whole of it goes from the box at the foot.
  const box = app.getByTestId("artifact-viewer").getByRole("textbox", { name: "Comment" });
  await box.fill("Good to go");
  await box.press("Enter");
  await app.getByTestId("artifact-comments").tap();
  await expect(app.getByTestId("comments").getByTestId("comment")).toHaveText([
    "Measure it against Q3",
    "Good to go",
  ]);
  await app.keyboard.press("Escape");

  await app.getByTestId("artifact-cap").tap();
  const versions = app.getByTestId("artifact-version-row");
  await expect(versions).toHaveCount(2);
  await expect(versions.first()).toContainText("Measured against Q3");
});
