import { execFileSync } from "node:child_process";
import { mkdtempSync, realpathSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { type Broker, expect, test, virtualPasskey } from "../../../support/stack.ts";

const pick = (app: Page) => app.getByTestId("setting-editor-pick");

/** What the machine says holds, not only what was chosen. */
async function applied(broker: Broker, id: string, want: { editor?: string; idleMinutes?: number }) {
  await expect
    .poll(async () => {
      const r = await broker.do<{
        machines: { machines: { id: string; settings?: { applied?: typeof want } }[] };
      }>({ machineList: {} });
      return r.machines.machines.find((m) => m.id === id)?.settings?.applied;
    })
    .toMatchObject(want);
}

async function offersEditor(app: Page, broker: Broker, id: string, offers: boolean) {
  await app.goto(`${broker.url}/machines/${id}`);
  await app.getByTestId("machine-more").click();
  await expect(app.getByTestId("machine-details")).toBeVisible();
  await expect(app.getByTestId("hold-edit-machine")).toHaveCount(offers ? 1 : 0);
}

test("an editor turned on from a machine's details opens; off, it is no longer offered", async ({
  page: app,
  context,
  newBroker,
}) => {
  const broker = await newBroker();
  await virtualPasskey(app);
  await app.goto(`${broker.url}/#setup=${broker.setupToken}`);
  await app.getByTestId("claim-passkey").click();
  await app.getByTestId("codes-saved").click();
  await broker.adopt(context);
  await broker.project("Billing web");
  const id = await broker.plainMachine("dev-box");
  await offersEditor(app, broker, id, false);
  await app.getByTestId("machine-details").click();
  await expect(pick(app)).toHaveValue("off");

  await pick(app).selectOption("openvscode-server");
  await expect(app.getByRole("dialog")).toContainText("Turn on the editor?");
  await app.getByTestId("editor-on-sheet").getByTestId("sheet-close").click();
  await expect(pick(app)).toHaveValue("off");

  await pick(app).selectOption("openvscode-server");
  const stepped = app.waitForResponse((r) => r.url().endsWith("/v1/auth/stepup/finish") && r.ok());
  await app.getByTestId("editor-on-continue").click();
  await stepped;
  await expect(app.getByTestId("editor-on-sheet")).toHaveCount(0);
  await expect(pick(app)).toHaveValue("openvscode-server");
  await applied(broker, id, { editor: "openvscode-server" });
  await offersEditor(app, broker, id, true);
  await app.getByTestId("hold-edit-machine").click();
  await expect(app.getByTestId("editor-frame").contentFrame().locator("#name")).toContainText("Fake editor");

  await app.goto(`${broker.url}/machines/${id}/details`);
  await pick(app).selectOption("off");
  await expect(pick(app)).toHaveValue("off");
  await applied(broker, id, { editor: "off" });
  await offersEditor(app, broker, id, false);
});

test("the idle time changes on the page and stays after a reload", async ({ app, broker }) => {
  await broker.project("Billing web");
  const id = await broker.plainMachine("dev-box");
  await app.goto(`${broker.url}/machines/${id}/details`);
  const idle = app.getByTestId("setting-idle-pick");
  await expect(idle).toHaveValue("10");
  await idle.selectOption("30");
  await expect(idle).toHaveValue("30");
  await applied(broker, id, { idleMinutes: 30 });
  await app.reload();
  await expect(idle).toHaveValue("30");
});

test("agent desktops are on where they can run, and a checkout is added and removed", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  const id = await broker.plainMachine("dev-box");
  await app.goto(`${broker.url}/machines/${id}/details`);
  const desktops = app.getByRole("switch", { name: "Agent desktops" });
  await expect(desktops).toHaveAttribute("aria-checked", "true");
  await desktops.click();
  await expect(desktops).toHaveAttribute("aria-checked", "false");

  const folder = mkdtempSync(join(realpathSync(tmpdir()), "checkout-"));
  execFileSync("git", ["init", "-q", folder]);
  execFileSync("git", ["-C", folder, "remote", "add", "origin", "https://github.com/acme/docs.git"]);
  // The owner's passkey is on the stack's side, not in this browser: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  const add = async (path: string) => {
    await app.getByTestId("checkout-add").click();
    await app.getByTestId("checkout-path").fill(path);
    await app.getByTestId("checkout-continue").click();
  };
  await add("src/web");
  await expect(app.getByTestId("checkout-sheet")).toContainText("whole path");
  await app.getByTestId("checkout-sheet").getByTestId("sheet-close").click();
  await add(folder);
  await add("/usr");
  const rows = app.getByTestId("checkout");
  await expect(rows).toHaveCount(2);
  await expect(rows.filter({ hasText: "acme/docs" })).toContainText(folder);
  await expect(rows.filter({ hasText: "/usr" })).toContainText(/another user|no git repository/);
  await app.getByRole("button", { name: "Remove acme/docs" }).click();
  await expect(rows).toHaveCount(1);
});
