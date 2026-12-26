import { expect, test } from "../../../support/stack.ts";

test("a remote desktop on a phone: watch, take control, a tap clicks there, ⌃ stays down until the next key, and typing goes through", async ({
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
  await expect(status).toHaveText("Watching");
  await page.getByTestId("remote-take").click();
  await expect(status).toHaveText("You’re in control");

  const picture = await page.getByTestId("remote-picture").boundingBox();
  if (!picture) throw new Error("no picture");
  await page.touchscreen.tap(picture.x + picture.width / 4, picture.y + picture.height / 2);
  const all = () => broker.remoteInputs("studio");
  const inputs = async () => (await all()).filter((l) => !l.startsWith("move"));
  await expect.poll(inputs).toEqual(["button down 1", "button up 1"]);
  const sent = await all();
  expect(sent[sent.indexOf("button down 1") - 1]).toMatch(/^move 16\d{3} 32\d{3}$/);

  await page.getByTestId("remote-keyboard").tap();
  await page.getByTestId("key-ctrl").tap();
  await expect(status).toHaveText("You’re in control · ⌃ held");
  await expect.poll(async () => (await inputs()).slice(2)).toEqual(["key down 224"]);
  await page.getByTestId("key-esc").tap();
  await expect(status).toHaveText("You’re in control");
  await page.keyboard.type("hi");
  await expect
    .poll(async () => (await inputs()).slice(3))
    .toEqual(["key down 41", "key up 41", "key up 224", "text h", "text i"]);

  await page.getByTestId("remote-full").tap();
  await expect(page.getByTestId("title")).toHaveCount(0);
  await page.getByTestId("remote-full-exit").tap();
  await page.getByTestId("remote-hand-back").tap();
  await expect(status).toHaveText("Watching");
  await page.getByTestId("remote-back").tap();
  await expect(page).toHaveURL(new RegExp(`/machines/${id}$`));
});
