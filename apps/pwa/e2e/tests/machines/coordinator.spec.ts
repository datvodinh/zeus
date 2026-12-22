import { hostname } from "node:os";
import { expect, test } from "../../support/stack.ts";

// The coordinator's computer answers "are you there" with "Back." and anything else with "Noted.".
const host = JSON.stringify({
  rules: [
    { match: ["chat.message", "are you there"], steps: [{ mcp: "post_message", args: { text: "Back." } }] },
    { match: ["chat.message"], steps: [{ mcp: "post_message", args: { text: "Noted." } }] },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

/** The rest of a machine's setup, up to the repositories it has. */
const having = (...repos: string[]) =>
  [[], false, [], ["claude-code"], "", repos] as [string[], boolean, string[], string[], string, string[]];

type Projects = {
  projects: {
    projects: {
      id: string;
      name: string;
      repository?: string;
      coordinatorMachine?: string;
      coordinatorState?: string;
    }[];
  };
};
type Machines = {
  machines: {
    machines?: { id: string; name: string; role: string; status?: string; hostedProjects?: string[] }[];
  };
};

test("New Project: no computer asks for one, one is taken, and with two you choose the coordinator's", async ({
  app,
  broker,
}) => {
  // A project needs a computer, so the first one's is removed again to leave none.
  await broker.project("Billing web");
  const ms = await broker.do<Machines>({ machineList: {} });
  const first = ms.machines.machines?.find((m) => m.name === "coordinator")?.id ?? "";
  await broker.do({ machineDecide: { machine: first, decision: "revoke" } });
  await app.goto(broker.url);
  await app.getByTestId("new-project").click();
  await app.getByTestId("project-name").fill("Website");
  await expect(app.getByTestId("coordinator-add")).toHaveText("Pair a Computer");
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();

  await broker.machine("linux-01", host);
  await expect(app.getByTestId("coordinator-row")).toContainText("linux-01");
  await expect(app.getByTestId("project-coordinator")).toHaveCount(0);
  // A project has one repository: Create waits for one, here a new one the GitHub App makes.
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();
  await app.getByTestId("repo-search").click();
  await app.getByTestId("make-repository").click();
  await expect(app.getByTestId("repo-new-name")).toHaveValue("website");
  await expect(app.getByTestId("sheet-primary")).toBeEnabled();

  const second = await broker.machine("linux-02", host);
  await app.getByTestId("project-coordinator").selectOption(second);
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("project-title")).toHaveText("Website");
  const list = await broker.do<Projects>({ projectList: {} });
  const made = list.projects.projects.find((x) => x.name === "Website");
  expect(made?.coordinatorMachine).toBe(second);
  expect(made?.coordinatorState).toBe("ready");
  expect(made?.repository).toBe("acme/website");
});

test("New Project: the repository names the project and its computer, one is another project's, and the new chat has three first messages", async ({
  app,
  broker,
}) => {
  await broker.project("Ledger");
  for (const name of ["pricing-study", "billing-web", "checkout"]) await broker.repository(name);
  await broker.machine("linux-01", host, ...having("acme/pricing-study", "acme/billing-web"));
  const studio = await broker.machine("mac-studio", host, ...having("acme/billing-web", "acme/checkout"));
  await app.goto(broker.url);
  await app.getByTestId("new-project").click();
  const row = (name: string) => app.getByTestId("repo").filter({ hasText: name });
  await expect(row("billing-web")).toContainText("linux-01 · mac-studio");
  await expect(row("ledger")).toContainText("Ledger");
  await expect(row("ledger")).toBeDisabled();
  // The panel is longer than the dialog and runs over its edge, whole.
  await expect(app.getByTestId("make-repository")).toBeInViewport({ ratio: 1 });
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();

  // Choosing fills the name and moves the coordinator; another choice, here by its address on GitHub, replaces both.
  await app.getByTestId("repo-search").fill("pric");
  await expect(app.getByTestId("repo")).toHaveCount(1);
  await app.getByTestId("repo-search").press("Enter");
  await expect(app.getByTestId("project-name")).toHaveValue("Pricing study");
  await expect(app.getByTestId("repo-hint")).toContainText("linux-01 already has this repository");
  await app.getByTestId("repo-change").click();
  await app.getByTestId("repo-search").fill("https://github.com/acme/checkout");
  await row("checkout").click();
  await expect(app.getByTestId("repo-chosen")).toContainText("acme/checkout");
  await expect(app.getByTestId("project-name")).toHaveValue("Checkout");
  await expect(app.getByTestId("project-coordinator")).toHaveValue(studio);
  await app.getByTestId("sheet-primary").click();

  await expect(app.getByTestId("new-chat-line")).toHaveText("checkout · mac-studio");
  await expect(app.getByTestId("first-message")).toHaveText([
    "Look around the code",
    "Run the tests",
    "What changed this week?",
  ]);
  await app.getByRole("textbox", { name: "Message" }).fill("My own words");
  await expect(app.getByTestId("first-message")).toHaveCount(3);
  await app.getByRole("textbox", { name: "Message" }).fill("");
  await app.getByTestId("first-message").filter({ hasText: "Run the tests" }).click();
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Noted." })).toBeVisible();
  await expect(app.getByTestId("first-messages")).toHaveCount(0);
  await expect(app.getByTestId("you-message")).toContainText("Run the tests");
});

test("the coordinator's computer: move the project, and the chat waits while that computer is off", async ({
  app,
  broker,
}) => {
  const first = await broker.machine("linux-01", host);
  const second = await broker.machine("linux-02", host);
  const p = await broker.project("Billing web", { coordinatorMachine: first });
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("project-name-capsule").click();
  await app.getByTestId("project-coordinator").click();
  await expect(app.getByTestId("coordinator-now")).toContainText("linux-01");
  await expect(app.getByTestId("coordinator-state")).toHaveText("Online");
  const moveTo = app.getByTestId("coordinator-move");
  await moveTo.getByRole("button", { name: /linux-02/ }).click();
  await expect(app.getByTestId("coordinator-now")).toContainText("linux-02");
  await expect(moveTo).toContainText("linux-01");
  const moved = await broker.do<Projects>({ projectList: {} });
  expect(moved.projects.projects.find((x) => x.id === p)?.coordinatorMachine).toBe(second);

  // The chat is answered from the new computer.
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("hello");
  await box.press("Enter");
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Noted." })).toBeVisible();
  expect(JSON.stringify(await broker.calls("linux-02"))).toContain("hello");
  expect(JSON.stringify(await broker.calls("linux-01"))).not.toContain("hello");

  // Its computer goes off: the chat says so and a message waits for it.
  await broker.power("linux-02", "off");
  await expect(app.getByTestId("coordinator-away")).toHaveText("linux-02 is offline", { timeout: 40_000 });
  await box.fill("are you there");
  await box.press("Enter");
  await expect(app.getByTestId("chat-waits")).toHaveText("Sends when linux-02 is back");
  // While it is off the project can't move: its history is on that computer.
  await app.getByTestId("project-name-capsule").click();
  await app.getByTestId("project-coordinator").click();
  await expect(app.getByTestId("coordinator-state")).toHaveText("Offline");
  await expect(moveTo.getByRole("button", { name: /linux-01/ })).toBeDisabled();

  await broker.power("linux-02", "on");
  await expect(app.getByTestId("coordinator-state")).toHaveText("Online", { timeout: 40_000 });
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Back." })).toBeVisible({
    timeout: 40_000,
  });
  await expect(app.getByTestId("coordinator-away")).toHaveCount(0);
  await expect(app.getByTestId("chat-waits")).toHaveCount(0);
});

