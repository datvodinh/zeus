// A project's Files beside its chat: the folders, live, a file open beside the chat with rename and move, a delete for
// good, search by name and by line. The project has a repository, so git keeps the history: no versions, no Recently
// Deleted and no conflict copies.
import type { Page } from "@playwright/test";
import { files } from "../../support/scenarios.ts";
import { type Broker, expect, test } from "../../support/stack.ts";

async function seed(broker: Broker): Promise<string> {
  const p = await broker.project("Billing web");
  await broker.coordinator(files);
  await broker.do({ chatSend: { project: p, text: "seed files" } });
  await expect
    .poll(async () => (await broker.files(p)).find((f) => f.path === "invoices/totals.md")?.version, {
      timeout: 60_000,
    })
    .toBe(2);
  await broker.upload(p, "stripe-dashboard.png", { w: 640, h: 400 });
  return p;
}

const row = (app: Page, name: string) => app.getByTestId("pane").locator(`[data-path$="${name}"]`).first();
const viewer = (app: Page) => app.getByTestId("file-viewer");
const folder = (app: Page, name: string) =>
  app.getByTestId("pane").getByTestId("file-folder").filter({ hasText: name });
const uploads = async (app: Page) => {
  await folder(app, "From you").click();
  await app.getByTestId("pane").getByTestId("files-folder").getByTestId("file-folder").click();
};
const more = async (app: Page, item: string) => {
  await app.getByTestId("file-more").click();
  await app.getByTestId(item).click();
};

test("Files opens on the folders, a folder is live with the newest first; a file opens beside the chat with rename and move", async ({
  app,
  broker,
}) => {
  const p = await seed(broker);
  await app.goto(`${broker.url}/p/${p}/files`);
  const pane = app.getByTestId("pane");
  await expect(pane.getByTestId("files-root").getByTestId("file-folder")).toHaveText([
    /From agents/,
    /From you/,
    /invoices/,
    /Memory/,
  ]);
  await expect(pane.getByTestId("files-deleted")).toHaveCount(0);
  await expect(pane.getByTestId("file-recent")).toHaveCount(4);
  await expect(pane.getByTestId("file-recent").first()).toContainText("stripe-dashboard.png");
  await uploads(app);
  const made = pane.getByTestId("files-folder").getByTestId("file-row");
  await expect(made.first()).toContainText("stripe-dashboard.png");
  await broker.upload(p, "fresh-notes.md", { text: "# Fresh\n" });
  await expect(made.first()).toContainText("fresh-notes.md");
  await pane.getByTestId("back").click();
  await pane.getByTestId("back").click();
  await expect(pane.getByTestId("file-recent").first()).toContainText("fresh-notes.md");

  // Markdown, a table, a picture and a PDF, each beside the chat.
  await folder(app, "From agents").click();
  await row(app, "currency-fix-plan.md").click();
  await expect(viewer(app).getByTestId("file-markdown")).toContainText("Currency fix plan");
  await expect(viewer(app)).toContainText("v2, Billing web");
  await app.getByTestId("file-more").click();
  await expect(app.getByTestId("file-rename")).toBeVisible();
  await expect(app.getByTestId("file-versions")).toHaveCount(0);
  await app.keyboard.press("Escape");
  await viewer(app).getByTestId("back").click();
  await expect(viewer(app)).toHaveCount(0);

  await row(app, "refunds.csv").click();
  await expect(viewer(app).getByTestId("file-table")).toContainText("812.40");
  await more(app, "file-rename");
  await app.getByTestId("file-rename-field").fill("refunds-october.csv");
  await app.keyboard.press("Enter");
  await expect(app.getByTestId("toast")).toContainText("Renamed");
  await expect(viewer(app).getByTestId("title")).toHaveText("refunds-october.csv");
  await more(app, "file-move");
  await app
    .getByTestId("file-move-to")
    .filter({ hasText: /^invoices$/ })
    .click();
  await expect(app.getByTestId("toast")).toContainText("Moved to invoices");
  await expect
    .poll(async () => (await broker.files(p)).some((f) => f.path === "invoices/refunds-october.csv"))
    .toBe(true);

  await app.goto(`${broker.url}/p/${p}/files`);
  await uploads(app);
  await row(app, "stripe-dashboard.png").click();
  await expect(viewer(app).getByTestId("file-image").locator("img")).toBeVisible();
  await viewer(app).getByTestId("back").click();
  await broker.upload(p, "receipt.pdf", { text: "%PDF-1.4\n%%EOF\n" });
  await row(app, "receipt.pdf").click();
  await expect(viewer(app).getByTestId("file-pdf")).toBeVisible();
});

