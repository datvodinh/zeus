import { hostname } from "node:os";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("Add a Machine: command, the machine checks in, approve it, it shows Ready", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/workers`);
  await expect(app.getByTestId("machine-card")).toHaveCount(0);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "build-mac");
  const host = hostname();
  await expect(app.getByTestId("approve-machine")).toContainText(host);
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
  await expect(card).toContainText("Idle");
});

test("Reject a machine that checks in, and it never shows", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/workers`);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "stranger");
  await expect(app.getByTestId("approve-machine")).toBeVisible();
  await app.getByTestId("reject").click();
  await app.keyboard.press("Escape");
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
  await app.goto(`${broker.url}/workers`);
  const card = app.getByTestId("machine-card").filter({ hasText: "linux-02" });
  await expect(card).toContainText("Working");
  await card.click();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}$`));
  const d = app.getByTestId("machine-detail");
  await expect(d).toContainText("Working on");
  await expect(d).toContainText("start: slow job");
  await expect(d).toContainText("Claude Code");
  // A code thread has no screen: the page says so instead of waiting for one. The Screen grid's tiles come after.
  await expect(d.getByTestId("live-screen").first()).toContainText("No screen");

  // Scripts: whether it can sandbox them, and your choice to let them run outside the sandbox.
  await expect(app.getByTestId("machine-sandbox")).toContainText(/Available|Not on this computer/);
  const host = d.getByRole("switch", { name: "Run outside the sandbox" });
  await expect(host).toHaveAttribute("aria-checked", "false");
  await host.click();
  await expect(app.getByRole("dialog")).toContainText("Let scripts run outside the sandbox on linux-02?");
  await app.getByTestId("outside-cancel").click();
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

  await app.getByTestId("remove").click();
  await app.getByTestId("remove-confirm").click();
  await expect(app).toHaveURL(/\/machines$/);
  // Only the computer that runs the coordinator is left.
  await expect(card).toHaveCount(0);
  await expect(app.getByTestId("machine-card")).toHaveCount(1);
  // The thread it was running loses its machine and waits.
  await app.goto(`${broker.url}/p/${p}/threads`);
  await expect(app.getByTestId("threads-grid")).toContainText("No computer fits", { timeout: 20_000 });
});
