import type { Page } from "@playwright/test";
import { expect, test } from "../../support/stack.ts";

type Projects = { projects: { projects: { id: string; name: string }[] } };

async function website(app: Page, machine: string) {
  await app.getByTestId("new-project").click();
  const sheet = app.getByTestId("new-project-sheet");
  await sheet.getByTestId("project-name").fill("Website");
  await expect(sheet.getByTestId("project-code")).toContainText("acme/website");
  await sheet.getByTestId("project-coordinator").selectOption(machine);
  return sheet;
}

// The broker holds no project: a new one needs a machine from its first moment. The machine chosen for its
// coordinator went offline while the sheet was open, so the broker refuses it in its own words and nothing is made.
test("New Project is refused while the chosen machine is offline", async ({ app, broker }) => {
  await broker.project("Ledger");
  const linux = await broker.machine("linux-01");
  await app.goto(broker.url);
  const sheet = await website(app, linux);
  await broker.turnOff("linux-01");
  await sheet.getByTestId("sheet-primary").click();

  await expect(sheet.getByTestId("create-failed")).toHaveText(
    "linux-01 is offline: choose another machine or wait for it",
    { timeout: 40000 },
  );
  await expect(sheet.getByTestId("sheet-primary")).toBeEnabled();
  const list = await broker.do<Projects>({ projectList: {} });
  expect(list.projects.projects.map((p) => p.name)).toEqual(["Ledger"]);
});

// The project's machine refuses a repository the GitHub App cannot reach. The broker passes the refusal on whole, and
// the sheet says what the machine said rather than only that it failed.
test("New Project says when the GitHub App cannot reach the repository", async ({ app, broker }) => {
  await broker.project("Ledger");
  const linux = await broker.machine("linux-01");
  await app.goto(broker.url);
  const sheet = await website(app, linux);
  await broker.githubAway(true);
  await sheet.getByTestId("sheet-primary").click();

  await expect(sheet.getByTestId("create-failed")).toHaveText(
    /^Couldn’t start the project: could not make \S+\/website: .+/,
    {
      timeout: 40000,
    },
  );
  await expect(sheet.getByTestId("sheet-primary")).toBeEnabled();
  await broker.githubAway(false);
});

// The code of a new project is a new private repository named after it, until one that is there is picked; a
// repository another project has can't be picked.
test("New Project takes a repository that is there: search finds it, and the project is named after it", async ({
  app,
  broker,
}) => {
  const ledger = await broker.project("Ledger");
  for (const name of ["pricing-study", "billing-web"]) await broker.repository(name);
  await app.goto(broker.url);
  await app.getByTestId("new-project").click();
  const sheet = app.getByTestId("new-project-sheet");
  await expect(sheet.getByTestId("sheet-primary")).toBeDisabled();
  await sheet.getByTestId("project-code").click();
  const search = sheet.getByTestId("repo-search");
  const rows = sheet.getByTestId("repo");
  const taken = (await broker.repositoryOf(ledger)).split("/")[1] ?? "";
  await search.fill(taken);
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText("Ledger");
  await expect(rows).toBeDisabled();
  await search.fill("bill");
  await expect(rows).toHaveCount(1);
  await rows.click();
  await expect(sheet.getByTestId("project-code")).toContainText("acme/billing-web");
  await expect(sheet.getByTestId("project-name")).toHaveValue("Billing web");
  await sheet.getByTestId("sheet-primary").click();
  await expect(app.getByTestId("project-name-capsule").getByTestId("title")).toHaveText("Billing web");
  await expect(app.getByTestId("chat-status")).toHaveText("acme/billing-web");
});
