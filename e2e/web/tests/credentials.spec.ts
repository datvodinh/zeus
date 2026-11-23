import { coordinator, worker } from "./scenarios.ts";
import { expect, startThread, test } from "./stack.ts";

async function addKey(app: import("@playwright/test").Page) {
  await app.getByTestId("add-credential").click();
  const sheet = app.getByTestId("add-credential-sheet");
  await sheet.getByRole("tab", { name: "Dev" }).click();
  await app.getByTestId("type-api_key").click();
  await app.getByTestId("sheet-primary").click();
  await app.getByTestId("cred-name").fill("openrouter/api-key");
  await app.getByTestId("cred-value").fill("sk-or-test-1234");
  await app.getByTestId("sheet-primary").click();
  return sheet;
}

test("add an API key, a run leases it, the detail shows the lease, Revoke All Leases", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/credentials`);
  await addKey(app);
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("toast")).toContainText("Credential saved");
  const d = app.getByTestId("credential-detail");
  await expect(d).toContainText("openrouter/api-key");
  await expect(d).toContainText("API key · Dev · ••••1234");
  await expect(d).not.toContainText("sk-or-test");
  await expect(app.getByTestId("leases")).toContainText("Not in use");

  // A thread that needs the key gets it in its environment on the dev machine.
  await startThread(app, broker, p, "start: deploy");
  await app.getByTestId("tool").first().click();
  await expect(app.getByTestId("thread-feed")).toContainText("has-key");

  await app.goto(`${broker.url}/credentials`);
  await expect(app.getByTestId("credential-row")).toContainText("Leased to 1");
  await expect(app.getByTestId("leases")).toContainText("linux-02 · Claude Code · start: deploy");
  await expect(app.getByTestId("meter")).toHaveCount(1);
  await app.getByTestId("revoke-all").click();
  await expect(app.getByTestId("toast")).toContainText("Leases revoked");
  // The run holding it was stopped and placed again with a fresh lease.
  await expect
    .poll(async () => {
      const r = await broker.do<{ credentials: { credentials: { leases?: { run: string }[] }[] } }>({ credentialList: {} });
      return r.credentials.credentials[0]?.leases?.length ?? 0;
    }, { timeout: 20_000 })
    .toBe(1);
});

test("Ask each time: the run asks in the Inbox before it gets the key", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/credentials`);
  await addKey(app);
  // Turn on Ask each time in the scope step, then save.
  await app.getByRole("switch", { name: "Ask each time" }).click();
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("credential-detail")).toBeVisible();
  await expect(app.getByRole("switch", { name: "Ask each time" })).toHaveAttribute("aria-checked", "true");

  await startThread(app, broker, p, "start: deploy");
  await app.goto(`${broker.url}/inbox`);
  const row = app.getByTestId("inbox-row").first();
  await expect(row).toContainText("openrouter/api-key");
  await row.click();
  await expect(app.getByTestId("action-hero")).toContainText("Hands this credential to the agent for 1 hour");
  await expect(app.getByTestId("always-allow")).toHaveCount(0);
  await app.getByTestId("approve").click();
  await expect(app.getByTestId("inbox-badge")).toHaveCount(0, { timeout: 15_000 });
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("thread-chip").filter({ hasText: "start: deploy" }).click();
  await app.getByTestId("tool").first().click();
  await expect(app.getByTestId("thread-feed")).toContainText("has-key");

});

test("scope: a key limited to one computer places the thread there", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("linux-03", worker);
  await app.goto(`${broker.url}/credentials`);
  await addKey(app);
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("credential-detail")).toBeVisible();
  await app.getByTestId("scope-machines").click();
  await app.getByRole("switch", { name: "linux-02" }).click();
  await expect(app.getByRole("switch", { name: "linux-02" })).toHaveAttribute("aria-checked", "false");
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("scope-machines")).toContainText("linux-03");

  await startThread(app, broker, p, "start: deploy");
  await expect(app.getByTestId("details")).toContainText("linux-03");
  await app.getByTestId("tool").first().click();
  await expect(app.getByTestId("thread-feed")).toContainText("has-key");
});
