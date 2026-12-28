// Uploads on a wide window: the plus of a project's Files, the message box's Upload a File and Project Files, dropping
// files on the chat; a message waits until its uploads are done, and a failed upload tries again from its picture.
import { expect, test } from "../../support/stack.ts";

const text = (name: string, body = "hello") => ({ name, mimeType: "text/plain", buffer: Buffer.from(body) });

function gate(): { held: Promise<void>; release: () => void } {
  const open: (() => void)[] = [];
  const held = new Promise<void>((r) => {
    open.push(r);
  });
  return { held, release: () => open.forEach((r) => r()) };
}

test("Add a File puts files straight into the project", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}/files`);
  const pane = app.getByTestId("pane");
  const folders = pane.getByTestId("files-root").getByTestId("file-folder");
  await expect(folders).toHaveText([/^Memory/]);
  await expect(pane.getByTestId("file-recent")).toHaveCount(0);
  const chooser = app.waitForEvent("filechooser");
  await pane.getByTestId("add-file").click();
  await (await chooser).setFiles([text("brief.txt"), text("notes.txt")]);
  await expect(folders).toHaveText([/^From you.*2 files$/, /^Memory/]);
  await expect(pane.getByTestId("file-recent")).toHaveCount(2);
  await folders.first().click();
  await pane.getByTestId("files-folder").getByTestId("file-folder").click();
  await expect(pane.getByTestId("file-row").filter({ hasText: "brief.txt" })).toBeVisible();
  await expect(pane.getByTestId("file-row").filter({ hasText: "notes.txt" })).toBeVisible();
  await expect
    .poll(async () => (await broker.files(p)).filter((f) => f.path.startsWith("uploads/")).length)
    .toBe(2);
});

test("the message box's plus uploads at once; the message waits, then goes with its files", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  const { held, release } = gate();
  await app.route("**/v1/files/*/upload?*", async (route) => {
    await held;
    await route.continue();
  });
  await app.getByTestId("composer-plus").click();
  const chooser = app.waitForEvent("filechooser");
  await app.getByTestId("attach-upload").click();
  await (await chooser).setFiles([text("brief.txt")]);
  await expect(app.getByTestId("tray-uploading")).toContainText("brief.txt");
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("Here is the brief");
  await box.press("Enter");
  const pending = app.getByTestId("pending-message");
  await expect(pending).toContainText("Here is the brief");
  await expect(pending).toContainText("Uploading");
  await expect(box).toHaveValue("");
  release();
  await expect(pending).toHaveCount(0);
  await expect(app.getByTestId("sent-file").filter({ hasText: "brief.txt" })).toBeVisible();
  await expect(app.getByTestId("you-message").filter({ hasText: "Here is the brief" })).toBeVisible();
  await app.unroute("**/v1/files/*/upload?*");

  // Project Files: a file already in the project goes by its path.
  await app.getByTestId("composer-plus").click();
  await app.getByTestId("attach-project-files").click();
  const picks = app.getByTestId("pick-sheet");
  await picks.getByTestId("file-folder").filter({ hasText: "From you" }).click();
  await picks.getByTestId("file-folder").first().click();
  await picks.getByTestId("file-row").filter({ hasText: "brief.txt" }).click();
  await expect(picks).toHaveCount(0);
  await expect(app.getByTestId("tray-item")).toContainText("brief.txt");
  await app.getByRole("button", { name: "Send" }).click();
  await expect(app.getByTestId("sent-file").filter({ hasText: "brief.txt" })).toHaveCount(2);
});

test("a refused upload shows it failed, sends nothing, and tries again when pressed; dropping files adds them", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  await app.route("**/v1/files/*/upload?*", (route) => route.fulfill({ status: 413, body: "too big" }));
  const drop = await app.evaluateHandle(() => {
    const dt = new DataTransfer();
    dt.items.add(new File(["hello"], "dropped.txt", { type: "text/plain" }));
    return dt;
  });
  await app.getByTestId("chat-drop").dispatchEvent("dragover", { dataTransfer: drop });
  await app.getByTestId("chat-drop").dispatchEvent("drop", { dataTransfer: drop });
  await expect(app.getByTestId("tray-failed")).toContainText("dropped.txt");
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("With the file");
  await box.press("Enter");
  await expect(app.getByTestId("toast")).toHaveText("Files are up to 25 MB");
  await expect(box).toHaveValue("With the file");
  await expect(app.getByTestId("pending-message")).toHaveCount(0);
  await expect(app.getByTestId("tray-failed")).toBeVisible();
  expect((await broker.files(p)).some((f) => f.path.includes("dropped.txt"))).toBe(false);

  await app.unroute("**/v1/files/*/upload?*");
  await app.getByTestId("tray-retry").click();
  await expect(app.getByTestId("tray-item")).toContainText("dropped.txt");
  await box.press("Enter");
  await expect(app.getByTestId("sent-file").filter({ hasText: "dropped.txt" })).toBeVisible();
});
