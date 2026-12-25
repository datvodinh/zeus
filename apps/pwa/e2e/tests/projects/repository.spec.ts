import { expect, test } from "../../support/stack.ts";

type Projects = { projects: { projects: { id: string; repository?: string; repos?: string[] }[] } };

// A project made before a project had one repository keeps working, and its chat asks you to choose one: the card
// names the repositories it has, the sheet starts on one the GitHub App reaches, and once chosen the card goes.
test("a project from before chooses its one repository", async ({ app, broker }) => {
  const p = await broker.project("Storefront");
  await broker.oldProject(p, ["acme/web", "acme/api"]);
  await app.goto(`${broker.url}/p/${p}`);
  const card = app.getByTestId("choose-repository");
  await expect(card).toContainText("Choose one repository for Storefront");
  await expect(card).toContainText("It names 2: web, api.");
  await expect(app.getByTestId("first-message")).toHaveCount(0);

  await app.getByTestId("choose-repository-open").click();
  const sheet = app.getByTestId("choose-repository-sheet");
  await expect(sheet.getByRole("radio", { checked: true })).toContainText("web");
  await expect(sheet.getByTestId("make-repository")).toHaveCount(0);
  await sheet.getByTestId("sheet-primary").click();

  await expect(card).toHaveCount(0);
  await expect(app.getByTestId("chat-status")).toHaveText("acme/web");
  const list = await broker.do<Projects>({ projectList: {} });
  const made = list.projects.projects.find((x) => x.id === p);
  expect(made?.repository).toBe("acme/web");
  expect(made?.repos).toEqual(["acme/web"]);
});

// Closed once, the card stays away: in another open window, after a reload, and the project's settings still choose.
test("a closed card stays away everywhere, and the settings still choose the repository", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Storefront");
  await broker.oldProject(p, []);
  const other = await app.context().newPage();
  for (const page of [app, other]) {
    await page.goto(`${broker.url}/p/${p}`);
    await expect(page.getByTestId("choose-repository")).toBeVisible();
  }
  await app.getByTestId("choose-repository-close").click();
  for (const page of [app, other]) await expect(page.getByTestId("choose-repository")).toHaveCount(0);
  await app.reload();
  await expect(app.getByTestId("new-chat")).toBeVisible();
  await expect(app.getByTestId("choose-repository")).toHaveCount(0);

  await app.getByTestId("project-name-capsule").click();
  const code = app.getByTestId("project-code");
  await expect(code).toContainText("None");
  await code.click();
  const sheet = app.getByTestId("choose-repository-sheet");
  await sheet.getByRole("radio", { name: /storefront/ }).click();
  await sheet.getByTestId("sheet-primary").click();
  await expect(sheet).toHaveCount(0);
  await expect(code).toContainText("acme/storefront");
});
