import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { FilesButtons } from "./FilesButtons.tsx";

const studio = { id: "m1", name: "Studio", editor: true, online: true, status: "approved" };

const client = (machine: object) =>
  new FakeClient().on("machineList", () => ({ case: "machines", value: { machines: [machine] } }));

test("an approved machine that is on and has an editor opens the project in it", async () => {
  renderScreen(<FilesButtons project="p1" />, { client: client(studio), wide: true });
  await userEvent.click(await screen.findByTestId("files-more"));
  await userEvent.click(screen.getByTestId("files-editor"));
  expect(location.pathname).toBe("/p/p1/editor");
});

test.each([
  ["off", { online: false }],
  ["not approved", { status: "pending" }],
  ["without an editor", { editor: false }],
  ["seen from a phone", {}, false],
] as [string, object, boolean?][])("a machine that is %s offers no editor", async (_, over, wide = true) => {
  const c = client({ ...studio, ...over });
  renderScreen(<FilesButtons project="p1" />, { client: c, wide });
  await waitFor(() => expect(c.sentOf("machineList")).toHaveLength(1));
  expect(screen.getByTestId("add-file")).toBeTruthy();
  expect(screen.queryByTestId("files-more")).toBeNull();
});
