import { hostname } from "node:os";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test("Add a Machine: command, the machine checks in, approve with an environment, it shows Ready", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/workers`);
  await expect(app.getByTestId("machine-card")).toHaveCount(0);
  await app.getByTestId("add-machine").click();
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "build-mac");
  const host = hostname();
  await expect(app.getByTestId("approve-machine")).toContainText(host);
  await app.getByRole("tab", { name: "Staging" }).click();
  await app.getByTestId("approve-agents").click();
  await expect(app.getByTestId("approve-agents-page")).toBeVisible();
  await expect(app.getByTestId("approve-add")).toBeInViewport();
  await app.getByTestId("sheet-back").click();
  await expect(app.getByTestId("approve-machine")).toBeVisible();
  await app.getByTestId("approve-add").click();
  await expect(app.getByTestId("approve-machine")).toHaveCount(0);
  const card = app.getByTestId("machine-card").filter({ hasText: host });
  await expect(card).toContainText("Staging · Ready");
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
  await expect(app.getByTestId("machine-card")).toHaveCount(0);
  const ms = await broker.do<{ machines: { machines?: { status: string }[] } }>({ machineList: {} });
  expect((ms.machines.machines ?? []).every((m) => m.status === "revoked")).toBe(true);
});

test("machine detail: what it works on, change its environment, remove it", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  const id = await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: slow job");
  await app.goto(`${broker.url}/workers`);
  const card = app.getByTestId("machine-card").filter({ hasText: "linux-02" });
  await expect(card).toContainText("Dev · Working");
  await card.click();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}$`));
  const d = app.getByTestId("machine-detail");
  await expect(d).toContainText("Working on");
  await expect(d).toContainText("start: slow job");
  await expect(d).toContainText("Claude Code");
  // A code thread has no screen: the page says so instead of waiting for one.
  await expect(d.getByTestId("live-screen")).toContainText("No screen");

  await app.getByTestId("machine-env").selectOption("staging");
  await expect(app.getByTestId("title")).toContainText("linux-02");
  await expect(app.locator(".tbar").first()).toContainText("Staging");
  const ms = await broker.do<{ machines: { machines?: { id: string; env: string }[] } }>({ machineList: {} });
  expect(ms.machines.machines?.find((m) => m.id === id)?.env).toBe("staging");

  // Scripts: whether it can sandbox them, and your choice to let them run outside the sandbox.
  await expect(app.getByTestId("machine-sandbox")).toContainText(/Available|Not on this computer/);
  const host = d.getByRole("switch", { name: "Run outside the sandbox" });
  await expect(host).toHaveAttribute("aria-checked", "false");
  await host.click();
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
