import { coordinator, worker } from "../support/scenarios.ts";
import { expect, openDetails, startThread, test } from "../support/stack.ts";

test("an agent kept off one machine: its threads run on the others, and it asks nothing", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await broker.machine("linux-03", worker);
  await app.goto(`${broker.url}/settings/agents`);
  await expect(app).toHaveURL(/\/machines\/agents$/);
  await app.getByTestId("agent-row").filter({ hasText: "Claude Code" }).click();
  const d = app.getByTestId("agent-detail");
  await expect(d.getByTestId("agent-machine")).toHaveText([/^coordinator/, /^linux-02/, /^linux-03/]);
  await expect(d.getByTestId("agent-machines")).toHaveText("Runs onAll");
  await d.getByTestId("agent-machines").click();
  await app.getByRole("switch", { name: "coordinator" }).click();
  await app.getByRole("switch", { name: "linux-02" }).click();
  await app.getByTestId("sheet-close").click();
  await expect(d.getByTestId("agent-machines")).toHaveText("Runs onlinux-03");
  await expect(app.getByRole("switch", { name: "Edit files, open pull requests" })).toHaveAttribute(
    "aria-checked",
    "true",
  );

  await startThread(app, broker, p, "start: branch one");
  await openDetails(app);
  await expect(app.getByTestId("details")).toContainText("linux-03");
  await expect(app.getByTestId("agent-text").last()).toHaveText("Pushed the branch.");
  await expect(app.getByTestId("question")).toHaveCount(0);
});

test("the agent's model is the model of its new threads", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/machines/agents/claude-code`);
  await app.getByTestId("agent-model").selectOption("opus");
  await expect(app.getByTestId("agent-model")).toHaveValue("opus");
  await startThread(app, broker, p, "start: push one");
  await openDetails(app);
  await expect(app.getByTestId("model")).toHaveValue("opus");
  // The model probe's own CLI start is recorded first: wait for the run's.
  await expect
    .poll(async () => JSON.stringify(await broker.calls("linux-02")), { timeout: 30_000 })
    .toContain('"opus"');
});

test("who runs the projects: add a second agent, put it first, remove it, and it stays after a reload", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/machines/agents/claude-code`);
  await expect(app.getByTestId("runs-projects")).toBeDisabled();
  await expect(app.getByTestId("open-hosts")).toHaveText("If it is busyNo one");
  await app.getByTestId("open-hosts").click();
  const hosts = app.getByTestId("host");
  await expect(hosts).toHaveCount(1);
  await expect(hosts.first()).toContainText("Claude Code");
  await app.getByTestId("add-host").click();
  await app.getByTestId("add-codex").click();
  await expect(hosts).toHaveCount(2);
  await app.getByRole("button", { name: "Move Codex up" }).click();
  await expect(hosts.first()).toContainText("Codex");
  await app.reload();
  await app.getByTestId("open-hosts").click();
  await expect(hosts.first()).toContainText("Codex");
  await app.getByRole("button", { name: "Remove Codex" }).click();
  await expect(hosts).toHaveCount(1);
  await expect(hosts.first()).toContainText("Claude Code");
});

// The stand-in Codex on a test worker is signed in and its Grok Build is not; a key in the worker's own environment
// signs Gemini CLI in. Nothing of any of them is sent to the broker.
test("an agent's page says where it is signed in, and how to sign it in where it is not", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  const agents = ["claude-code", "codex", "gemini-cli", "grok-build"];
  await broker.machine("linux-02", worker, [], false, ["GEMINI_API_KEY=x"], agents);
  await broker.machine("linux-03", worker, [], false, [], agents);
  await app.goto(`${broker.url}/machines/agents/codex`);
  const at = app.getByTestId("agent-machine");
  await expect(at).toHaveText([/^coordinator/, /^linux-02/, /^linux-03/]);
  await app.goto(`${broker.url}/machines/agents/gemini-cli`);
  await expect(at).toHaveText([/^linux-02/]);
  await app.goto(`${broker.url}/machines/agents/grok-build`);
  await expect(app.getByTestId("agent-sign-in")).toHaveText([/^coordinator/, /^linux-02/, /^linux-03/]);
  await expect(at).toHaveCount(0);
  await app.getByTestId("agent-sign-in").filter({ hasText: "linux-02" }).click();
  await expect(app.getByTestId("sign-in-sheet")).toContainText("Run this on linux-02.");
  await expect(app.getByTestId("sign-in-command")).toContainText("grok login");
});

test("an agent no machine is signed in to runs no projects; a key on a machine signs it in", async ({
  app,
  broker,
}) => {
  await broker.project("OpenCode web");
  await broker.machine("linux-02", worker, [], false, [], ["claude-code", "opencode"]);
  await app.goto(`${broker.url}/machines/agents/opencode`);
  await expect(app.getByTestId("agent-sign-in").filter({ hasText: "linux-02" })).toBeVisible();
  await expect(app.getByTestId("runs-projects")).toHaveCount(0);

  // The owner sets a key in the daemon's own environment on a second machine.
  await broker.machine("linux-03", worker, [], false, ["OPENROUTER_API_KEY=x"], ["claude-code", "opencode"]);
  await app.reload();
  await expect(app.getByTestId("agent-machine")).toHaveText([/^linux-03/]);
  await app.getByTestId("runs-projects").click();
  await expect(app.getByTestId("runs-projects")).toHaveAttribute("aria-checked", "true");
  await app.getByTestId("host-model").selectOption("anthropic/fake-claude");
  await expect(app.getByTestId("open-hosts")).toHaveText("If it is busyClaude");
});

test("the coordinator asks in the Inbox for its own ChatGPT sign-in in OpenCode", async ({ app, broker }) => {
  const p = await broker.project("OpenCode web");
  await broker.coordinator(
    JSON.stringify({
      rules: [
        {
          match: ["hello"],
          model: "opus",
          steps: [{ mcp: "post_message", args: { text: "Answered on Claude." } }],
        },
      ],
    }),
  );
  const st = await broker.do<{ settings: Record<string, unknown> }>({ settingsGet: {} });
  await broker.do({
    settingsSet: {
      ...st.settings,
      coordinatorHosts: [
        { harness: "opencode", model: "openai/gpt-5" },
        { harness: "claude-code", model: "opus" },
      ],
    },
  });
  await broker.do({ chatSend: { project: p, text: "hello" } });
  await app.goto(`${broker.url}/p/${p}`);
  await expect(
    app.getByText("Coordinator on Claude: no machine is signed in for openai/gpt-5"),
  ).toBeVisible();
  await app.goto(`${broker.url}/inbox`);
  const row = app.getByTestId("inbox-row").filter({ hasText: "for the coordinator" });
  await expect(row).toContainText("Sign in to ChatGPT in OpenCode for the coordinator");
  await row.click();
  await expect(app.getByTestId("sign-in-page").getByTestId("open-login")).toBeVisible();
});
