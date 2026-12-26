// A chat that fits on the page goes along with the message box when the keyboard comes and goes. In 1.30.0 its messages
// ran ahead of the box.
import { faults, pictures } from "../../support/pictures.ts";
import { expect, test } from "../../support/stack.ts";

const coordinator = JSON.stringify({ rules: [{ match: ["chat.message"], steps: [{ text: "Noted." }] }] });

test("the messages of a short chat keep their distance to the box while the keyboard moves it", async ({
  app,
  broker,
}) => {
  const p = await broker.project("Billing web");
  await broker.coordinator(coordinator);
  await broker.do({ chatSend: { project: p, text: "First note" } });
  await app.goto(`${broker.url}/p/${p}`);
  await expect(app.getByText("Noted.")).toBeVisible();
  await expect(app.getByTestId("tail").and(app.locator("[data-mood]"))).toHaveCount(0, { timeout: 30_000 });
  await app.waitForTimeout(700);
  for (const high of [240, 0]) {
    const film = await pictures(
      app,
      () => app.evaluate((px) => document.documentElement.style.setProperty("--keys", `${px}px`), high),
      900,
    );
    expect(faults(film)).toEqual([]);
    const apart = film.map(({ box, rows }) => box - (rows.at(-1)?.bottom ?? 0));
    expect(Math.max(...apart) - Math.min(...apart)).toBeLessThan(3);
    const [first, last] = [film[0]?.box ?? 0, film.at(-1)?.box ?? 0];
    expect(Math.abs(first - last)).toBe(240);
  }
});
