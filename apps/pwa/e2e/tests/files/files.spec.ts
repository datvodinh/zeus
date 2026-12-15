// A project's Files at Mac width (the iPhone's Files, in the Overview's Files tab): Recent, the folders, live; the
// viewer, rename and move; a delete for good; search by name and by line. The project has a repository, so git keeps
// the history: no Versions, no Recently Deleted and no conflict copies.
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
const more = async (app: Page, item: string) => {
  await app.getByTestId("file-more").click();
  await app.getByTestId(item).click();
};

test("Files lists Recent, the folders in order and stays live; files open in the viewer with rename and move", async ({
  app,
  broker,
}) => {
  const p = await seed(broker);
  await app.goto(`${broker.url}/p/${p}/files`);
  const pane = app.getByTestId("pane");
  const root = pane.getByTestId("files-root");
  await expect(root).toBeVisible();
  await expect(root.locator(".mh").first()).toHaveText("Recent");
  await expect(root.locator(".fgrp").first()).toContainText("stripe-dashboard.png");
  const folders = root.locator(".fgrp").nth(1).getByTestId("file-folder");
  await expect(folders).toHaveText([/Outputs/, /Uploads/, /invoices/, /Memory/]);
  await expect(pane.getByTestId("files-deleted")).toHaveCount(0);

  // A new file appears at once, in Recent.
  await broker.upload(p, "fresh-notes.md", { text: "# Fresh\n" });
  await expect(root.locator(".fgrp").first()).toContainText("fresh-notes.md");

  // The viewer: Markdown, text, an image and a PDF, each over the window.
  await folders.filter({ hasText: "Outputs" }).click();
  await expect(pane.getByTestId("files-folder")).toBeVisible();
  await row(app, "currency-fix-plan.md").click();
  await expect(viewer(app).getByTestId("file-markdown")).toContainText("Currency fix plan");
  await expect(app.getByTestId("file-status")).toContainText("Coordinator · Outputs · v2");
  await app.getByTestId("file-more").click();
  await expect(app.getByTestId("file-rename")).toBeVisible();
  await expect(app.getByTestId("file-versions")).toHaveCount(0);
  await app.keyboard.press("Escape");
  await expect(app.getByTestId("file-more-menu")).toHaveCount(0);
  await app.keyboard.press("Escape");
  await expect(viewer(app)).toHaveCount(0);
  await expect(viewer(app)).toHaveCount(0);

  await row(app, "refunds.csv").click();
  await expect(viewer(app).getByTestId("file-text")).toContainText("Acme,812.40");
  await more(app, "file-rename");
  await app.getByTestId("file-rename-field").fill("refunds-october.csv");
  await app.getByTestId("file-rename-save").click();
  await expect(app.getByTestId("toast")).toHaveText("Renamed");
  await more(app, "file-move");
  await app
    .getByTestId("file-move-to")
    .filter({ hasText: /^invoices$/ })
    .click();
  await expect(app.getByTestId("toast")).toHaveText("Moved");
  await expect(app.getByTestId("file-status")).toContainText("invoices");
  await expect
    .poll(async () => (await broker.files(p)).some((f) => f.path === "invoices/refunds-october.csv"))
    .toBe(true);
  await app.getByTestId("file-close").click();

  await pane.getByRole("button", { name: "Up" }).click();
  await row(app, "stripe-dashboard.png").click();
  await expect(viewer(app).getByTestId("file-image").locator("img")).toBeVisible();
  await app.keyboard.press("Escape");
  await broker.upload(p, "receipt.pdf", { text: "%PDF-1.4\n%%EOF\n" });
  await row(app, "receipt.pdf").click();
  await expect(viewer(app).getByTestId("file-pdf")).toBeVisible();
  await app.getByTestId("file-close").click();
});

test("Delete is for good; a later write wins with no conflict copy; Memory is read only", async ({
  app,
  broker,
}) => {
  const p = await seed(broker);
  await app.goto(`${broker.url}/p/${p}/files`);
  const pane = app.getByTestId("pane");
  await pane.getByTestId("file-folder").filter({ hasText: "invoices" }).click();
  await expect(pane.getByTestId("file-conflict")).toHaveCount(0);
  await row(app, "totals.md").click();
  await expect(viewer(app)).toContainText("Total 2,140.81");
  await app.getByTestId("file-close").click();

  await row(app, "october.md").click();
  await more(app, "file-delete");
  await expect(viewer(app)).toHaveCount(0);
  await expect(app.getByTestId("toast")).toHaveText("Deleted");
  await expect
    .poll(async () => (await broker.files(p)).some((f) => f.path === "invoices/october.md"))
    .toBe(false);
  await pane.getByRole("button", { name: "Up" }).click();
  await expect(pane.getByTestId("files-deleted")).toHaveCount(0);

  await pane.getByTestId("file-folder").filter({ hasText: "Memory" }).click();
  await expect(pane.getByTestId("files-folder")).toContainText("Read only");
  await pane.getByRole("button", { name: /Rules/ }).click();
  await app.getByTestId("file-more").click();
  await expect(app.getByTestId("file-download")).toBeVisible();
  await expect(app.getByTestId("file-delete")).toHaveCount(0);
  await expect(app.getByTestId("file-rename")).toHaveCount(0);
});

test("search finds names and lines; a line opens the file there; backspacing the token searches every project", async ({
  app,
  broker,
}) => {
  const asked: string[] = [];
  app.on("websocket", (ws) =>
    ws.on("framesent", (f) => {
      if (String(f.payload).includes("filesSearch")) asked.push(String(f.payload));
    }),
  );
  const p = await seed(broker);
  await app.goto(`${broker.url}/p/${p}/files`);
  const pane = app.getByTestId("pane");
  await pane.getByTestId("files-search").click();
  await expect(pane.getByTestId("search-token")).toHaveText("Billing web");
  const field = pane.getByTestId("file-search").getByRole("textbox", { name: "Search" });
  await field.fill("refunds");
  await expect(pane.getByTestId("search-file").filter({ hasText: "refunds.csv" })).toContainText("Outputs");
  await field.fill("acct");
  const line = pane.getByTestId("search-file-line").filter({ hasText: "currency-fix-plan.md" });
  await expect(line).toContainText("Outputs · line 6");
  await expect(line.locator("b")).toHaveText("acct");
  await line.click();
  await expect(viewer(app).getByTestId("file-markdown")).toContainText("Currency fix plan");
  await expect(viewer(app).locator(".at")).toContainText("acct_1Nx");

  // Ask in Chat: the file goes on the composer and with the next message.
  await app.getByTestId("file-ask").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));
  await expect(app.getByTestId("tray-item")).toContainText("currency-fix-plan.md");
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("Check this plan");
  await box.press("Enter");
  await expect(app.getByTestId("sent-file").filter({ hasText: "currency-fix-plan.md" })).toBeVisible({
    timeout: 30_000,
  });
  await expect(app.getByTestId("composer-tray")).toHaveCount(0);

  // Backspacing the token asks every project (the broker's answer across computers is a gap, gaps.md).
  await app.goto(`${broker.url}/p/${p}/files`);
  await pane.getByTestId("files-search").click();
  await field.press("Backspace");
  await expect(pane.getByTestId("search-token")).toHaveCount(0);
  await field.fill("invoice");
  await expect.poll(() => asked.at(-1) ?? "").toContain('"filesSearch":{"query":"invoice","limit":20}');
});
