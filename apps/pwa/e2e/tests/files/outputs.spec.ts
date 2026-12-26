// What the agents made that is no file: pull requests and links, listed under the files in All Files.
import { gitCoordinator, refund } from "../../support/git.ts";
import { coordinator, worker } from "../../support/scenarios.ts";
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

test("a pull request two threads recorded is one row with its state, and opens its page", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web", { repository: "acme/web", makeRepository: false });
  await broker.coordinator(gitCoordinator);
  await broker.machine("linux-01", pullWorker, [], false, [], ["claude-code"], "", ["acme/web"]);
  await broker.pull("acme/web#142", refund());
  for (const thread of ["start: fix the refund", "start: test the refund"]) {
    await startThread(app, broker, p, thread);
    await expect(app.getByTestId("thread-page").getByTestId("output-chip")).toContainText("PR #142");
  }

  await app.goto(`${broker.url}/p/${p}/files/all`);
  const row = app.getByTestId("library-tile");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("Refund in the invoice currency");
  await expect(row).toContainText("#142, Open, 2 threads");
  await broker.pull("acme/web#142", refund({ merged: true }));
  await app.reload();
  await expect(row).toContainText("#142, Merged, 2 threads");
  await row.click();
  await expect(app.getByTestId("change-title")).toHaveText("Refund in the invoice currency");
});

test("a pull request of a repository that is not the project's opens where it is; the old address forwards", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("thread-page").getByTestId("output-chip")).toContainText("PR #486");

  await app.goto(`${broker.url}/p/${p}/outputs`);
  await expect(app).toHaveURL(new RegExp(`/p/${p}/files$`));
  await app.getByTestId("all-files").click();
  const row = app.getByTestId("library-tile");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("PR #486");
  await expect(row).toContainText("start: fix the button");
  // Its page is outside the test: answer it here.
  await app.context().route("https://example.com/**", (r) => r.fulfill({ body: "ok" }));
  const popup = app.waitForEvent("popup");
  await row.click();
  expect((await popup).url()).toBe("https://example.com/pr/486");
});
