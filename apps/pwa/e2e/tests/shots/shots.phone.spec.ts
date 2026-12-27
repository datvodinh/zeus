// Pictures of every screen at an iPhone's size. Runs only with SHOTS=<dir>.
import { MOVES } from "../../support/pictures.ts";
import { coordinator, screenWorker, worker } from "../../support/scenarios.ts";
import { expect, test } from "../../support/stack.ts";

test.use(MOVES);

const works = JSON.stringify({
  rules: [screenWorker, worker].flatMap((s) => (JSON.parse(s) as { rules: unknown[] }).rules),
});

const dir = process.env.SHOTS;
test.skip(!dir, "set SHOTS to a folder");

test("phone screens", async ({ app, broker }) => {
  test.setTimeout(240_000);
  const p = await broker.project("Billing web");
  await broker.project("Data reports");
  await broker.coordinator(coordinator);
  await broker.machine("linux-02", works);
  await broker.machine("mac-studio", works);
  await app.goto(`${broker.url}/p/${p}`);
  const box = app.getByRole("textbox", { name: "Message" });
  for (const m of ["start: fix Safari checkout", "start: screen check", "start: push the branch"]) {
    await box.fill(m);
    await box.press("Enter");
    await app.waitForTimeout(1500);
  }
  await expect(app.getByTestId("thread-chip").first()).toBeVisible();
  await app.waitForTimeout(3000);
  const shot = async (name: string, path?: string) => {
    if (path !== undefined) await app.goto(`${broker.url}${path}`);
    await app.waitForTimeout(1200);
    await app.screenshot({ path: `${dir}/P-${name}.png` });
  };
  await shot("chat");
  await shot("projects", "/");
  await shot("threads", `/p/${p}/threads`);
  await app.getByTestId("thread-card").filter({ hasText: "fix Safari" }).tap();
  await shot("thread");
  await shot("files", `/p/${p}/files`);
  await shot("schedules", `/p/${p}/schedules`);
  await shot("project-settings", `/p/${p}/settings`);
  await shot("inbox", "/inbox");
  await shot("agenda", "/schedules");
  await shot("machines", "/machines");
  await shot("agents", "/machines/agents");
  await shot("connections", "/machines/connections");
  await shot("settings", "/settings");
  await shot("settings-approvals", "/settings/approvals");
  await app.goto(`${broker.url}/search`);
  await app.getByRole("searchbox", { name: "Search" }).fill("start");
  await shot("search");
});
