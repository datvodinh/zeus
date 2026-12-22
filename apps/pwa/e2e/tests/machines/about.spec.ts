import { hostname } from "node:os";
import { expect, test } from "../../support/stack.ts";

interface About {
  machines: {
    machines?: {
      id: string;
      name: string;
      description?: string;
      labels?: string[];
      hardware?: { cores?: number };
    }[];
  };
}

test("a worker's page: its hardware and load, the description you gave when adding it, labels, a new name", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/workers/new`);
  await expect(app.getByTestId("command")).toContainText("install.sh");
  await app.getByTestId("add-machine-description").fill("Builds the Mac app");
  await broker.pair((await app.getByTestId("command").innerText()).trim(), "build-mac");
  const host = hostname();
  await expect(app.getByTestId("approve-machine")).toContainText(host);
  // What you typed stays while the worker joins.
  await expect(app.getByTestId("add-machine-description")).toHaveValue("Builds the Mac app");
  // The owner's passkey is on the stack's side, not in this browser: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  await app.getByTestId("approve-add").click();
  await app.getByTestId("pair-done").click();
  await app.getByTestId("machine-card").filter({ hasText: host }).click();

  // What the daemon read from this computer, and how busy it says it is.
  const hw = app.getByTestId("machine-hardware");
  await expect(hw).toContainText("Processor");
  await expect(hw).toContainText(/\d+ cores/);
  await expect(hw.getByTestId("meter").filter({ hasText: "Memory" })).toContainText(/\d+% of \d+(\.\d)? GB/);
  await expect(hw.getByTestId("meter").filter({ hasText: "Disk" })).toContainText("free of");
  await expect(app.getByTestId("machine-system")).toContainText("Last SeenNow");

  const desc = app.getByTestId("machine-description");
  await expect(desc).toHaveValue("Builds the Mac app");
  await desc.fill("Builds and signs the Mac app");
  await app.getByTestId("machine-description-save").click();
  await expect(app.getByTestId("machine-description-save")).toHaveCount(0);

  const add = app.getByTestId("machine-label-add");
  await add.fill("room=studio");
  await add.press("Enter");
  await add.fill("no equals sign");
  await add.press("Enter");
  await expect(app.getByTestId("toast")).toContainText("key=value");
  await add.fill("signing=yes");
  await add.press("Enter");
  await expect(app.getByTestId("machine-label")).toHaveText(["room=studio×", "signing=yes×"]);
  await app.getByRole("button", { name: "Remove room=studio" }).click();
  await expect(app.getByTestId("machine-label")).toHaveText(["signing=yes×"]);

  // The page shows a label change at once; the broker has it once the save is through.
  const stored = async () =>
    (await broker.do<About>({ machineList: {} })).machines.machines?.find((x) => x.name === host);
  await expect.poll(async () => (await stored())?.labels).toEqual(["signing=yes"]);
  const m = await stored();
  expect(m?.description).toBe("Builds and signs the Mac app");
  expect(m?.hardware?.cores).toBeGreaterThan(0);

  // It is still there after a reload.
  await app.reload();
  await expect(app.getByTestId("machine-description")).toHaveValue("Builds and signs the Mac app");
  await expect(app.getByTestId("machine-label")).toHaveCount(1);

  // A new name: the broker keeps it, and the list of workers shows it.
  const name = app.getByTestId("machine-name");
  await expect(name).toHaveValue(host);
  await name.fill("  Build Mac ");
  await name.press("Enter");
  await expect(app.getByTestId("machine-name-save")).toHaveCount(0);
  await expect(name).toHaveValue("Build Mac");
  const names = async () =>
    (await broker.do<About>({ machineList: {} })).machines.machines?.map((x) => x.name);
  await expect.poll(names).toContain("Build Mac");
  await app.goto(`${broker.url}/workers`);
  await expect(app.getByTestId("machine-card").filter({ hasText: "Build Mac" })).toHaveCount(1);
});
