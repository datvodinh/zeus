import { expect, test } from "../../support/stack.ts";

test("the project's settings under the chat's title change its look: hat, color and item, seen at once everywhere", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  const avatar = async () => {
    const r = await broker.do<{ projects: { projects: { id: string; avatar?: string }[] } }>({
      projectList: {},
    });
    return r.projects.projects.find((x) => x.id === p)?.avatar ?? "";
  };
  // The broker gives every project a look of its own: a hat, a color and an item.
  expect(await avatar()).toMatch(/^[a-z-]+\.[a-z]+\.[a-z]+$/);

  await app.goto(`${broker.url}/p/${p}`);
  const capsule = app.getByTestId("project-name-capsule");
  await capsule.click();
  const pop = app.getByTestId("project-settings");
  await expect(pop.getByTestId("project-name")).toHaveValue("Billing web");
  await pop.getByTestId("project-look").click();
  const picker = pop.getByTestId("look-picker");
  await expect(picker.getByRole("radiogroup", { name: "Color" }).getByRole("radio")).toHaveCount(6);
  await picker.getByTestId("look-wizard").click();
  await picker.getByTestId("tint-rose").click();
  await picker.getByTestId("rack-item").click();
  await picker.getByTestId("look-duck").click();
  await expect(picker.getByTestId("look-duck")).toHaveAttribute("aria-checked", "true");
  await expect.poll(avatar).toBe("wizard.rose.duck");

  const row = app.getByTestId("sidebar").getByTestId("project-row").filter({ hasText: "Billing web" });
  for (const face of [capsule.getByTestId("glass"), row.getByTestId("glass")]) {
    await expect(face).toHaveAttribute("data-hat", "wizard");
    await expect(face).toHaveAttribute("data-color", "rose");
  }
  await pop.getByTestId("settings-back").click();
  await expect(pop.getByTestId("project-look").getByTestId("glass")).toHaveAttribute("data-item", "duck");
});
