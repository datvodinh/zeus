import { coordinator, worker } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test("Add an Agent limited to one computer: threads run there", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("linux-03", worker);
  await app.goto(`${broker.url}/settings/agents`);
  await app.getByTestId("add-agent").click();
  await app.getByTestId("harness-claude-code").click();
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("add-agent-sheet")).toContainText("Claude subscription");
  await app.getByTestId("sheet-primary").click();
  await app.getByRole("switch", { name: "linux-02" }).click();
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("toast")).toContainText("Claude Code added");
  const d = app.getByTestId("agent-detail");
  await expect(d).toContainText("Runs on");
  await expect(d).toContainText("linux-03");
  await expect(d).not.toContainText("linux-02");
  await expect(app.getByRole("switch", { name: "Edit files and open PRs" })).toHaveAttribute("aria-checked", "true");

  // Agents work on their own: pushing a branch runs straight away, on linux-03.
  await startThread(app, broker, p, "start: branch one");
  await expect(app.getByTestId("details")).toContainText("linux-03");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Pushed the branch.");
  await expect(app.getByTestId("question")).toHaveCount(0);
});

test("the agent's model is the model of its new threads", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/settings/agents`);
  await app.getByTestId("add-agent").click();
  await app.getByTestId("harness-claude-code").click();
  await app.getByTestId("sheet-primary").click();
  await app.getByTestId("sheet-primary").click();
  await app.getByTestId("sheet-primary").click();
  await app.getByTestId("agent-model").selectOption("opus");
  await app.getByRole("button", { name: "Agents", exact: true }).click();
  await expect(app.getByTestId("agent-row").first()).toContainText("Opus");
  await startThread(app, broker, p, "start: push one");
  await expect(app.getByTestId("model")).toHaveValue("opus");
  // The run starts after the thread opens, and the model probe's own CLI start is recorded first: wait for the run's.
  await expect.poll(async () => JSON.stringify(await broker.calls("linux-02")), { timeout: 30_000 }).toContain('"opus"');
});

test("coordinator hosts: add one, reorder with the keyboard, remove, and it stays after a reload", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/settings/agents`);
  const hosts = app.getByTestId("host");
  await expect(hosts).toHaveCount(1);
  await expect(hosts.first()).toContainText("Claude Code");
  await app.getByTestId("add-host").click();
  await app.getByRole("combobox", { name: "Agent" }).selectOption("codex");
  await app.getByTestId("sheet-primary").click();
  await expect(hosts).toHaveCount(2);
  await expect(hosts.nth(1)).toContainText("Codex");
  await expect(hosts.nth(1)).toContainText("ChatGPT");
  await hosts.nth(1).focus();
  await app.keyboard.press("ArrowUp");
  await expect(hosts.first()).toContainText("Codex");
  await app.reload();
  await expect(app.getByTestId("host").first()).toContainText("Codex");
  await app.getByTestId("host").first().click();
  await app.getByRole("button", { name: "Remove Host" }).click();
  await expect(app.getByTestId("host")).toHaveCount(1);
  await expect(app.getByTestId("host").first()).toContainText("Claude Code");
  await app.getByRole("switch", { name: "Switch on limit or error" }).click();
  await app.reload();
  await expect(app.getByRole("switch", { name: "Switch on limit or error" })).toHaveAttribute("aria-checked", "false");
});

test("an OpenCode host needs a login for its model, and one whose key went away says so", async ({ app, broker }) => {
  await broker.project("OpenCode web");
  await broker.machine("linux-02", worker, "dev", [], false, [], ["claude-code", "opencode"]);
  await app.goto(`${broker.url}/settings/agents`);
  const hosts = app.getByTestId("host");
  await app.getByTestId("add-host").click();
  await app.getByRole("combobox", { name: "Agent" }).selectOption("opencode");
  await app.getByRole("combobox", { name: "Model" }).selectOption("anthropic/fake-claude");
  await expect(app.getByRole("combobox", { name: "Login" }).locator("option")).toHaveText(["API key"]);
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("toast")).toContainText("No login for anthropic/fake-claude");
  await expect(hosts).toHaveCount(1);
  await app.getByTestId("add-host").click();
  await app.getByRole("combobox", { name: "Agent" }).selectOption("opencode");
  await app.getByRole("combobox", { name: "Model" }).selectOption("openai/fake-gpt");
  await expect(app.getByRole("combobox", { name: "Login" })).toHaveValue("subscription");
  await app.getByTestId("sheet-primary").click();
  await expect(hosts).toHaveCount(2);
  await expect(hosts.nth(1)).toContainText("Fake GPT · ChatGPT");

  await broker.do({ credentialSet: { kind: "api_key", provider: "anthropic", value: "sk-ant-api03-e2eWebKey0001" } });
  await app.getByTestId("add-host").click();
  await app.getByRole("combobox", { name: "Agent" }).selectOption("opencode");
  await app.getByRole("combobox", { name: "Model" }).selectOption("anthropic/fake-claude");
  await app.getByTestId("sheet-primary").click();
  await expect(hosts).toHaveCount(3);
  await expect(hosts.nth(2)).toContainText("Fake Claude · API key");
  const list = await broker.do<{ credentials: { credentials: { name: string; provider: string }[] } }>({ credentialList: {} });
  const name = list.credentials.credentials.find((c) => c.provider === "anthropic")?.name;
  await broker.do({ credentialRevoke: { kind: "api_key", name, delete: true } });
  await app.reload();
  await expect(app.getByTestId("host").nth(2)).toContainText("No login for Fake Claude");
});

test("the coordinator asks in the Inbox for its own ChatGPT sign-in in OpenCode", async ({ app, broker }) => {
  const p = await broker.project("OpenCode web");
  await broker.coordinator(
    JSON.stringify({ rules: [{ match: ["hello"], model: "opus", steps: [{ mcp: "post_message", args: { text: "Answered on Claude." } }] }] }),
  );
  const st = await broker.do<{ settings: Record<string, unknown> }>({ settingsGet: {} });
  await broker.do({
    settingsSet: {
      ...st.settings,
      coordinatorHosts: [
        { harness: "opencode", model: "openai/gpt-5", login: "subscription" },
        { harness: "claude-code", model: "opus", login: "subscription" },
      ],
    },
  });
  await broker.do({ chatSend: { project: p, text: "hello" } });
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByText("Coordinator on Claude: no login for openai/gpt-5")).toBeVisible();
  await app.goto(`${broker.url}/inbox`);
  const row = app.getByTestId("inbox-row").filter({ hasText: "for the coordinator" });
  await expect(row).toContainText("Sign in to ChatGPT in OpenCode for the coordinator");
  await expect(row).toContainText("Coordinator");
  await expect(row.getByRole("button", { name: "Open" })).toBeVisible();
});
