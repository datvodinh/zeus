import { expect, test } from "../../support/stack.ts";

// The project's machine answers "are you there" with "Back." and anything else with "Noted.".
const host = JSON.stringify({
  rules: [
    { match: ["chat.message", "are you there"], steps: [{ mcp: "post_message", args: { text: "Back." } }] },
    { match: ["chat.message"], steps: [{ mcp: "post_message", args: { text: "Noted." } }] },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

// A whole phrase of the list that is nobody's: it passes the checksum and opens nothing.
const others =
  "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about";

test("backup: turn it on and keep the phrase, then restore a project whose machine is gone", async ({
  page,
  context,
  newBroker,
}) => {
  const broker = await newBroker({ args: ["-backup-every=1s"] });
  await broker.signIn(context);
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto(broker.url);
  const first = await broker.machine("linux-01", host);
  await broker.machine("mac-studio", host);
  const p = await broker.project("Billing web", { coordinatorMachine: first });
  await page.goto(`${broker.url}/p/${p}`);
  const box = page.getByRole("textbox", { name: "Message" });
  await box.fill("hello");
  await box.press("Enter");
  await expect(page.getByTestId("coordinator-message").filter({ hasText: "Noted." })).toBeVisible();

  // Off: Glass and one button. On: the words once, with one way out.
  await page.goto(`${broker.url}/settings/backup`);
  await expect(page.getByTestId("backup-off")).toContainText("A sealed copy");
  await page.getByTestId("backup-on").click();
  const sheet = page.getByTestId("phrase-sheet");
  await expect(sheet).toContainText("You see them only once");
  await expect(sheet.getByTestId("sheet-close")).toHaveCount(0);
  const said = await sheet.getByTestId("phrase-words").locator("li").allTextContents();
  const words = said.map((w) => w.replace(/^\d+/, "")).join(" ");
  expect(words.split(" ")).toHaveLength(12);
  await page.keyboard.press("Escape");
  await expect(sheet).toBeVisible();
  await sheet.getByTestId("phrase-copy").click();
  await expect(sheet.getByTestId("phrase-copy")).toHaveText("Copied");
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(words);
  await sheet.getByTestId("phrase-saved").click();
  await expect(sheet).toHaveCount(0);
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe("");
  // The words are kept nowhere in the browser.
  const kept = await page.evaluate(() =>
    JSON.stringify([Object.entries(localStorage), Object.entries(sessionStorage), document.body.innerText]),
  );
  expect(kept).not.toContain(words.split(" ").slice(0, 3).join(" "));

  // The broker has only the public half, and the project's backup shows its time.
  type Backups = { backups: { publicKey?: string; backups?: { project: string; atMs?: string }[] } };
  await expect
    .poll(
      async () =>
        (await broker.do<Backups>({ backupList: {} })).backups.backups?.find((b) => b.project === p)?.atMs,
      { timeout: 60_000 },
    )
    .toBeTruthy();
  await page.reload();
  await expect(page.getByTestId("backup-row")).toContainText("Billing web");
  await expect(page.getByTestId("backup-row")).toContainText(/\d:\d\d/);
  await page.goto(`${broker.url}/p/${p}`);
  await page.getByTestId("project-name-capsule").click();
  await page.getByTestId("project-coordinator").click();
  await expect(page.getByTestId("coordinator-backup")).toContainText(/\d:\d\d/);
  await expect(page.getByTestId("coordinator-move")).not.toContainText("Restore to");
  // The backup that will be restored has the exchange: one made after the answer.
  await page.waitForTimeout(4000);

  // Its machine is gone: the other machine restores it, with the phrase.
  await broker.power("linux-01", "off");
  await expect(page.getByTestId("coordinator-move")).toContainText("Restore to", { timeout: 60_000 });
  await page
    .getByTestId("coordinator-move")
    .getByRole("button", { name: /mac-studio/ })
    .click();
  const restore = page.getByTestId("restore-sheet");
  const field = restore.getByTestId("restore-words");
  await expect(restore.getByTestId("restore-go")).toBeDisabled();
  await field.fill("aban");
  await restore.getByTestId("restore-offers").getByRole("button", { name: "abandon" }).click();
  await expect(field).toHaveValue("abandon ");
  await expect(restore.getByTestId("restore-count")).toHaveText("1 of 12");
  await field.fill(others);
  await restore.getByTestId("restore-go").click();
  await expect(restore.getByTestId("restore-wrong")).toHaveText("These words don’t open the backup.");
  await expect(page.getByTestId("coordinator-now")).toContainText("linux-01");
  await field.fill(words);
  await expect(restore.getByTestId("restore-wrong")).toHaveCount(0);
  await restore.getByTestId("restore-go").click();
  await expect(restore).toHaveCount(0, { timeout: 60_000 });
  await expect(page.getByTestId("coordinator-now")).toContainText("mac-studio", { timeout: 60_000 });
  await expect(page.getByTestId("coordinator-state")).toHaveText("Online");

  // The chat is there with what was said, and it answers from where it was restored.
  await page.goto(`${broker.url}/p/${p}`);
  await expect(page.getByTestId("you-message")).toContainText("hello");
  await expect(page.getByTestId("coordinator-message").filter({ hasText: "Noted." })).toBeVisible();
  await expect(page.getByText(/^Restored from the backup of \d\d:\d\d$/)).toBeVisible();
  await box.fill("are you there");
  await box.press("Enter");
  await expect(page.getByTestId("coordinator-message").filter({ hasText: "Back." })).toBeVisible({
    timeout: 40_000,
  });
  expect(JSON.stringify(await broker.calls("mac-studio"))).toContain("are you there");

  // Turning backup off asks once more on its own row and deletes the sealed copies.
  await page.goto(`${broker.url}/settings/backup`);
  const off = page.getByTestId("backup-turn-off");
  await off.click();
  await expect(off).toHaveText("Turn Off for Every Project");
  await expect(page.getByTestId("backup-list")).toBeVisible();
  await off.click();
  await expect(page.getByTestId("backup-off")).toBeVisible();
  expect((await broker.do<Backups>({ backupList: {} })).backups.backups ?? []).toHaveLength(0);
});