test("a project on its way to another computer reads Moving to in the chat and on the Coordinator page, and Move To is off", async ({
  app,
  broker,
}) => {
  const first = await broker.machine("linux-01", host);
  const studio = await broker.machine("mac-studio", host);
  // A project of its own opens mac-studio's records, which are then held up: the move waits on them.
  await broker.project("Other", { coordinatorMachine: studio });
  const p = await broker.project("Billing web", { coordinatorMachine: first });
  await broker.hold("mac-studio", "on");
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("project-name-capsule").click();
  await app.getByTestId("project-coordinator").click();
  const moveTo = app.getByTestId("coordinator-move");
  await moveTo.getByRole("button", { name: /mac-studio/ }).click();
  await expect(app.getByTestId("coordinator-state")).toHaveText("Moving to mac-studio");
  await expect(moveTo.getByRole("button", { name: /linux-01/ })).toBeDisabled();
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("coordinator-moving")).toHaveText("Moving to mac-studio");

  // Let go: the project lands and the line gives way.
  await broker.hold("mac-studio", "off");
  await expect(app.getByTestId("coordinator-moving")).toHaveCount(0, { timeout: 40_000 });
  await expect(app.getByTestId("chat-status")).toHaveText("All quiet");
  await expect
    .poll(async () => {
      const list = await broker.do<Projects>({ projectList: {} });
      const row = list.projects.projects.find((x) => x.id === p);
      return `${row?.coordinatorMachine} ${row?.coordinatorState}`;
    })
    .toBe(`${studio} ready`);
});

