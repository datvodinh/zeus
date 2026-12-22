import { expect, test } from "../../support/stack.ts";

type Projects = { projects: { projects: { id: string; repository?: string; repos?: string[] }[] } };

// A project made before a project had one repository keeps working, and its chat asks you to choose
// one: the banner names the repositories it has, the sheet starts on one the GitHub App reaches, and once chosen
// the project keeps it and the banner goes.
test("a project from before chooses its one repository", async ({ app, broker }) => {
  const p = await broker.project("Storefront");
  await broker.oldProject(p, ["acme/web", "acme/api"]);
  await app.goto(`${broker.url}/p/${p}`);
  const banner = app.getByTestId("choose-repository");
  await expect(banner).toContainText("Choose one repository for Storefront.");
  await expect(banner).toContainText("It names 2: web, api.");

  await app.getByTestId("choose-repository-open").click();
  const sheet = app.getByTestId("choose-repository-sheet");
  await expect(sheet.getByTestId("repo-chosen")).toContainText("acme/web");
  await sheet.getByTestId("repo-change").click();
  await expect(sheet.getByTestId("repo").filter({ hasText: "web" })).toBeVisible();
  await expect(sheet.getByTestId("make-repository")).toHaveCount(0);
  await app.keyboard.press("Escape");
  await app.getByTestId("sheet-primary").click();

  await expect(banner).toHaveCount(0);
  const list = await broker.do<Projects>({ projectList: {} });
  const made = list.projects.projects.find((x) => x.id === p);
  expect(made?.repository).toBe("acme/web");
  expect(made?.repos).toEqual(["acme/web"]);
});
