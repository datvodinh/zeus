import { expect, test } from "../../support/stack.ts";

test("the chat's capsule opens Project Settings; a new Mochi saves with project.update and shows in the row", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await app.goto(`${broker.url}/p/${p}`);
  await app.getByTestId("project-name-capsule").click();
  const sheet = app.getByTestId("project-settings");
  await expect(sheet.getByTestId("project-name")).toHaveValue("Billing web");
  await expect(sheet.getByTestId("mascot-picker").getByRole("button")).toHaveCount(15);
  await expect(sheet.getByTestId("sheet-primary")).toBeDisabled();

  await sheet.getByRole("button", { name: "Goggles" }).click();
  await sheet.getByRole("button", { name: "Fill 3" }).click();
  await sheet.getByTestId("sheet-primary").click();
  await expect(sheet).toHaveCount(0);
  await expect
    .poll(async () => {
      const r = await broker.do<{ projects: { projects: { id: string; avatar?: string }[] } }>({
        projectList: {},
      });
      return r.projects.projects.find((x) => x.id === p)?.avatar;
    })
    .toBe("goggles-3");
  const row = app.getByTestId("sidebar").getByTestId("project-row").filter({ hasText: "Billing web" });
  await expect(row.locator(".avatar")).toHaveClass(/tone-3/);
  await expect(row.locator(".avatar img")).toHaveAttribute("src", /goggles/);
  await expect(app.getByTestId("project-name-capsule").locator(".avatar")).toHaveClass(/tone-3/);

  // The Coordinator row leads to the coordinator's page, which keeps the Mochi when it saves.
  await app.getByTestId("project-name-capsule").click();
  await app.getByTestId("project-coordinator").click();
  await expect(app).toHaveURL(/\/coordinator$/);
});
