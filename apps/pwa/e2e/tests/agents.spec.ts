import { coordinator, worker } from "../support/scenarios.ts";
import { expect, runsOn, startThread, test } from "../support/stack.ts";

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
  for (const name of ["coordinator", "linux-02"]) {
    const on = d.getByRole("switch", { name });
    await expect(on).toHaveAttribute("aria-checked", "true");
    await on.click();
    await expect(on).toHaveAttribute("aria-checked", "false");
  }
  // One machine is always left on: an agent that may run nowhere would be off without saying so.
  await expect(d.getByRole("switch", { name: "linux-03" })).toBeDisabled();
  const kept = async () =>
    (
      await broker.do<{ agents: { agents?: { machines?: string[] }[] } }>({ agentList: {} })
    ).agents.agents?.flatMap((a) => a.machines ?? []);
  await expect.poll(kept).toEqual(["linux-03"]);

  await startThread(app, broker, p, "start: branch one");
  await runsOn(app, "linux-03");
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
  await expect(app.getByTestId("thread-page").getByTestId("model-capsule")).toHaveText("Opus");
  // The model probe's own CLI start is recorded first: wait for the run's.
  await expect
    .poll(async () => JSON.stringify(await broker.calls("linux-02")), { timeout: 30_000 })
    .toContain('"opus"');
});

test("an agent picked in a project's message box runs the projects, and the one before it steps in", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.machine("linux-02", worker, [], false, [], ["claude-code", "codex"]);
  const hosts = async () => {
    const r = await broker.do<{ settings: { coordinatorHosts: { harness: string }[] } }>({ settingsGet: {} });
    return r.settings.coordinatorHosts.map((h) => h.harness);
  };
  const pick = async (agent: string) => {
    await app.getByTestId("model-capsule").click();
    const picks = app.getByTestId("model-popover");
    await picks.getByTestId("model-agent").selectOption(agent);
    await picks.getByTestId("model-option").first().click();
    await expect(picks).toHaveCount(0);
  };
  const { settings } = await broker.do<{ settings: Record<string, unknown> }>({ settingsGet: {} });
  await broker.do({ settingsSet: { ...settings, coordinatorAlone: false } });
  await app.goto(`${broker.url}/p/${p}`);
  await pick("codex");
  await expect.poll(hosts).toEqual(["codex", "claude-code"]);
  await app.goto(`${broker.url}/machines/agents`);
  await expect(app.getByTestId("agent-row").filter({ hasText: /^Codex/ })).toContainText(
    "Runs your projects",
  );
  await expect(app.getByTestId("agent-row").filter({ hasText: "Claude Code" })).toContainText(
    "Steps in when Codex is busy",
  );

  // Somebody who had nobody to step in keeps nobody.
  const now = await broker.do<{ settings: Record<string, unknown> }>({ settingsGet: {} });
  await broker.do({
    settingsSet: { ...now.settings, coordinatorHosts: [{ harness: "codex" }], coordinatorAlone: true },
  });
  await app.goto(`${broker.url}/p/${p}`);
  await pick("claude-code");
  await expect.poll(hosts).toEqual(["claude-code"]);
});

// The stand-in Codex on a test worker is signed in and its Grok Build is not; a key in the worker's own environment
// signs Gemini CLI in. Nothing of any of them is sent to the broker.
test("an agent's page says where it is signed in, and signs it in where it is not", async ({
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

  // A press starts the machine's own sign-in: its code, the page it is confirmed on, and a word when that is done.
  await app.context().route("https://accounts.x.ai/**", (r) => r.fulfill({ body: "Confirm the code" }));
  await app.getByTestId("agent-sign-in").filter({ hasText: "linux-02" }).click();
  await expect(app.getByTestId("sign-in-code")).toHaveText(/^GRFK-/);
  await expect(app.getByTestId("sign-in-sheet")).toContainText("accounts.x.ai/oauth2/device");
  const [page] = await Promise.all([
    app.context().waitForEvent("page"),
    app.getByTestId("sign-in-open").click(),
  ]);
  expect(page.url()).toContain("https://accounts.x.ai/oauth2/device");
  await page.close();
  await expect(app.getByTestId("sign-in-open")).toHaveText("Open Again");
  await broker.touch("linux-02", "grok-device-ok");
  await expect(app.getByTestId("sign-in-done")).toContainText("Signed in to Grok");
  await app.getByTestId("sign-in-finished").click();
  await expect(at).toHaveText([/^linux-02/]);

  // Where the CLI refuses, its own words and the command to run there.
  await broker.touch("linux-03", "grok-device-broken");
  await app.getByTestId("agent-sign-in").filter({ hasText: "linux-03" }).click();
  await expect(app.getByTestId("sign-in-refused")).toBeVisible();
  await expect(app.getByTestId("sign-in-command")).toContainText("grok login");
});

test("an agent no machine is signed in to has only its sign-in; a key on a machine signs it in", async ({
  app,
  broker,
}) => {
  await broker.project("OpenCode web");
  await broker.machine("linux-02", worker, [], false, [], ["claude-code", "opencode"]);
  await app.goto(`${broker.url}/machines/agents/opencode`);
  await expect(app.getByTestId("agent-sign-in").filter({ hasText: "linux-02" })).toBeVisible();
  await expect(app.getByTestId("agent-model")).toHaveCount(0);

  // The owner sets a key in the daemon's own environment on a second machine.
  await broker.machine("linux-03", worker, [], false, ["OPENROUTER_API_KEY=x"], ["claude-code", "opencode"]);
  await app.reload();
  await expect(app.getByTestId("agent-machine")).toHaveText([/^linux-03/]);
  await app.getByTestId("agent-model").selectOption("anthropic/fake-claude");
  await expect(app.getByTestId("agent-model")).toHaveValue("anthropic/fake-claude");
});

test("a project asks in the Inbox for its own ChatGPT sign-in in OpenCode", async ({ app, broker }) => {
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
  await expect(app.getByText("On Claude for now: OpenCode is not signed in on coordinator")).toBeVisible();
  await app.goto(`${broker.url}/inbox`);
  const row = app.getByTestId("inbox-row").filter({ hasText: "for your projects" });
  await expect(row).toContainText("Sign in to ChatGPT in OpenCode for your projects");
  await row.click();
  await expect(app.getByTestId("sign-in-page").getByTestId("open-login")).toBeVisible();
});
