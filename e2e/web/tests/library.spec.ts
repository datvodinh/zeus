import { coordinator, worker } from "./scenarios.ts";
import { expect, startThread, test } from "./stack.ts";

test("Library: a thread's PR shows under All and PRs, search narrows it, a tap opens it", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix the button");
  await expect(app.getByTestId("output-chip").first()).toContainText("PR #486", { timeout: 20_000 });

  await app.goto(`${broker.url}/p/${p}/library`);
  const tile = app.getByTestId("library-tile");
  await expect(tile).toHaveCount(1);
  await expect(tile).toContainText("PR #486");
  await expect(tile).toContainText("start: fix the button");
  await app.getByTestId("filter").click();
  await app.getByTestId("filter-files").click();
  await expect(tile).toHaveCount(0);
  await app.getByTestId("filter").click();
  await app.getByTestId("filter-prs").click();
  await expect(tile).toHaveCount(1);
  await app.getByRole("textbox", { name: "Search" }).fill("nothing like it");
  await expect(tile).toHaveCount(0);
  await app.getByRole("textbox", { name: "Search" }).fill("486");
  await expect(tile).toHaveCount(1);
  const popup = app.waitForEvent("popup");
  await tile.click();
  expect((await popup).url()).toBe("https://example.com/pr/486");

  // The sidebar's Library for every project shows it too.
  await app.goto(`${broker.url}/library`);
  await expect(app.getByTestId("library-tile")).toHaveCount(1);
});
