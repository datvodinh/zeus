import { coordinator, worker } from "../support/scenarios.ts";
import { expect, startThread, test } from "../support/stack.ts";

test("Library: a thread's PR shows under All and PRs, search narrows it, a tap opens it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("output-chip").first()).toContainText("PR #486", { timeout: 20_000 });

  // The Overview's Files tab, beside the chat.
  await app.goto(`${broker.url}/p/${p}/files`);
  const pane = app.getByTestId("pane");
  const tile = pane.getByTestId("library-tile");
  await expect(tile).toHaveCount(1);
  await expect(tile).toContainText("PR #486");
  await expect(tile).toContainText("start: fix the button");
  await pane.getByTestId("filter-files").click();
  await expect(tile).toHaveCount(0);
  await pane.getByTestId("filter-prs").click();
  await expect(tile).toHaveCount(1);
  await pane.getByRole("textbox", { name: "Search" }).fill("nothing like it");
  await expect(tile).toHaveCount(0);
  await pane.getByRole("textbox", { name: "Search" }).fill("486");
  await expect(tile).toHaveCount(1);
  // The pull request's page is outside the test: answer it here.
  await app.context().route("https://example.com/**", (r) => r.fulfill({ body: "ok" }));
  const popup = app.waitForEvent("popup");
  await tile.click();
  expect((await popup).url()).toBe("https://example.com/pr/486");

  // The old every-project address opens the last project's Files, where the Library is.
  await app.goto(`${broker.url}/library`);
  await expect(app.getByTestId("pane").getByTestId("library-tile")).toHaveCount(1);
});
