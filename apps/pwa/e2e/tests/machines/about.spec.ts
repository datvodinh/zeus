import { hostname } from "node:os";
import { expect, test } from "../../support/stack.ts";

interface About {
  machines: {
    machines?: {
      id: string;
      name: string;
      description?: string;
    }[];
  };
}

test("a machine's page: the words you gave when adding it, a new name, and nothing about its hardware", async ({
  app,
  broker,
}) => {
  await broker.project("Billing web");
  await app.goto(`${broker.url}/machines/new`);
  await expect(app.getByTestId("command")).toContainText("install.sh");
  await broker.pair((await app.getByTestId("command").innerText()).trim(), "build-mac");
  const host = hostname();
  await expect(app.getByTestId("add-machine-sheet")).toContainText(host);
  await app.getByTestId("add-machine-description").fill("Builds the Mac app");
  // The owner's passkey is on the stack's side, not in this browser: confirm there, as a passkey a moment ago.
  await broker.stepUp();
  await app.getByTestId("approve-add").click();
  await app.getByTestId("pair-done").click();
  await app.getByTestId("machine-card").filter({ hasText: host }).click();

  const page = app.getByTestId("machine-detail");
  await expect(page).not.toContainText(/Processor|Memory|Disk|Version/);

  const desc = app.getByTestId("machine-description");
  await expect(desc).toHaveValue("Builds the Mac app");
  await desc.fill("Builds and signs the Mac app");
  await desc.blur();

  // The page shows a change at once; the broker has it once the save is through.
  const stored = async () =>
    (await broker.do<About>({ machineList: {} })).machines.machines?.find((x) => x.name === host);
  await expect.poll(async () => (await stored())?.description).toBe("Builds and signs the Mac app");

  // It is still there after a reload.
  await app.reload();
  await expect(app.getByTestId("machine-description")).toHaveValue("Builds and signs the Mac app");

  // A new name: the broker keeps it, and the list of machines shows it.
  const name = app.getByTestId("machine-name");
  await expect(name).toHaveValue(host);
  await name.fill("  Build Mac ");
  await name.press("Enter");
  await expect(name).toHaveValue("Build Mac");
  const names = async () =>
    (await broker.do<About>({ machineList: {} })).machines.machines?.map((x) => x.name);
  await expect.poll(names).toContain("Build Mac");
  await app.goto(`${broker.url}/machines`);
  await expect(app.getByTestId("machine-card").filter({ hasText: "Build Mac" })).toHaveCount(1);
});
