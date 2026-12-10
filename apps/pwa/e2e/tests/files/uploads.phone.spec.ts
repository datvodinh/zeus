// Uploads at phone width: Add File, the Overview's plus on Files, and the composer's plus with a picture.
import { expect, test } from "../../support/stack.ts";

const png = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
);

test("Add File and the composer's Upload File upload at once; the picture goes with the message", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("open-threads").click();
  await app.getByTestId("overview-files").click();
  await expect(app.getByTestId("title")).toHaveText("Overview");
  await expect(app.getByTestId("files-root")).toBeVisible();
  const chooser = app.waitForEvent("filechooser");
  await app.getByTestId("add-file").click();
  await (await chooser).setFiles([{ name: "brief.txt", mimeType: "text/plain", buffer: Buffer.from("hi") }]);
  await expect(app.getByTestId("files-root").locator(".fgrp").first()).toContainText("brief.txt");

  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("composer-plus").click();
  const pick = app.waitForEvent("filechooser");
  await app.getByTestId("attach-upload").click();
  await (await pick).setFiles([{ name: "shot.png", mimeType: "image/png", buffer: png }]);
  await expect(app.getByTestId("tray-item")).toBeVisible();
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("See the shot");
  await box.press("Enter");
  await expect(app.getByTestId("sent-image")).toBeVisible({ timeout: 30_000 });
  await app.getByTestId("sent-image").click();
  await expect(app.getByTestId("file-viewer").getByTestId("file-image")).toBeVisible();
  await expect(app.getByTestId("file-ask")).toBeVisible();
});
