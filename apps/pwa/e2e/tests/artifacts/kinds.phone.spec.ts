// Comments at phone width (docs/product/artifacts.md, Comments): a tapped slide opens the composer in a sheet, the
// pin's comments open in another, and the version in the bar at the foot opens the list.
import { coordinator, worker } from "../../support/kinds.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("a tapped slide opens the comment sheet, and the answer and the new version come back to its pin", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-01", worker, [], false, [], ["claude-code"]);
  await startThread(app, broker, p, "start: deck");
  await expect(app.getByTestId("artifact-card")).toHaveText("Q4 planDeck · v1");
  await app.goto(`${broker.url}/p/${p}/artifacts/q4`);

  const bar = await app.getByTestId("artifact-bar").boundingBox();
  for (const id of ["artifact-comment", "artifact-edit-open", "artifact-versions-open"]) {
    const b = await app.getByTestId(id).boundingBox();
    expect(b?.y, `${id} sits in the bar's one line`).toBeGreaterThanOrEqual(bar?.y ?? 0);
    expect((b?.y ?? 0) + (b?.height ?? 0)).toBeLessThanOrEqual((bar?.y ?? 0) + (bar?.height ?? 0));
  }

  await app.getByTestId("artifact-comment").click();
  await expect(app.getByTestId("artifact-picking")).toContainText("Tap a slide to comment");
  await app.getByRole("button", { name: "Comment on Slide 2 · +18%" }).click();
  const draft = app.getByRole("dialog", { name: "Comment", exact: true });
  await expect(draft.getByTestId("comment-composer")).toBeInViewport();
  await expect(draft.getByTestId("comment-anchor")).toHaveText("Slide 2 · +18%");
  await draft.getByTestId("comment-text").fill("Measure it against Q3");
  await draft.getByTestId("comment-send-agent").click();
  await expect(draft).toBeHidden();

  const pin = app.getByTestId("comment-pin");
  await expect(pin).toHaveAttribute("aria-label", "1 comment, answered");
  await expect(app.getByTestId("artifact-comment")).toHaveText("1Comment");
  await pin.click();
  const comments = app.getByRole("dialog", { name: "Slide 2 · +18%" });
  await expect(comments.getByTestId("comment-thread")).toBeInViewport();
  await expect(comments.getByTestId("comment-answer")).toContainText("Revenue is measured against Q3 now.");
  await comments.getByTestId("comment-show-live").click();
  await expect(app.getByTestId("artifact-version")).toHaveText("v2");
  await app.keyboard.press("Escape");
  await expect(comments).toBeHidden();
  await expect(app.getByTestId("slide").nth(1)).toContainText("against $1.17M in Q3");

  await app.getByTestId("artifact-versions-open").click();
  const versions = app.getByRole("dialog", { name: "Versions" }).getByTestId("artifact-version-row");
  await expect(versions).toHaveCount(2);
  await expect(versions.first()).toContainText("Measured against Q3");
});
