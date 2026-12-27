import { MOVES } from "../../support/pictures.ts";
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test } from "../../support/stack.ts";

test.use(MOVES);

test("phone: a thread opens on your own message; the box keeps your draft when you leave and come back", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await expect(app.getByTestId("thread-start").getByTestId("you-message")).toHaveText(
    "start: fix Safari checkout",
  );
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("a draft");

  await app.getByTestId("back").tap();
  await expect(app).toHaveURL(new RegExp(`/p/${p}$`));
  await expect(app.getByTestId("project-name-capsule")).toHaveText("Billing web");
  await expect(box).toHaveValue("");

  await app.getByTestId("thread-chip").tap();
  await expect(app.getByTestId("thread-page")).toBeVisible();
  await expect(box).toHaveValue("a draft");
});
