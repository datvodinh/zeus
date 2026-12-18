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

  const avatar = async () => {
    const r = await broker.do<{ projects: { projects: { id: string; avatar?: string }[] } }>({
      projectList: {},
    });
    return r.projects.projects.find((x) => x.id === p)?.avatar;
  };
  // A project starts on a Mochi picked from its id, one time in 36 goggles-3: picking that one changes nothing.
  const fill = (await avatar()) === "goggles-3" ? 2 : 3;
  await sheet.getByRole("button", { name: "Goggles" }).click();
  await sheet.getByRole("button", { name: `Fill ${fill}` }).click();
  await sheet.getByTestId("sheet-primary").click();
  await expect(sheet).toHaveCount(0);
  await expect.poll(avatar).toBe(`goggles-${fill}`);
  const tone = new RegExp(`tone-${fill}`);
  const row = app.getByTestId("sidebar").getByTestId("project-row").filter({ hasText: "Billing web" });
  await expect(row.locator(".avatar")).toHaveClass(tone);
  await expect(row.locator(".avatar img")).toHaveAttribute("src", /goggles/);
  await expect(app.getByTestId("project-name-capsule").locator(".avatar")).toHaveClass(tone);

  // The Coordinator row leads to the coordinator's page, which keeps the Mochi when it saves.
  await app.getByTestId("project-name-capsule").click();
  await app.getByTestId("project-coordinator").click();
  await expect(app).toHaveURL(/\/coordinator$/);
});
