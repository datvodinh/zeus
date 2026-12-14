import { coordinator, worker } from "../support/scenarios.ts";
import { expect, openDetails, startThread, test } from "../support/stack.ts";

async function addKey(app: import("@playwright/test").Page) {
  await app.getByTestId("add-credential").click();
  const sheet = app.getByTestId("add-credential-sheet");
  // The sheet offers no type: everything stored is a connection.
  await expect(app.getByTestId("type-env_var")).toHaveCount(0);
  await app.getByTestId("cred-name").fill("stripe/deploy-key");
  await app.getByTestId("conn-description").fill("Deploys the billing web app.");
  await app.getByTestId("conn-key").fill("STRIPE_DEPLOY_KEY");
  await app.getByTestId("conn-secret").fill("sk-or-test-1234");
  await app.getByTestId("conn-plain").check();
  await app.getByTestId("sheet-primary").click();
  return sheet;
}

test("add a connection, a run leases it, the detail shows the lease, Revoke All Leases", async ({
  app,
  broker,
}) => {
  // The coordinator's computer first, so the project's records start there, as they do for you.
  await broker.coordinator(coordinator);
  const p = await broker.project("Billing web");
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/machines/credentials`);
  await addKey(app);
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("toast")).toContainText("Connection saved");
  const d = app.getByTestId("credential-detail");
  await expect(d).toContainText("stripe/deploy-key");
  await expect(app.getByTestId("conn-key-row")).toHaveText(["STRIPE_DEPLOY_KEY••••1234"]);
  await expect(d).not.toContainText("sk-or-test");
  await expect(app.getByTestId("scope-machines")).toContainText("All");
  await expect(app.getByTestId("conn-where")).toContainText("Agents see the values");
  for (const gone of ["Lease length", "Ask each time"]) await expect(d).not.toContainText(gone);
  await expect(app.getByTestId("leases")).toContainText("Not in use");

  // A thread that needs the key asks once, in the thread and the Inbox; allowed, its run's file has it.
  await startThread(app, broker, p, "start: deploy");
  const ask = app.getByTestId("pane").getByTestId("question");
  await expect(ask).toContainText("stripe/deploy-key");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await ask.getByTestId("question-option").first().click();
  await expect(ask).toHaveAttribute("data-state", "answered", { timeout: 15_000 });
  await app.getByTestId("tool").first().click();
  await expect(app.getByTestId("thread-feed")).toContainText("has-key");

  await app.goto(`${broker.url}/machines/credentials`);
  await expect(app.getByTestId("credential-row")).toContainText("Leased to 1");
  await app.getByTestId("credential-row").click();
  await expect(app.getByTestId("leases")).toContainText("linux-02 · Claude Code · start: deploy");
  await expect(app.getByTestId("meter")).toHaveCount(1);
  await app.getByTestId("revoke-all").click();
  await expect(app.getByTestId("toast")).toContainText("Leases revoked");
  // The run holding it was stopped and placed again with a fresh lease.
  await expect
    .poll(
      async () => {
        const r = await broker.do<{ credentials: { credentials: { leases?: { run: string }[] }[] } }>({
          credentialList: {},
        });
        return r.credentials.credentials[0]?.leases?.length ?? 0;
      },
      { timeout: 20_000 },
    )
    .toBe(1);
});

test("scope: a key limited to one computer places the thread there", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("linux-03", worker);
  await app.goto(`${broker.url}/machines/credentials`);
  await addKey(app);
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("credential-detail")).toBeVisible();
  await app.getByTestId("scope-machines").click();
  await app.getByRole("switch", { name: "linux-02" }).click();
  await expect(app.getByRole("switch", { name: "linux-02" })).toHaveAttribute("aria-checked", "false");
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("scope-machines")).toContainText("linux-03");

  await startThread(app, broker, p, "start: deploy");
  const ask = app.getByTestId("pane").getByTestId("question");
  await ask.getByTestId("question-option").first().click();
  await expect(ask).toHaveAttribute("data-state", "answered", { timeout: 15_000 });
  await openDetails(app);
  await expect(app.getByTestId("details")).toContainText("linux-03");
  await app.getByTestId("thread-more").click();
  await app.getByTestId("toggle-details").click();
  await app.getByTestId("tool").first().click();
  await expect(app.getByTestId("thread-feed")).toContainText("has-key");
});

test("a connection: what it is for and several values, each a variable; edit keeps what you leave empty", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines/credentials`);
  await app.getByTestId("add-credential").click();
  const sheet = app.getByTestId("add-credential-sheet");
  await app.getByTestId("cred-name").fill("stripe");
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();
  await app.getByTestId("conn-description").fill("Stripe, the payment provider: refunds in test mode.");
  const keys = app.getByTestId("conn-key");
  const values = app.getByTestId("conn-secret");
  await keys.nth(0).fill("stripe_api_key");
  await expect(keys.nth(0)).toHaveValue("STRIPE_API_KEY");
  await values.nth(0).fill("sk_test_web_0000001111");
  await app.getByTestId("conn-add-value").click();
  await keys.nth(1).fill("STRIPE-WEBHOOK");
  await expect(sheet).toContainText("A variable is capitals, digits and _");
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();
  await keys.nth(1).fill("STRIPE_WEBHOOK_SECRET");
  await values.nth(1).fill("whsec_web_0000002222");
  // Where it is used: the hosts its values go to. Agents get stand-ins that become the values only on the way there.
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();
  await app.getByTestId("conn-hosts").fill("API.stripe.com");
  await app.getByTestId("sheet-primary").click();
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("toast")).toContainText("Connection saved");

  const d = app.getByTestId("credential-detail");
  await expect(d).toContainText("Connection");
  await expect(app.getByTestId("conn-about")).toContainText(
    "Stripe, the payment provider: refunds in test mode.",
  );
  await expect(app.getByTestId("conn-key-row")).toHaveText([
    "STRIPE_API_KEY••••1111",
    "STRIPE_WEBHOOK_SECRET••••2222",
  ]);
  await expect(app.getByTestId("conn-where")).toContainText("api.stripe.com");
  await expect(d).not.toContainText("sk_test_web");
  await expect(app.getByTestId("credential-row")).toContainText("Connection · 2 values · Not in use");

  // Edit: drop the webhook, add the account, keep the key without typing it again.
  await app.getByTestId("conn-edit").click();
  const edit = app.getByTestId("edit-connection");
  await expect(edit.getByTestId("conn-secret").nth(0)).toHaveAttribute("placeholder", "Kept (••••1111)");
  await edit.getByRole("button", { name: "Remove STRIPE_WEBHOOK_SECRET" }).click();
  await edit.getByTestId("conn-add-value").click();
  await edit.getByTestId("conn-key").nth(1).fill("STRIPE_ACCOUNT");
  await edit.getByTestId("conn-secret").nth(1).fill("acct_web_0000003333");
  await edit.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("conn-key-row")).toHaveText([
    "STRIPE_ACCOUNT••••3333",
    "STRIPE_API_KEY••••1111",
  ]);

  // Plain: agents see the values, and no host is asked for.
  await app.getByTestId("conn-edit").click();
  await edit.getByTestId("conn-plain").check();
  await expect(edit.getByTestId("conn-hosts")).toHaveCount(0);
  await edit.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("conn-where")).toContainText("Agents see the values");

  // A model's key is refused, with the reason.
  await app.getByTestId("conn-edit").click();
  await edit.getByTestId("conn-add-value").click();
  await edit.getByTestId("conn-key").nth(2).fill("OPENAI_API_KEY");
  await edit.getByTestId("conn-secret").nth(2).fill("sk-proj-web-0000004444");
  await edit.getByTestId("sheet-primary").click();
  await expect(edit).toContainText("OPENAI_API_KEY is a model key: it is set on the worker, not stored here");
});
