import { coordinator, worker } from "./scenarios.ts";
import { expect, startThread, test } from "./stack.ts";

test("Add an Agent limited to one computer: threads run there, and its Dev toggles decide what asks", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("linux-03", worker);
  await app.goto(`${broker.url}/agents`);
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

  // Opening PRs is allowed on Dev without asking: the push runs straight away, on linux-03.
  await startThread(app, broker, p, "start: push one");
  await expect(app.getByTestId("details")).toContainText("linux-03");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Pushed.");
  await expect(app.getByTestId("approval-pointer")).toHaveCount(0);

  // Turn it off: the next push asks in the Inbox.
  await app.goto(`${broker.url}/agents`);
  await app.getByTestId("agent-row").first().click();
  await app.getByRole("switch", { name: "Edit files and open PRs" }).click();
  await expect(app.getByRole("switch", { name: "Edit files and open PRs" })).toHaveAttribute("aria-checked", "false");
  await startThread(app, broker, p, "start: push two");
  await expect(app.getByTestId("approval-pointer")).toContainText("Waiting for approval");
});

test("the agent's model is the model of its new threads", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/agents`);
  await app.getByTestId("add-agent").click();
  await app.getByTestId("harness-claude-code").click();
  await app.getByTestId("sheet-primary").click();
  await app.getByTestId("sheet-primary").click();
  await app.getByTestId("sheet-primary").click();
  await app.getByTestId("agent-model").selectOption("opus");
  await expect(app.getByTestId("agent-row").first()).toContainText("Claude Opus 5");
  await startThread(app, broker, p, "start: push one");
  await expect(app.getByTestId("model")).toHaveValue("opus");
  const calls = await broker.calls("linux-02");
  expect(JSON.stringify(calls)).toContain('"opus"');
});

test("coordinator hosts: add one, reorder with the keyboard, remove, and it stays after a reload", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/agents/coordinator`);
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
  await expect(app.getByTestId("agent-list")).toContainText("Codex");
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
  await app.goto(`${broker.url}/agents/coordinator`);
  const hosts = app.getByTestId("host");
  await app.getByTestId("add-host").click();
  await app.getByRole("combobox", { name: "Agent" }).selectOption("opencode");
  await app.getByRole("combobox", { name: "Model" }).selectOption("anthropic/claude-opus-5");
  await expect(app.getByRole("combobox", { name: "Login" }).locator("option")).toHaveText(["API key"]);
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("toast")).toContainText("No login for anthropic/claude-opus-5");
  await expect(hosts).toHaveCount(1);
  await app.getByTestId("add-host").click();
  await app.getByRole("combobox", { name: "Agent" }).selectOption("opencode");
  await app.getByRole("combobox", { name: "Model" }).selectOption("openai/gpt-5");
  await expect(app.getByRole("combobox", { name: "Login" })).toHaveValue("subscription");
  await app.getByTestId("sheet-primary").click();
  await expect(hosts).toHaveCount(2);
  await expect(hosts.nth(1)).toContainText("openai/gpt-5 · ChatGPT");

  await broker.do({ credentialSet: { kind: "api_key", provider: "anthropic", value: "sk-ant-api03-e2eWebKey0001" } });
  await app.getByTestId("add-host").click();
  await app.getByRole("combobox", { name: "Agent" }).selectOption("opencode");
  await app.getByRole("combobox", { name: "Model" }).selectOption("anthropic/claude-opus-5");
  await app.getByTestId("sheet-primary").click();
  await expect(hosts).toHaveCount(3);
  await expect(hosts.nth(2)).toContainText("anthropic/claude-opus-5 · API key");
  const list = await broker.do<{ credentials: { credentials: { name: string; provider: string }[] } }>({ credentialList: {} });
  const name = list.credentials.credentials.find((c) => c.provider === "anthropic")?.name;
  await broker.do({ credentialRevoke: { kind: "api_key", name, delete: true } });
  await app.reload();
  await expect(app.getByTestId("host").nth(2)).toContainText("No login for anthropic/claude-opus-5");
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
