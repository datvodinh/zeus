import type { Page } from "@playwright/test";
import { coordinator, worker } from "../support/scenarios.ts";
import { expect, openDetails, startThread, test } from "../support/stack.ts";

async function addKey(app: Page) {
  await app.getByTestId("add-connection").click();
  await app.getByTestId("cred-name").fill("stripe/deploy-key");
  await app.getByTestId("conn-description").fill("Deploys the billing web app.");
  await app.getByTestId("conn-key").fill("STRIPE_DEPLOY_KEY");
  await app.getByTestId("conn-secret").fill("sk-or-test-1234");
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("connection-detail").getByTestId("title")).toHaveText("stripe/deploy-key");
}

async function allow(app: Page) {
  await app.getByRole("button", { name: /^Allow/ }).click();
  const asked = app.getByTestId("thread-feed").getByTestId("question");
  await expect(asked).toHaveAttribute("data-state", "answered", { timeout: 15_000 });
}

test("add a connection, a thread allowed it is listed where it is allowed, and it can be taken away", async ({
  app,
  broker,
}) => {
  // The coordinator's machine first, so the project's records start there, as they do for you.
  await broker.coordinator(coordinator);
  const p = await broker.project("Billing web");
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/machines/connections`);
  await addKey(app);
  const d = app.getByTestId("connection-detail");
  await expect(app.getByTestId("conn-key-row")).toHaveText(["STRIPE_DEPLOY_KEY••••1234"]);
  await expect(d).not.toContainText("sk-or-test");
  await expect(app.getByTestId("scope-machines")).toContainText("All");
  await expect(app.getByTestId("conn-host")).toHaveCount(0);
  await expect(app.getByTestId("allowed-none")).toBeVisible();

  // A thread that needs the key asks once, in the thread and the Inbox; allowed, its run's file has it.
  await startThread(app, broker, p, "start: deploy");
  await expect(app.getByTestId("question")).toContainText("stripe/deploy-key");
  await expect(app.getByTestId("inbox-badge")).toHaveText("1");
  await allow(app);
  await app.getByTestId("calls-line").first().click();
  await expect(app.getByTestId("call-output")).toContainText("has-key");

  // Its page lists the thread, by its project and title, until it resolves or you take it away.
  await app.goto(`${broker.url}/machines/connections`);
  const row = app.getByTestId("connection-row");
  await expect(row).toContainText("1 thread");
  await row.click();
  const thread = app.getByTestId("allowed-thread");
  await expect(thread).toContainText("start: deploy");
  await expect(thread).toContainText("Billing web");
  await thread.getByTestId("revoke-thread").click();
  await app.getByTestId("confirm-revoke").getByTestId("confirm-yes").click();
  await expect(app.getByTestId("allowed-none")).toBeVisible();
  await expect(row).toContainText("Nowhere yet");

  // Delete takes it off the list at once, with Undo, then it is gone.
  await app.getByTestId("delete").click();
  await expect(app.getByTestId("connections-empty")).toBeVisible();
  await app.getByTestId("toast").getByRole("button", { name: "Undo" }).click();
  await row.click();
  await app.getByTestId("delete").click();
  await expect
    .poll(
      async () => {
        const r = await broker.do<{ credentials: { credentials?: { kind: string }[] } }>({
          credentialList: {},
        });
        return (r.credentials.credentials ?? []).filter((c) => c.kind === "connection").length;
      },
      { timeout: 15_000 },
    )
    .toBe(0);
});

test("the GitHub token is not a connection: You shows the repository access it gives, and takes it away", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await broker.do({ credentialSet: { kind: "github_token", name: "github", value: "ghp_e2e_web_00000000" } });
  await app.goto(`${broker.url}/machines/connections`);
  await expect(app.getByTestId("connections-empty")).toBeVisible();
  await app.goto(`${broker.url}/settings/accounts`);
  await expect(app.getByTestId("github-access")).toContainText("Repository access");
  await app.getByTestId("github-remove-access").click();
  await app.getByTestId("confirm-github-yes").click();
  await expect(app.getByTestId("toast")).toContainText("Removed");
  await expect(app.getByTestId("github-access")).toHaveCount(0);
});

test("scope: a key limited to one machine places the thread there", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("linux-03", worker);
  await app.goto(`${broker.url}/machines/connections`);
  await addKey(app);
  await app.getByTestId("scope-machines").click();
  await app.getByRole("switch", { name: "linux-02" }).click();
  await expect(app.getByRole("switch", { name: "linux-02" })).toHaveAttribute("aria-checked", "false");
  await app.getByTestId("sheet-close").click();
  await expect(app.getByTestId("scope-machines")).toContainText("linux-03");

  await startThread(app, broker, p, "start: deploy");
  await allow(app);
  await openDetails(app);
  await expect(app.getByTestId("details")).toContainText("linux-03");
  await app.getByTestId("details").getByTestId("back").click();
  await app.getByTestId("calls-line").first().click();
  await expect(app.getByTestId("call-output")).toContainText("has-key");
});

test("a connection: what it is for and several values, each a variable; changing one keeps the others", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines/connections`);
  await app.getByTestId("add-connection").click();
  const sheet = app.getByTestId("add-credential-sheet");
  await app.getByTestId("cred-name").fill("stripe");
  await app.getByTestId("conn-description").fill("Stripe, the payment provider: refunds in test mode.");
  const keys = app.getByTestId("conn-key");
  const values = app.getByTestId("conn-secret");
  await keys.nth(0).fill("stripe_api_key");
  await expect(keys.nth(0)).toHaveValue("STRIPE_API_KEY");
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();
  await values.nth(0).fill("sk_test_web_0000001111");
  await app.getByTestId("conn-add-value").click();
  await keys.nth(1).fill("STRIPE-WEBHOOK");
  await expect(sheet.getByRole("alert")).toContainText("A name is capitals, digits and _");
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();
  await keys.nth(1).fill("STRIPE_WEBHOOK_SECRET");
  await values.nth(1).fill("whsec_web_0000002222");
  await app.getByTestId("conn-hosts").fill("API.stripe.com");
  await app.getByTestId("sheet-primary").click();

  const d = app.getByTestId("connection-detail");
  await expect(app.getByTestId("conn-about")).toHaveValue(
    "Stripe, the payment provider: refunds in test mode.",
  );
  const kept = app.getByTestId("conn-key-row");
  await expect(kept).toHaveText(["STRIPE_API_KEY••••1111", "STRIPE_WEBHOOK_SECRET••••2222"]);
  await expect(app.getByTestId("conn-host")).toHaveText(["api.stripe.com"]);
  await expect(d).not.toContainText("sk_test_web");
  await expect(app.getByTestId("connection-row")).toContainText("Nowhere yet");

  // Drop the webhook, add the account: the key stays without typing it again.
  await kept.nth(1).click();
  await app.getByTestId("conn-remove-value").click();
  await expect(kept).toHaveText(["STRIPE_API_KEY••••1111"]);
  await d.getByTestId("conn-add-value").click();
  const one = app.getByTestId("value-sheet");
  await one.getByTestId("conn-key").fill("STRIPE_ACCOUNT");
  await one.getByTestId("conn-secret").fill("acct_web_0000003333");
  await one.getByTestId("sheet-primary").click();
  await expect(kept).toHaveText(["STRIPE_ACCOUNT••••3333", "STRIPE_API_KEY••••1111"]);

  // Without its address it still saves.
  await app.getByRole("button", { name: "Remove api.stripe.com" }).click();
  await expect(app.getByTestId("conn-host")).toHaveCount(0);

  // A model's key is refused, with the reason.
  await d.getByTestId("conn-add-value").click();
  await one.getByTestId("conn-key").fill("OPENAI_API_KEY");
  await one.getByTestId("conn-secret").fill("sk-proj-web-0000004444");
  await one.getByTestId("sheet-primary").click();
  await expect(one).toContainText("OPENAI_API_KEY is a model key: it is set on the machine, not stored here");
});
