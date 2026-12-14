// The Trees panel: the project's trees on the open computer, the rest greyed under the computer that holds them,
// finished trees on request.
import { coordinator, worker } from "../../support/scenarios.ts";
import { expect, startThread, test, threadMenu } from "../../support/stack.ts";

test("trees on another computer are greyed out and switch the editor there; Show Finished adds the done ones", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.editorMachine("dev-box", worker);
  await startThread(app, broker, p, "start: fix Safari checkout");
  await startThread(app, broker, p, "start: fix the receipt");
  await threadMenu(app, "resolve");
  // The next thread can only go to the second computer.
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
  await expect(app.getByTestId("editor-machine").locator("option")).toHaveText(["dev-box", "lab-box"], {
    timeout: 20_000,
  });
  await app.getByTestId("editor-machine").selectOption({ label: "dev-box" });
  await expect(panel.getByTestId("tree")).toHaveText([/start: fix Safari checkout/]);
  await expect(panel.getByTestId("tree-away")).toContainText("On lab-box");
  const inside = app.getByTestId("editor-frame").contentFrame();
  await expect(inside.locator("#trees")).toHaveText("start: fix Safari checkout");

  await panel.getByTestId("show-finished").click();
  await expect(panel.getByTestId("tree")).toHaveCount(2);
  await expect(inside.locator("#trees")).toContainText("start: fix the receipt");
  await panel.getByTestId("show-finished").click();

  await panel.getByTestId("tree-away").click();
  await expect(app.getByTestId("editor-machine")).toHaveValue(/.+/);
  await expect(panel.getByTestId("tree")).toHaveText([/start: fix the refund/]);
  await expect(inside.locator("#trees")).toHaveText("start: fix the refund");
});
