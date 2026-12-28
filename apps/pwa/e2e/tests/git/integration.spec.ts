import { expect, test } from "../../support/stack.ts";

type Integration = { integration: { ahead?: number; pullRequest?: { number: number } } };

// The coordinator merges threads' work into the project's integration branch; you merge that into the default branch.
// The project's settings say how many commits are not in main yet and open the pull request, which merges with the one
// Merge button.
test("you merge the integration branch into main", async ({ app, broker }) => {
  const p = await broker.project("Storefront");
  const repo = await broker.repositoryOf(p);
  await broker.commit(repo, "zeus/integration", "One");
  await broker.commit(repo, "zeus/integration", "Two");

  await app.goto(`${broker.url}/p/${p}/settings`);
  await app.evaluate(() => localStorage.setItem("e2eUndoSeconds", "0.2"));
  const group = app.getByTestId("integration");
  await expect(group.getByTestId("project-code")).toContainText(repo);
  await expect(group.getByTestId("integration-ahead")).toHaveText("2 commits not in main yet");

  await group.getByTestId("integration-propose").click();
  const page = app.getByTestId("change");
  await expect(page.getByTestId("change-state")).toContainText("into main.");
  await page.getByTestId("merge").click();
  await expect(page.getByTestId("change-state")).toContainText("Merged just now");

  const now = await broker.do<Integration>({ integrationGet: { project: p } });
  expect(now.integration.ahead ?? 0).toBe(0);
  expect(now.integration.pullRequest).toBeUndefined();
  await app.goto(`${broker.url}/p/${p}/settings`);
  await expect(group.getByTestId("project-code")).toBeVisible();
  await expect(group.getByTestId("integration-ahead")).toHaveCount(0);
  await expect(group.getByTestId("integration-propose")).toHaveCount(0);
});
