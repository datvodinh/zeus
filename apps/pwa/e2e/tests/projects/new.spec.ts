import { expect, test } from "../../support/stack.ts";

type Projects = { projects: { projects: { id: string; name: string }[] } };

// The broker holds no project: a new one needs a computer from its first moment. The computer chosen for its
// coordinator went offline while the sheet was open, so the broker refuses it in its own words, over Create, and
// nothing is made.
test("New Project is refused while the chosen computer is offline", async ({ app, broker }) => {
  await broker.project("Ledger");
  const linux = await broker.machine("linux-01");
  await app.goto(broker.url);
  await app.getByTestId("new-project").click();
  await app.getByTestId("project-name").fill("Website");
  await app.getByTestId("project-coordinator").selectOption(linux);
  await app.getByTestId("repo-search").click();
  await app.getByTestId("make-repository").click();
  await broker.turnOff("linux-01");
  await app.getByTestId("sheet-primary").click();

  await expect(app.getByTestId("create-failed")).toHaveText(
    "linux-01 is offline: choose another computer or wait for it",
    { timeout: 40000 },
  );
  await expect(app.getByTestId("sheet-primary")).toBeEnabled();
  const list = await broker.do<Projects>({ projectList: {} });
  expect(list.projects.projects.map((p) => p.name)).toEqual(["Ledger"]);
});

// The project's computer refuses a repository the GitHub App cannot reach. The broker passes the refusal on with its
// code, and the sheet says it in words rather than the general line.
test("New Project says when the GitHub App cannot reach the repository", async ({ app, broker }) => {
  await broker.project("Ledger");
  const linux = await broker.machine("linux-01");
  await app.goto(broker.url);
  await app.getByTestId("new-project").click();
  await app.getByTestId("project-name").fill("Website");
  await app.getByTestId("project-coordinator").selectOption(linux);
  await app.getByTestId("repo-search").click();
  await app.getByTestId("make-repository").click();
  await broker.githubAway(true);
  await app.getByTestId("sheet-primary").click();

  await expect(app.getByTestId("create-failed")).toHaveText(/^The GitHub App can’t push to \S+\/website$/, {
    timeout: 40000,
  });
  await expect(app.getByTestId("sheet-primary")).toBeEnabled();
  await broker.githubAway(false);
});
