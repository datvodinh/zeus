import { expect, test } from "../../support/stack.ts";

type Network = { blocked?: string[]; onlyListedHosts?: boolean };

test("Approvals: add and remove a blocked website, a refused entry's line, and Block every website", async ({
  app,
  broker,
}) => {
  const network = async () =>
    (await broker.do<{ settings: { network?: Network } }>({ settingsGet: {} })).settings.network ?? {};
  await broker.project("Billing web");
  await app.goto(`${broker.url}/settings`);
  await app.getByTestId("go-approvals").click();

  const field = app.getByTestId("add-host");
  await field.fill("*.Tracker.io");
  await field.press("Enter");
  await expect(app.getByTestId("blocked-host")).toHaveText(["*.tracker.io"]);
  await expect.poll(async () => (await network()).blocked).toEqual(["*.tracker.io"]);
  await expect(field).toHaveValue("");

  await field.fill("ftp://files.acme.com");
  await field.press("Enter");
  await expect(app.getByTestId("add-host-error")).toHaveText("ftp://files.acme.com is not a host");
  await expect(field).toHaveValue("ftp://files.acme.com");
  expect((await network()).blocked).toEqual(["*.tracker.io"]);

  await field.fill("ads.example.com");
  await field.press("Enter");
  await expect(app.getByTestId("blocked-host")).toHaveCount(2);
  await app.getByRole("button", { name: "Remove *.tracker.io" }).click();
  await expect(app.getByTestId("blocked-host")).toHaveText(["ads.example.com"]);

  const listed = app.getByRole("switch", { name: "Block every website" });
  await expect(listed).toHaveAttribute("aria-checked", "false");
  await listed.click();
  await expect(listed).toHaveAttribute("aria-checked", "true");
  await expect.poll(network).toMatchObject({ blocked: ["ads.example.com"], onlyListedHosts: true });
  await app.reload();
  await expect(listed).toHaveAttribute("aria-checked", "true");
});
