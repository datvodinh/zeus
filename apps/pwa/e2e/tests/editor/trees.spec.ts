// The list of trees: the project's trees on the open machine, the rest under "On other machines", finished ones on
// request.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test, threadMenu } from "../../support/stack.ts";

test("a tree on another machine takes the editor there, as the title's menu does; Show Finished adds the done ones", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.editorMachine("dev-box", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await startThread(app, broker, p, "start: fix the receipt");
  await threadMenu(app, "resolve");
  // The next thread can only go to the second machine.
  await broker.power("dev-box", "off");
  await broker.editorMachine("lab-box", worker);
  await startThread(app, broker, p, "start: fix the refund");
  await broker.power("dev-box", "on");
  type List = { machines: { machines?: { name: string; online?: boolean }[] } };
  const online = async () =>
    (await broker.do<List>({ machineList: {} })).machines.machines?.find((m) => m.name === "dev-box")?.online;
  await expect.poll(online, { timeout: 60_000 }).toBe(true);
  await broker.stepUp();

  await app.goto(`${broker.url}/p/${p}/editor`);
  const panel = app.getByTestId("trees-panel");
  const at = app.getByTestId("editor-page").getByTestId("editor-machine");
  await at.click({ timeout: 20_000 });
  await expect(app.getByRole("menuitemradio")).toHaveText(["dev-box", "lab-box"]);
  await app.getByRole("menuitemradio", { name: "dev-box" }).click();
  await expect(at).toContainText("VS Code on dev-box");
  await expect(panel.getByTestId("tree")).toHaveText([/start: fix Safari checkout/]);
  await expect(panel.getByTestId("tree-away")).toContainText("lab-box");
  const inside = app.getByTestId("editor-frame").contentFrame();
  await expect(inside.locator("#trees")).toHaveText("start: fix Safari checkout");

  await panel.getByTestId("show-finished").click();
  await expect(panel.getByTestId("tree")).toHaveCount(2);
  await expect(inside.locator("#trees")).toContainText("start: fix the receipt");
  await panel.getByTestId("show-finished").click();

  await panel.getByTestId("tree-away").click();
  await expect(at).toContainText("VS Code on lab-box");
  await expect(panel.getByTestId("tree")).toHaveText([/start: fix the refund/]);
  await expect(inside.locator("#trees")).toHaveText("start: fix the refund");
});
