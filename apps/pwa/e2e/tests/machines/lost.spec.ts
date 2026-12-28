import { expect, test } from "../../support/stack.ts";

const host = JSON.stringify({
  rules: [
    { match: ["chat.message"], steps: [{ mcp: "post_message", args: { text: "Noted." } }] },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

type Projects = { projects: { projects?: { id: string; lostWith?: string; archived?: boolean }[] } };

test("a project lost with its removed machine is read only, says so in the chat and in its settings, and is archived", async ({
  app,
  broker,
}) => {
  const linux = await broker.machine("linux-02", host);
  const p = await broker.project("Storefront", { coordinatorMachine: linux });
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("hello");
  await box.press("Enter");
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Noted." })).toBeVisible();

  // Removed with no standby copy and no backup (D5).
  await broker.do({ machineDecide: { machine: linux, decision: "revoke" } });
  await expect(app.getByTestId("coordinator-lost")).toHaveText("Its machine was removed", {
    timeout: 40_000,
  });
  const lost = app.getByTestId("chat-lost");
  await expect(lost).toContainText("linux-02 was removed");
  await expect(lost).toContainText(
    "It kept no copy of Storefront. What is here is all that is left, and nothing can run in it.",
  );
  await expect(box).toHaveCount(0);
  await expect(app.getByTestId("coordinator-message").filter({ hasText: "Noted." })).toBeVisible();

  await app.getByTestId("project-name-capsule").click();
  await app.getByTestId("project-machines").click();
  await expect(app.getByTestId("coordinator-now")).toContainText("linux-02");
  await expect(app.getByTestId("coordinator-state")).toHaveText("Removed");
  await expect(app.getByTestId("project-access").locator('option[value="runs"]')).toHaveCount(0);

  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("chat-lost-archive").click();
  await expect
    .poll(async () => {
      const list = await broker.do<Projects>({ projectList: { archived: true } });
      const row = list.projects.projects?.find((x) => x.id === p);
      return `${row?.lostWith} ${row?.archived}`;
    })
    .toBe("linux-02 true");
  const listed = await broker.do<Projects>({ projectList: {} });
  expect((listed.projects.projects ?? []).some((x) => x.id === p)).toBe(false);
});
