import type { Page } from "@playwright/test";
import { MOVES } from "../../../support/pictures.ts";
import { expect, test } from "../../../support/stack.ts";

test.use(MOVES);

/** The color in the middle of the video: the stand-in computer is blue, and green while a button is held. */
const shown = (page: Page) =>
  page.getByTestId("remote-video").evaluate((v) => {
    const video = v as HTMLVideoElement;
    if (!video.videoWidth) return "nothing";
    const c = document.createElement("canvas");
    const g = c.getContext("2d");
    if (!g) return "no canvas";
    c.width = video.videoWidth;
    c.height = video.videoHeight;
    g.drawImage(video, 0, 0);
    const [r = 0, gr = 0, b = 0] = g.getImageData(c.width / 2, c.height / 2, 1, 1).data;
    if (b > r && b > gr) return "blue";
    return gr > r && gr > b ? "green" : `${r} ${gr} ${b}`;
  });

test("a computer's remote desktop: turned on with the passkey, its picture and Open, video, and the mouse and keys go to it while you control it", async ({
  page,
  context,
  newBroker,
}) => {
  const broker = await newBroker({ media: true });
  await broker.signIn(context);
  await broker.project("Desk");
  const id = await broker.remoteMachine("studio");
  await page.goto(`${broker.url}/machines/${id}`);
  await expect(page.getByTestId("machine-hardware")).toBeVisible();
  await expect(page.getByTestId("remote-desktop")).toHaveCount(0);

  await page.goto(`${broker.url}/machines/${id}/details`);
  const toggle = page.getByRole("switch", { name: "Remote desktop" });
  await expect(toggle).toHaveAttribute("aria-checked", "false");
  await toggle.click();
  // The owner's passkey is on the stack's side, not in this browser: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  await page.getByTestId("remote-on-continue").click();
  await expect(toggle).toHaveAttribute("aria-checked", "true");
  await page.goto(`${broker.url}/machines/${id}`);
  const entry = page.getByTestId("remote-desktop");
  await expect(entry.getByTestId("remote-line")).toHaveText("Ready");
  await expect(entry.locator("img")).toHaveAttribute("src", /^data:image\/jpeg/);

  await entry.getByTestId("remote-open").click();
  await expect(page).toHaveURL(new RegExp(`/machines/${id}/remote$`));
  await expect(page.getByTestId("remote-status")).toHaveText(/^Watching · \d+ fps · H\.264$/);
  await expect.poll(() => shown(page)).toBe("blue");

  // Watching sends nothing.
  const picture = page.getByTestId("remote-picture");
  await picture.click();
  await page.keyboard.press("a");
  await page.getByTestId("remote-take").click();
  await expect(page.getByTestId("remote-status")).toHaveText(/^You have control/);
  expect(await broker.remoteInputs("studio")).toEqual([]);

  // A button and a modifier stay down on the computer for as long as they are held.
  const box = await picture.boundingBox();
  if (!box) throw new Error("no picture");
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await expect.poll(() => shown(page)).toBe("green");
  await page.mouse.up();
  await expect.poll(() => shown(page)).toBe("blue");
  await page.keyboard.down("Control");
  await page.keyboard.press("k");
  await page.keyboard.up("Control");
  await page.mouse.wheel(0, 100);
  const rest = async () => (await broker.remoteInputs("studio")).filter((l) => !l.startsWith("move"));
  await expect
    .poll(rest)
    .toEqual([
      "button down 1",
      "button up 1",
      "key down 224",
      "key down 14",
      "key up 14",
      "key up 224",
      "wheel 0 -120",
    ]);
  // Ctrl+K went to the computer, and did not open the app's own search.
  await expect(page.getByTestId("palette")).toHaveCount(0);
  // Where it was pressed comes right before the press.
  const all = await broker.remoteInputs("studio");
  const move = all[all.indexOf("button down 1") - 1]?.split(" ");
  expect(Math.abs(Number(move?.[1]) - 32768)).toBeLessThan(400);
  expect(Math.abs(Number(move?.[2]) - 32768)).toBeLessThan(400);

  // What is held is let go when control goes back.
  await page.keyboard.down("Shift");
  await page.getByTestId("remote-hand-back").click();
  await expect.poll(async () => (await rest()).slice(7, 9)).toEqual(["key down 225", "release all"]);
  await expect(page.getByTestId("remote-status")).toHaveText(/^Watching/);
  await page.keyboard.up("Shift");

  await page.getByTestId("remote-more").click();
  await page.getByTestId("remote-sound").click();
  await expect(page.getByTestId("remote-video")).toHaveJSProperty("muted", true);

  // Turned off while it is open, the view says so.
  await broker.do({
    machineDecide: { machine: id, decision: "update", harnesses: [], remoteDesktop: false },
  });
  await expect(page.getByTestId("remote-failed")).toContainText("Remote Desktop is off");
});

test("a remote desktop that cannot be reached says why, and Try Again tries again", async ({
  app,
  broker,
}) => {
  await broker.project("Desk");
  const id = await broker.remoteMachine("studio");
  await broker.stepUp();
  await broker.do({ machineDecide: { machine: id, decision: "update", harnesses: [], remoteDesktop: true } });
  await app.goto(`${broker.url}/machines/${id}/remote`);
  const failed = app.getByTestId("remote-failed");
  await expect(failed).toContainText("The server has no remote desktop");
  await broker.turnOff("studio");
  await expect(failed).toContainText("studio is offline");
  await app.getByTestId("remote-retry").click();
  await expect(failed).toContainText("studio is offline");
  await app.getByTestId("back").click();
  await expect(app).toHaveURL(new RegExp(`/machines/${id}$`));
  await expect(app.getByTestId("remote-open")).toBeDisabled();
});
