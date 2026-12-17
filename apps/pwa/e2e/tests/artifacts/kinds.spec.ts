// The kinds every app draws (docs/product/artifacts.md, Kinds): a worker thread publishes a deck, a chart, a diagram,
// a table and media, and the viewer draws each from the core's view of its file. A comment sent to the agent wakes
// the thread, which publishes the change and answers; the pin turns to a check and Show brings the new version.
import { coordinator, worker } from "../../support/kinds.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("each kind a thread published is drawn by the app from the core's view of its file", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-01", worker, [], false, [], ["claude-code"]);
  const pane = app.getByTestId("pane");
  await startThread(app, broker, p, "start: kinds");
  await expect(pane.getByTestId("artifact-card")).toHaveCount(5);
  const open = (name: string) => app.goto(`${broker.url}/p/${p}/artifacts/${name}`);

  await open("q4");
  const slides = pane.getByTestId("artifact-deck").getByTestId("slide");
  await expect(slides).toHaveCount(4);
  await expect(pane.locator(".kline1")).toHaveText([
    "1 · Q4 plan",
    "2 · +18%",
    "3 · Three tiers",
    "4 · What changes",
  ]);
  await expect(slides.nth(1).locator("rect.kchbar")).toHaveCount(3);
  await expect(slides.nth(1).locator(".ktick").last()).toHaveText(/^\$[\d.]+M$/);
  await expect(slides.nth(2).locator(".kslcol b")).toHaveText(["$0", "$12", "$29"]);

  await open("revenue");
  const lines = pane.getByTestId("artifact-chart");
  await expect(lines.locator("h2")).toHaveText("Weekly signups");
  await expect(lines.locator("polyline.kline")).toHaveCount(2);
  await expect(lines.locator(".klegend li")).toHaveText(["Web", "iPhone"]);

  await open("refunds");
  const flow = pane.getByTestId("artifact-diagram");
  await expect(flow.locator(".knode")).toHaveCount(4);
  await expect(flow.locator("path.kedge")).toHaveCount(3);
  await expect(flow.locator(".kelabel")).toHaveText(["yes", "no"]);

  await open("regions");
  const rows = pane.getByTestId("artifact-table");
  await expect(rows.getByRole("row")).toHaveCount(5);
  await expect(rows.getByRole("columnheader", { name: "Revenue" })).toHaveClass("num");

  await open("shots");
  const hero = pane.getByTestId("artifact-media").getByRole("img", { name: "The new pricing page" });
  await expect(hero).toHaveJSProperty("naturalWidth", 160);
});

test("a comment sent to the agent wakes the thread, which publishes the change and answers it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-01", worker, [], false, [], ["claude-code"]);
  const pane = app.getByTestId("pane");
  await startThread(app, broker, p, "start: deck");
  await expect(pane.getByTestId("artifact-card")).toHaveText("Q4 planDeck · v1");
  await app.goto(`${broker.url}/p/${p}/artifacts/q4`);

  await pane.getByTestId("artifact-comment").click();
  await expect(pane.getByTestId("artifact-picking")).toContainText("Click a slide to comment");
  await pane.getByRole("button", { name: "Comment on Slide 2 · +18%" }).click();
  const inline = pane.getByTestId("artifact-inline");
  await expect(inline.getByTestId("comment-anchor")).toHaveText("Slide 2 · +18%");
  await inline.getByTestId("comment-text").fill("Measure it against Q3");
  await inline.getByTestId("comment-send-agent").click();

  const pin = pane.getByTestId("comment-pin");
  await expect(pin).toHaveAttribute("aria-label", "1 comment, answered");
  await expect(pane.getByTestId("artifact-updated")).toHaveText("Updated to v2Show");
  await expect(inline.getByTestId("comment-answer")).toContainText("Revenue is measured against Q3 now.");
  await expect(inline.getByText("Addressed in v2")).toBeVisible();
  await inline.getByTestId("comment-show-live").click();
  await expect(pane.getByTestId("artifact-version")).toHaveText("v2");
  await expect(pane.getByTestId("slide").nth(1)).toContainText("against $1.17M in Q3");

  await pane.getByTestId("artifact-cap").click();
  const versions = app.getByTestId("artifact-version-row");
  await expect(versions).toHaveCount(2);
  await expect(versions.first()).toContainText("Measured against Q3");
  await app.keyboard.press("Escape");

  await pane.getByTestId("artifact-thread").click();
  await expect(app.getByText("On Q4 plan · Slide 2 · +18%: Measure it against Q3")).toBeVisible();
});
