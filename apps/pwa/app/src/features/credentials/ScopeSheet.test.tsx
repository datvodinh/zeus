import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { ScopeSheet } from "./ScopeSheet.tsx";

function open(c: ReturnType<typeof credential>) {
  const client = new FakeClient();
  client.fleet = fleetView({
    machines: [
      machineVm({ id: "m1", name: "Studio" }),
      machineVm({ id: "m2", name: "Mini" }),
      machineVm({ id: "m3", name: "Stranger", status: "pending" }),
    ],
  });
  const onClose = vi.fn();
  const onSaved = vi.fn();
  renderScreen(<ScopeSheet c={c} onClose={onClose} onSaved={onSaved} />, { client });
  return { client, onClose, onSaved, user: userEvent.setup() };
}

const checked = (name: string) => screen.getByRole("switch", { name }).getAttribute("aria-checked");

test("with no limits every approved computer is on; unapproved computers, agents and lease lengths are not offered", () => {
  open(credential());
  expect(screen.getAllByRole("switch").map((s) => s.getAttribute("aria-label"))).toEqual(["Studio", "Mini"]);
  expect([checked("Studio"), checked("Mini")]).toEqual(["true", "true"]);
  expect(screen.queryByLabelText("Lease length")).toBeNull();
});

test("switching one off from All limits the credential to the others", async () => {
  const { client, onSaved, user } = open(credential({ name: "AWS", provider: "aws" }));
  await user.click(screen.getByRole("switch", { name: "Mini" }));
  expect([checked("Studio"), checked("Mini")]).toEqual(["true", "false"]);
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
  expect(client.sentOf("credentialSet")).toEqual([
    {
      kind: "connection",
      name: "AWS",
      provider: "aws",
      value: "",
      expiresMs: 0n,
      machines: ["Studio"],
      description: "",
      values: [],
      hosts: [],
      plain: false,
    },
  ]);
});

test("an existing limit shows only its members on, and switching another on adds it", async () => {
  const { client, user } = open(credential({ machines: ["Mini"] }));
  expect([checked("Studio"), checked("Mini")]).toEqual(["false", "true"]);
  await user.click(screen.getByRole("switch", { name: "Studio" }));
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(client.sentOf("credentialSet")).toHaveLength(1));
  expect(client.sentOf("credentialSet")[0]).toMatchObject({ machines: ["Mini", "Studio"] });
});

test("a connection keeps its description, hosts and visibility, and sends no values", async () => {
  const { client, user } = open(
    credential({
      kind: "connection",
      name: "db",
      description: "The shop DB",
      hosts: ["db.internal"],
      plain: true,
    }),
  );
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(client.sentOf("credentialSet")).toHaveLength(1));
  expect(client.sentOf("credentialSet")[0]).toMatchObject({
    description: "The shop DB",
    values: [],
    hosts: ["db.internal"],
    plain: true,
    value: "",
  });
});

test("Cancel closes without saving", async () => {
  const { client, onClose, onSaved, user } = open(credential());
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(onClose).toHaveBeenCalledTimes(1);
  expect(onSaved).not.toHaveBeenCalled();
  expect(client.sentOf("credentialSet")).toEqual([]);
});
