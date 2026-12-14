// The Overview's Outputs tab: what the agents made, a pull request once with its state, branch and threads.
import { gitCoordinator, refund } from "../../support/git.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test.use({ codeHost: true });

const pullWorker = JSON.stringify({
  rules: [
    {
      match: ["start:"],
      steps: [
        {
          mcp: "report_output",
          args: { kind: "pr", name: "PR #142", url: "https://github.com/acme/web/pull/142" },
        },
        { text: "Opened it." },
      ],
    },
  ],
});

test("a pull request two threads recorded is one tile with its state, its branch and both threads", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web", { repository: "acme/web", makeRepository: false });
  await broker.coordinator(gitCoordinator);
  await broker.machine("linux-01", pullWorker, [], false, [], ["claude-code"], "", ["acme/web"]);
  await broker.pull("acme/web#142", refund());
  await startThread(app, broker, p, "start: fix the refund");
  await expect(app.getByTestId("output-chip").first()).toContainText("PR #142", { timeout: 20_000 });
  await startThread(app, broker, p, "start: test the refund");
  await expect(app.getByTestId("output-chip").first()).toContainText("PR #142", { timeout: 20_000 });

  await app.goto(`${broker.url}/p/${p}/files`);
  await expect(app.getByTestId("library-tile")).toHaveCount(0);
  await app.getByTestId("overview-outputs").click();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/outputs$`));
  const tile = app.getByTestId("pane").getByTestId("library-tile");
  await expect(tile).toHaveCount(1);
  await expect(tile.getByTestId("pr-state")).toContainText("Open");
  await expect(tile.getByTestId("pr-branch")).toHaveText("fix-rounding → main");
  await expect(tile.getByTestId("pr-threads")).toHaveText("From 2 threads");

  await broker.pull("acme/web#142", refund({ merged: true }));
  await app.reload();
  await expect(app.getByTestId("pane").getByTestId("library-tile").getByTestId("pr-state")).toContainText(
    "Merged",
  );
});