test("Delete is for good once Undo has gone; a later write wins with no conflict copy; Memory is read only", async ({
  app,
  broker,
}) => {
  const p = await seed(broker);
  await app.goto(`${broker.url}/p/${p}/files/all/invoices`);
  const pane = app.getByTestId("pane");
  await expect(row(app, "totals.md")).toBeVisible();
  await expect(pane.getByTestId("file-conflict")).toHaveCount(0);
  await row(app, "totals.md").click();
  await expect(viewer(app)).toContainText("Total 2,140.81");
  await viewer(app).getByTestId("back").click();

  await row(app, "october.md").click();
  await more(app, "file-delete");
  await expect(viewer(app)).toHaveCount(0);
  await expect(app.getByTestId("toast")).toContainText("Deleted");
  await expect(row(app, "october.md")).toHaveCount(0);
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await expect(row(app, "october.md")).toBeVisible();
  await app.evaluate(() => localStorage.setItem("e2eUndoSeconds", "0.5"));
  await row(app, "october.md").click({ button: "right" });
  await app.getByTestId("hold-delete-file").click();
  await expect(row(app, "october.md")).toHaveCount(0);
  await expect
    .poll(async () => (await broker.files(p)).some((f) => f.path === "invoices/october.md"))
    .toBe(false);

  await app.goto(`${broker.url}/p/${p}/files`);
  await folder(app, "Memory").click();
  await expect(pane.getByTestId("files-folder")).toBeVisible();
  await expect(pane.getByTestId("add-file")).toHaveCount(0);
  await pane.getByRole("button", { name: /Rules/ }).click();
  await app.getByTestId("file-more").click();
  await expect(app.getByTestId("file-download")).toBeVisible();
  await expect(app.getByTestId("file-delete")).toHaveCount(0);
  await expect(app.getByTestId("file-rename")).toHaveCount(0);
});

test("search finds names and lines, a line opens the file there, and what you ask beside it goes with the file", async ({
  app,
  broker,
}) => {
  const p = await seed(broker);
  // The search field shows once there is more than a glance's worth.
  for (const n of [1, 2, 3, 4, 5]) await broker.upload(p, `note-${n}.txt`, { text: `Note ${n}\n` });
  await app.goto(`${broker.url}/p/${p}/files`);
  const pane = app.getByTestId("pane");
  const field = pane.getByTestId("files-search");
  await field.fill("refunds");
  await expect(pane.getByTestId("search-file").filter({ hasText: "refunds.csv" })).toContainText(
    "From agents",
  );
  await field.fill("acct");
  const line = pane.getByTestId("search-file-line").filter({ hasText: "currency-fix-plan.md" });
  await expect(line).toContainText("line 6");
  await expect(line.locator("b.hit")).toHaveText("acct");
  await line.click();
  await expect(viewer(app).getByTestId("file-markdown")).toContainText("Currency fix plan");
  await expect(viewer(app).locator(".at")).toContainText("acct_1Nx");

  const box = app.getByRole("textbox", { name: "Ask about it" });
  await box.fill("Check this plan");
  await box.press("Enter");
  await expect(app.getByTestId("sent-file").filter({ hasText: "currency-fix-plan.md" })).toBeVisible({
    timeout: 30_000,
  });
  await expect(app.getByTestId("you-message").filter({ hasText: "Check this plan" })).toBeVisible();
  await expect(viewer(app)).toBeVisible();
});
