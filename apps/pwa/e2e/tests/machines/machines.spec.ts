import { hostname } from "node:os";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("Add a Machine: command, the machine checks in, approve it, it shows as free", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines`);
  await expect(app.getByTestId("machine-card")).toHaveCount(0);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "build-mac");
  const host = hostname();
  await expect(app.getByTestId("add-machine-sheet")).toContainText(host);
  await expect(app.getByTestId("approve-agents")).toHaveText("AgentsAll");
  await app.getByTestId("approve-agents").click();
  await expect(app.getByTestId("approve-agents-page")).toBeVisible();
  await expect(app.getByTestId("approve-add")).toBeInViewport();
  await app.getByTestId("sheet-back").click();
  await expect(app.getByTestId("approve-machine")).toBeVisible();
  // The owner's passkey is on the stack's side, not in this browser: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  await app.getByTestId("approve-add").click();
  await expect(app.getByTestId("approve-machine")).toHaveCount(0);
  await app.getByTestId("pair-done").click();
  const card = app.getByTestId("machine-card").filter({ hasText: host });
  await expect(card.getByTestId("machine-line")).toHaveText("Free");
});

test("Reject a machine that checks in, and it never shows", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines`);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "stranger");
  await expect(app.getByTestId("approve-machine")).toBeVisible();
  await app.getByTestId("reject").click();
  await app.getByTestId("add-machine-sheet").getByTestId("sheet-close").click();
  // The coordinator's computer the first project is on stays; the stranger never shows.
  await expect(app.getByTestId("machine-card").filter({ hasText: "stranger" })).toHaveCount(0);
  const ms = await broker.do<{ machines: { machines?: { name: string; status: string }[] } }>({
    machineList: {},
  });
  const stranger = (ms.machines.machines ?? []).filter((m) => m.name === "stranger");
  expect(stranger.every((m) => m.status === "revoked")).toBe(true);
});

test("machine detail: what it works on, its scripts, remove it", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  const id = await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: slow job");
  await app.goto(`${broker.url}/machines`);
  const card = app.getByTestId("machine-card").filter({ hasText: "linux-02" });
  await expect(card.getByTestId("machine-line")).toHaveText("start: slow job");
  await expect(card.getByRole("img", { name: "At work" })).toBeVisible();
  await card.click();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}$`));
  const d = app.getByTestId("machine-detail");
  await expect(d.getByTestId("machine-threads")).toContainText("start: slow job");
  await expect(d.getByTestId("machine-threads")).toContainText("Billing web");
  // A machine that runs only code has no screen to open.
  await expect(d.getByTestId("machine-screen")).toHaveCount(0);
  await d.getByTestId("machine-agents").click();
  await expect(app.getByTestId("machine-signins")).toContainText("Claude Code");
  await app.getByTestId("machine-signins").getByTestId("back").click();

  // Scripts: whether it can sandbox them, and your choice to let them run outside the sandbox.
  await d.getByTestId("machine-more").click();
  await app.getByTestId("machine-details").click();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}/details$`));
  await expect(app.getByTestId("machine-sandbox")).toContainText(/Available|Not on this machine/);
  const host = app.getByRole("switch", { name: "Run outside the sandbox" });
  await expect(host).toHaveAttribute("aria-checked", "false");
  await host.click();
  await expect(app.getByRole("dialog")).toContainText("Let scripts run outside the sandbox?");
  await app.getByTestId("outside-sheet").getByTestId("sheet-close").click();
  await expect(host).toHaveAttribute("aria-checked", "false");
  await host.click();
  // The owner's passkey is on the stack's side, not in this browser: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  await app.getByTestId("outside-continue").click();
  await expect(app.getByTestId("outside-sheet")).toHaveCount(0);
  await expect(host).toHaveAttribute("aria-checked", "true");
  const after = await broker.do<{ machines: { machines?: { id: string; hostScripts?: boolean }[] } }>({
    machineList: {},
  });
  expect(after.machines.machines?.find((m) => m.id === id)?.hostScripts).toBe(true);
  await app.reload();
  await expect(app.getByRole("switch", { name: "Run outside the sandbox" })).toHaveAttribute(
    "aria-checked",
    "true",
  );

  await app.getByTestId("machine-about").getByTestId("back").click();
  await d.getByTestId("machine-more").click();
  await app.getByTestId("remove").click();
  await app.getByTestId("remove-confirm").click();
  await expect(app).toHaveURL(/\/machines$/);
  // Only the computer that runs the coordinator is left.
  await expect(card).toHaveCount(0);
  await expect(app.getByTestId("machine-card")).toHaveCount(1);
  // The thread it was running loses its machine and waits.
  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(app.getByTestId("threads-grid")).toContainText("No machine fits", { timeout: 20_000 });
});
