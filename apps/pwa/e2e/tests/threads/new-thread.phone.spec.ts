import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

test("the plus opens the empty New thread page; back leaves nothing; the first message starts it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("open-threads").tap();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await expect(app.getByTestId("title")).toHaveText("Billing web");
  await expect(app.getByTestId("threads-empty")).toBeVisible();

  await app.getByTestId("new-thread").tap();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads/new$`));
  await expect(app.getByTestId("thread-capsule")).toHaveText("New thread");
  const box = app.getByRole("textbox", { name: "What should it do?" });
  await expect(box).toBeFocused();

  await app.getByTestId("back").tap();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await expect(app.getByTestId("threads-empty")).toBeVisible();

  await app.getByTestId("new-thread").tap();
  await box.fill("Check the build. Then report.");
  await box.press("Enter");
  await expect(app).toHaveURL(/\/t\/[^/]+$/);
  await expect(app.getByTestId("title")).toHaveText("Check the build");
  await app.goBack();
  await expect(app).toHaveURL(new RegExp(`/p/${p}/threads$`));
  await expect(app.getByTestId("thread-card").filter({ hasText: "Check the build" })).toHaveCount(1);
});
