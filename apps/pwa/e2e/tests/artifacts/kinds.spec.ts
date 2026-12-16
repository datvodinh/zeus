// The kinds every app draws (docs/product/artifacts.md, Kinds): a worker thread publishes a deck, a chart, a diagram,
// a table and media, and the viewer draws each from the core's view of its file. A comment sent to the agent wakes
// the thread, which publishes the change and answers; the pin turns to a check and Show brings the new version.
import { expect, startThread, test } from "../../support/stack.ts";

const coordinator = JSON.stringify({
  rules: [
    {
      match: ["chat.message", "start: "],
      steps: [
        {
          mcp: "start_thread",
          args: { title: "{{env.text}}", goal: "{{env.text}}", needs: { kind: "code" } },
        },
      ],
    },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

const revenue = (text: string) => ({
  id: "revenue",
  eyebrow: "Revenue, Q4",
  title: "+18%",
  text,
  chart: {
    type: "bar",
    labels: ["Q2", "Q3", "Q4"],
    series: [{ values: [1.1, 1.17, 1.3] }],
    prefix: "$",
    suffix: "M",
  },
});
const deck = (text: string) => ({
  slides: [
    {
      id: "cover",
      eyebrow: "Billing web",
      title: "Q4 plan",
      subtitle: "Pricing and revenue for the quarter",
    },
    revenue(text),
    {
      id: "tiers",
      title: "Three tiers",
      columns: [
        { title: "Starter", value: "$0", text: "For one person" },
        { title: "Team", value: "$12", text: "A seat a month" },
        { title: "Business", value: "$29", text: "With SSO and audit" },
      ],
    },
    {
      id: "next",
      title: "What changes",
      points: ["Annual plans get two months free", "Seats bill by the day"],
    },
  ],
});
const chart = {
  type: "line",
  title: "Weekly signups",
  caption: "The last eight weeks",
  labels: ["W1", "W2", "W3", "W4", "W5", "W6", "W7", "W8"],
  series: [
    { name: "Web", values: [120, 135, 150, 149, 170, 182, 190, 214] },
    { name: "iPhone", values: [80, 84, 90, 101, 99, 120, 131, 140] },
  ],
};
const diagram = {
  title: "Refund flow",
  nodes: [
    { id: "ask", label: "Refund asked", shape: "round" },
    { id: "days", label: "Under 30 days?", shape: "diamond" },
    { id: "auto", label: "Refund at once" },
    { id: "review", label: "Support reviews it" },
  ],
  edges: [
    { from: "ask", to: "days" },
    { from: "days", to: "auto", label: "yes" },
    { from: "days", to: "review", label: "no" },
  ],
};
const table = [
  "Region,Customers,Revenue",
  "North,1204,412000",
  "South,980,356500",
  "East,1530,498200",
  "West,760,251900",
];
const media = {
  title: "Launch shots",
  items: [{ id: "hero", file: "hero.png", caption: "The new pricing page" }],
};
// A 160 x 90 picture: a light box on two dark bands.
const png =
  "iVBORw0KGgoAAAANSUhEUgAAAKAAAABaCAIAAACwpMoFAAAAzklEQVR42u3RsQkAIAwAQccQXMXO/ccJtq4gNgFz8BP8td6HPq5ZAFiABViABViABRiwAAuwAAuwAAswYAEWYAEWYAEWYAEGLMBvRexSAQYMGDBgwIABAwYMGDBgwIABAwYMGDBgwIABAwYMGDBgwIABAwYMuAbwnCulasBZnwEDBgwYMGDAgAEDBgwYMGDAgAEDBgwYMGDAgAEDBgwYMGDAgAEDBlwDWIAFWIABuwBYgAVYgAVYgAUYsAALsAALsAALMGABFmABFmAB1k0HF9JjJ0LSqNsAAAAASUVORK5CYII=";

const write = (path: string, text: string) => `printf '%s\\n' '${text.replaceAll("'", "'\\''")}' > ${path}`;
const json = (path: string, v: unknown) => write(path, JSON.stringify(v));
const bash = (command: string) => ({ tool: "Bash", input: { command, description: "Draft" } });
const publish = (path: string, kind: string, title: string) => ({
  mcp: "artifact_publish",
  args: { path, kind, title },
});
const writeDeck = (text: string) =>
  bash(`mkdir -p artifacts/q4 && ${json("artifacts/q4/deck.json", deck(text))}`);

const worker = JSON.stringify({
  rules: [
    {
      match: ["commented on your artifact"],
      capture: { comment: "\\(comment ([^)]+)\\)" },
      steps: [
        writeDeck("$1.30M against $1.17M in Q3"),
        {
          mcp: "artifact_publish",
          args: { path: "artifacts/q4", kind: "deck", artifact: "q4", base: 1, note: "Measured against Q3" },
        },
        {
          mcp: "artifact_reply",
          args: { comment: "{{var.comment}}", text: "Revenue is measured against Q3 now." },
        },
        { text: "Answered the comment." },
      ],
    },
    {
      match: ["start: deck"],
      steps: [
        writeDeck("$1.30M against $1.10M in Q2"),
        publish("artifacts/q4", "deck", "Q4 plan"),
        { text: "Done." },
      ],
    },
    {
      match: ["start: kinds"],
      steps: [
        writeDeck("$1.30M against $1.10M in Q2"),
        bash(
          [
            "mkdir -p artifacts/revenue artifacts/refunds artifacts/regions artifacts/shots",
            json("artifacts/revenue/chart.json", chart),
            json("artifacts/refunds/diagram.json", diagram),
            write("artifacts/regions/table.csv", table.join("\n")),
            json("artifacts/shots/media.json", media),
            `printf '%s' '${png}' | base64 -d > artifacts/shots/hero.png`,
          ].join(" && "),
        ),
        publish("artifacts/q4", "deck", "Q4 plan"),
        publish("artifacts/revenue", "chart", "Weekly signups"),
        publish("artifacts/refunds", "diagram", "Refund flow"),
        publish("artifacts/regions", "table", "Regions"),
        publish("artifacts/shots", "media", "Launch shots"),
        { text: "Published the kinds." },
      ],
    },
  ],
});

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
