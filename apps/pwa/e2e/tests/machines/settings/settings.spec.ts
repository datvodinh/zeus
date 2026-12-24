import type { Page } from "@playwright/test";
import { expect, test, virtualPasskey } from "../../../support/stack.ts";

const pick = (app: Page) => app.getByTestId("setting-editor-pick");

test("an editor turned on from the worker's page opens; off, it is no longer offered", async ({
  page: app,
  context,
  newBroker,
}) => {
  const broker = await newBroker();
  await virtualPasskey(app);
  await app.goto(`${broker.url}/#setup=${broker.setupToken}`);
  await app.getByTestId("welcome").getByRole("button", { name: "Create a Passkey" }).click();
  await app.getByTestId("codes-continue").click();
  await broker.adopt(context);
  await broker.project("Billing web");
  const id = await broker.plainMachine("dev-box");
  await app.goto(`${broker.url}/workers/${id}`);
  await expect(pick(app)).toHaveValue("off");
  await expect(app.getByTestId("machine-editor")).toHaveCount(0);

  await pick(app).selectOption("openvscode-server");
  await expect(app.getByRole("dialog")).toContainText("Turn on the editor on dev-box?");
  await app.getByTestId("editor-on-cancel").click();
  await expect(pick(app)).toHaveValue("off");

  await pick(app).selectOption("openvscode-server");
  const stepped = app.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await app.getByTestId("editor-on-continue").click();
  await stepped;
  await expect(app.getByTestId("editor-on-sheet")).toHaveCount(0);
  await expect(pick(app)).toHaveValue("openvscode-server");
  await app.getByTestId("machine-editor").click();
  await expect(app.getByTestId("editor-frame").contentFrame().locator("#name")).toContainText("Fake editor");

  await app.goto(`${broker.url}/workers/${id}`);
  await pick(app).selectOption("off");
  await expect(app.getByTestId("machine-editor")).toHaveCount(0);
  await expect(pick(app)).toHaveValue("off");
});

test("the idle time changes on the page and stays after a reload", async ({ app, broker }) => {
  await broker.project("Billing web");
  const id = await broker.plainMachine("dev-box");
  await app.goto(`${broker.url}/workers/${id}`);
  const idle = app.getByTestId("setting-idle-pick");
  await expect(idle).toHaveValue("10");
  await idle.selectOption("30");
  await expect(idle).toHaveValue("30");
  // What the worker says holds, not only what was chosen.
  await expect
    .poll(async () => {
      const r = await broker.do<{
        machines: { machines: { id: string; settings?: { applied?: { idleMinutes?: number } } }[] };
      }>({ machineList: {} });
      return r.machines.machines.find((m) => m.id === id)?.settings?.applied?.idleMinutes;
    })
    .toBe(30);
  await app.reload();
  await expect(idle).toHaveValue("30");
});
