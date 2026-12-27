import { MOVES } from "../../../support/pictures.ts";
import { expect, test } from "../../../support/stack.ts";

test.use(MOVES);

test("a remote desktop on a phone: watch, take control, a tap clicks, ⌃ stays down until the next key, and typing goes through", async ({
  page,
  context,
  newBroker,
}) => {
  const broker = await newBroker({ media: true });
  await broker.signIn(context);
  await broker.project("Desk");
  const id = await broker.remoteMachine("studio");
  await broker.stepUp();
  await broker.do({ machineDecide: { machine: id, decision: "update", harnesses: [], remoteDesktop: true } });
  await page.goto(`${broker.url}/machines/${id}`);
  await page.getByTestId("remote-open").click();
  const status = page.getByTestId("remote-status");
  await page.getByTestId("remote-take").tap();
  await expect(status).toHaveText("You have control");

  // The page is a trackpad: a tap clicks where the pointer stands, in the middle to begin with.
  await page.waitForFunction(() => document.getAnimations().length === 0);
  await page.getByTestId("trackpad").tap({ position: { x: 40, y: 160 } });
  const all = () => broker.remoteInputs("studio");
  const inputs = async () => (await all()).filter((l) => !l.startsWith("move"));
  await expect.poll(inputs).toEqual(["button down 1", "button up 1"]);
  const sent = await all();
  expect(sent[sent.indexOf("button down 1") - 1]).toMatch(/^move 327\d\d 327\d\d$/);

  await page.getByTestId("remote-keyboard").tap();
  const ctrl = page.getByTestId("key-ctrl");
  await ctrl.tap();
  await expect(ctrl).toHaveAttribute("aria-pressed", "true");
  await expect.poll(async () => (await inputs()).slice(2)).toEqual(["key down 224"]);
  await page.getByTestId("key-esc").tap();
  await expect(ctrl).toHaveAttribute("aria-pressed", "false");
  await page.keyboard.type("hi");
  await expect
    .poll(async () => (await inputs()).slice(3))
    .toEqual(["key down 41", "key up 41", "key up 224", "text h", "text i"]);

  await page.getByTestId("remote-hand-back").tap();
  await expect(status).toHaveCount(0);
  await expect(page.getByTestId("remote-take")).toBeVisible();
  await page.getByTestId("back").tap();
  await expect(page).toHaveURL(new RegExp(`/machines/${id}$`));
});
