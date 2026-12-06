import { expect, test } from "../../support/stack.ts";

type Integration = { integration: { ahead?: number; pullRequest?: { number: number } } };

// The coordinator merges threads' work into the project's integration branch (ADR 0009); you merge that into the
// default branch. The coordinator's page says how far ahead it is, opens the pull request into main, and that pull
// request says where it merges and merges with the one Merge button.
test("you merge the integration branch into main", async ({ app, broker }) => {
  const p = await broker.project("Storefront");
  const repo = await broker.repositoryOf(p);
  await broker.commit(repo, "zeus/integration", "One");
  await broker.commit(repo, "zeus/integration", "Two");

  await app.goto(`${broker.url}/p/${p}/coordinator`);
  const group = app.getByTestId("integration");
  await expect(group.getByTestId("integration-branch")).toContainText("zeus/integration");
  await expect(group.getByTestId("integration-ahead")).toContainText("Ahead of main");
  await expect(group.getByTestId("integration-ahead")).toContainText("2 commits");

  await group.getByTestId("integration-propose").click();
  await expect(app.getByTestId("change-branch")).toHaveText("zeus/integration → main");
  await app.getByTestId("merge").click();
  await expect(app.getByTestId("merge-confirm")).toContainText("Merge into main");
  await app.getByTestId("merge-confirm").click();
  await expect(app.getByTestId("change-state")).toContainText("Merged");

  const now = await broker.do<Integration>({ integrationGet: { project: p } });
  expect(now.integration.ahead ?? 0).toBe(0);
  expect(now.integration.pullRequest).toBeUndefined();
  await app.goto(`${broker.url}/p/${p}/coordinator`);
  await expect(group.getByTestId("integration-ahead")).toContainText("Up to date");
  await expect(group.getByTestId("integration-propose")).toHaveCount(0);
});