test("Runs Threads off adds a computer for coordinators only; its tile counts the projects it hosts", async ({
  app,
  broker,
}) => {
  // The first project is on the stack's own coordinator computer: this computer starts with none.
  await broker.project("Billing web");
  await app.goto(`${broker.url}/workers`);
  await app.getByTestId("add-machine").click();
  // The command is ready once it carries the setup code.
  await expect(app.getByTestId("command")).toContainText("install.sh");
  const cmd = (await app.getByTestId("command").innerText()).trim();
  await broker.pair(cmd, "mini", host);
  const name = hostname();
  await expect(app.getByTestId("approve-machine")).toContainText(name);
  const runs = app.getByRole("switch", { name: "Runs Threads" });
  await expect(runs).toHaveAttribute("aria-checked", "true");
  await runs.click();
  await expect(runs).toHaveAttribute("aria-checked", "false");
  // The owner's passkey is on the stack's side, not in this browser: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  await app.getByTestId("approve-add").click();
  await app.getByTestId("pair-done").click();
  const card = app.getByTestId("machine-card").filter({ hasText: name });
  await expect(card).toContainText("Coordinator");
  await expect(card.getByTestId("coordinator-face")).toHaveText("0 projects");
  // Approving sets the role first and the approval last, and the card shows the role as soon as it is set: wait for
  // the approval itself before a project is given this computer.
  let m: { id: string; role: string; status?: string } | undefined;
  await expect
    .poll(async () => {
      const ms = await broker.do<Machines>({ machineList: {} });
      m = ms.machines.machines?.find((x) => x.name === name);
      return m?.status;
    })
    .toBe("approved");
  expect(m?.role).toBe("coordinator");

  // A new project takes it too, and its tile says so.
  const p = await broker.project("Website", { coordinatorMachine: m?.id });
  await expect(card.getByTestId("coordinator-face")).toHaveText("1 project");
  await card.click();
  await expect(app.getByTestId("machine-hosts")).toContainText("Website");
  // Turn Runs Threads on again: it takes threads, and still hosts the project.
  const detail = app.getByTestId("machine-detail").getByRole("switch", { name: "Runs Threads" });
  await expect(detail).toHaveAttribute("aria-checked", "false");
  await detail.click();
  await expect(detail).toHaveAttribute("aria-checked", "true");
  const after = await broker.do<Machines>({ machineList: {} });
  const now = after.machines.machines?.find((x) => x.name === name);
  expect(now?.role).not.toBe("coordinator");
  expect(now?.hostedProjects ?? []).toEqual([p]);
});

test("a standby: you choose it on the Coordinator page, it takes the project over and gives it back", async ({
  page,
  context,
  newBroker,
}) => {
  const broker = await newBroker({ args: ["-standby-every=1s", "-standby-after=3s"] });
  await broker.signIn(context);
  await page.goto(broker.url);
  const first = await broker.machine("linux-01", host);
  const second = await broker.machine("mac-studio", host);
  const p = await broker.project("Billing web", { coordinatorMachine: first });
  await page.goto(`${broker.url}/p/${p}`);
  const box = page.getByRole("textbox", { name: "Message" });
  await box.fill("hello");
  await box.press("Enter");
  await expect(page.getByTestId("coordinator-message").filter({ hasText: "Noted." })).toBeVisible();

  // Off by default; the menu has your other computers that can host.
  await page.getByTestId("project-name-capsule").click();
  await page.getByTestId("project-coordinator").click();
  const standby = page.getByTestId("coordinator-standby");
  await expect(standby).toHaveValue("");
  await expect(page.getByTestId("coordinator-standby-row")).toContainText("Off");
  await standby.selectOption(second);
  await expect(page.getByTestId("coordinator-standby-row")).toContainText("mac-studio");
  type Row = {
    id: string;
    coordinatorMachine?: string;
    coordinatorStandby?: string;
    standbyFor?: string;
    coordinatorState?: string;
  };
  const row = async () =>
    (await broker.do<{ projects: { projects: Row[] } }>({ projectList: {} })).projects.projects.find(
      (x) => x.id === p,
    );
  await expect.poll(async () => (await row())?.coordinatorStandby).toBe(second);
  // The standby has its copy within a few passes of the broker (one a second here).
  await page.waitForTimeout(6000);

  await broker.power("linux-01", "off");
  await page.goto(`${broker.url}/p/${p}`);
  await expect(page.getByTestId("coordinator-standby-line")).toHaveText(
    "On mac-studio until linux-01 is back",
    { timeout: 60_000 },
  );
  await expect(page.getByTestId("you-message")).toContainText("hello");
  await box.fill("are you there");
  await box.press("Enter");
  await expect(page.getByTestId("coordinator-message").filter({ hasText: "Back." })).toBeVisible({
    timeout: 40_000,
  });
  expect(JSON.stringify(await broker.calls("mac-studio"))).toContain("are you there");
  await page.getByTestId("project-name-capsule").click();
  await page.getByTestId("project-coordinator").click();
  await expect(page.getByTestId("coordinator-now")).toContainText("mac-studio");
  await expect(page.getByTestId("coordinator-state")).toHaveText("Until linux-01 is back");
  await expect(page.getByTestId("coordinator-standby-row")).toHaveCount(0);

  await broker.power("linux-01", "on");
  await expect(page.getByTestId("coordinator-now")).toContainText("linux-01", { timeout: 60_000 });
  await expect(page.getByTestId("coordinator-state")).toHaveText("Online");
  await expect(standby).toHaveValue(second);
  await page.goto(`${broker.url}/p/${p}`);
  await expect(page.getByTestId("coordinator-standby-line")).toHaveCount(0);
  await expect(page.getByTestId("coordinator-message").filter({ hasText: "Back." })).toBeVisible({
    timeout: 40_000,
  });
});
