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

type Projects = { projects: { projects: { id: string; name: string; coordinatorMachine?: string; coordinatorState?: string }[] } };
type Machines = { machines: { machines?: { id: string; name: string; role: string; status?: string; hostedProjects?: string[] }[] } };

test("New Project: no computer asks for one, one is taken, and with two you choose the coordinator's", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(broker.url);
  await app.getByTestId("new-project").click();
  await app.getByTestId("project-name").fill("Website");
  await expect(app.getByTestId("coordinator-add")).toHaveText("Add a Machine");
  await expect(app.getByTestId("sheet-primary")).toBeDisabled();

  await broker.machine("linux-01", host);
  await expect(app.getByTestId("coordinator-row")).toContainText("linux-01");
  await expect(app.getByTestId("project-coordinator")).toHaveCount(0);
  await expect(app.getByTestId("sheet-primary")).toBeEnabled();

  const second = await broker.machine("linux-02", host);
  await app.getByTestId("project-coordinator").selectOption(second);
  await app.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("title")).toHaveText("Website");
  const list = await broker.do<Projects>({ projectList: {} });
  const made = list.projects.projects.find((x) => x.name === "Website");
  expect(made?.coordinatorMachine).toBe(second);
  expect(made?.coordinatorState).toBe("ready");
});

test("the coordinator's computer: move the project, and the chat waits while that computer is off", async ({ app, broker }) => {
  const first = await broker.machine("linux-01", host);
  const second = await broker.machine("linux-02", host);
  const p = await broker.project("Billing web", { coordinatorMachine: first });
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("open-coordinator").click();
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
  await app.getByTestId("open-coordinator").click();
  await expect(app.getByTestId("coordinator-state")).toHaveText("Offline");
  await expect(moveTo.getByRole("button", { name: /linux-01/ })).toBeDisabled();

  await broker.power("linux-02", "on");
  await expect(app.getByTestId("coordinator-state")).toHaveText("Online", { timeout: 40_000 });
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Back." })).toBeVisible({ timeout: 40_000 });
  await expect(app.getByTestId("coordinator-away")).toHaveCount(0);
  await expect(app.getByTestId("chat-waits")).toHaveCount(0);
});

test("Runs Threads off adds a computer for coordinators only; its tile counts the projects it hosts", async ({ app, broker }) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines`);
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
  await app.getByTestId("approve-add").click();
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

  // A new project takes it, and its tile says so.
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
  expect(now?.hostedProjects).toEqual([p]);
});
