// Uploads at phone width: the plus of a project's Files, and the message box's plus with a picture.
import { expect, test } from "../../support/stack.ts";

const png = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
);

test("Add a File and the message box's Upload a File upload at once; the picture goes with the message", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("open-threads").tap();
  await app.getByTestId("overview-files").tap();
  await expect(app.getByTestId("overview").getByTestId("title")).toHaveText("Billing web");
  const chooser = app.waitForEvent("filechooser");
  await app.getByTestId("add-file").tap();
  await (await chooser).setFiles([{ name: "brief.txt", mimeType: "text/plain", buffer: Buffer.from("hi") }]);
  const root = app.getByTestId("files-root");
  await expect(root.getByTestId("file-folder")).toHaveText([/^From you.*1 file$/, /^Memory/]);
  await expect(root.getByTestId("file-recent")).toContainText("brief.txt");

  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("composer-plus").tap();
  const pick = app.waitForEvent("filechooser");
  await app.getByTestId("attach-upload").tap();
  await (await pick).setFiles([{ name: "shot.png", mimeType: "image/png", buffer: png }]);
  await expect(app.getByTestId("tray-item")).toBeVisible();
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("See the shot");
  await box.press("Enter");
  await expect(app.getByTestId("sent-image")).toBeVisible({ timeout: 30_000 });
  await app.getByTestId("sent-image").tap();
  await expect(app.getByTestId("file-viewer").getByTestId("file-image")).toBeVisible();
  await expect(app.getByTestId("file-viewer").getByRole("textbox", { name: "Ask about it" })).toBeVisible();
});
