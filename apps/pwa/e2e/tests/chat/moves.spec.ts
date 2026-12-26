// A chat that fits on the page: what comes, goes or grows moves the others as one page, picture by picture. In 1.30.0
// every new message, Delete and Undo threw them to their new place at once.
import { faults, pictures } from "../../support/pictures.ts";
import { expect, test } from "../../support/stack.ts";

const lines = (count: number) =>
  Array.from({ length: count }, (_, i) => `Line ${i + 1} of the answer: it says what was found.`).join(
    "\n\n",
  );
const coordinator = JSON.stringify({
  rules: [
    { match: ["a few lines"], steps: [{ sleep_ms: 900 }, { text: lines(6) }, { sleep_ms: 900 }] },
    { match: ["many pages"], steps: [{ sleep_ms: 900 }, { text: lines(60) }, { sleep_ms: 900 }] },
    { match: ["chat.message"], steps: [{ sleep_ms: 1 }] },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

test("the messages of a chat move as one page", async ({ app, broker }) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  const says = (text: string) => broker.do({ chatSend: { project: p, text } });
  const mine = (text: string) => app.getByTestId("you-message").filter({ hasText: text });
  await says("First note\nwith a second line\nand a third one");
  await app.goto(`${broker.url}/p/${p}`);
  await expect(mine("First note")).toBeVisible();
  const rests = async () => {
    await expect(app.getByTestId("tail").and(app.locator("[data-mood]"))).toHaveCount(0, { timeout: 30_000 });
    await app.waitForTimeout(700);
  };
  const moves = async (act: () => Promise<unknown>, ms: number) => {
    await rests();
    const film = await pictures(app, act, ms);
    expect(faults(film)).toEqual([]);
    const places = new Set(film.map(({ rows }) => Math.round(rows[0]?.top ?? 0)));
    expect(places.size).toBeGreaterThan(4);
  };

  await moves(() => says("Second note"), 900);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill("Third note\nwith a second line");
  await moves(() => box.press("Enter"), 900);
  await mine("First note").click({ button: "right" });
  await moves(() => app.getByTestId("message-delete").click(), 900);
  await moves(() => app.getByTestId("undo-delete").click(), 900);
  await moves(() => says("Tell me in a few lines."), 2400);
  await moves(() => says("Tell me in many pages."), 2400);
});
