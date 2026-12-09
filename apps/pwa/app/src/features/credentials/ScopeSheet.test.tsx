import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { ScopeSheet } from "./ScopeSheet.tsx";

function open(c: ReturnType<typeof credential>) {
  const client = new FakeClient().on("agentList", () => ({
    case: "agents",
    value: { agents: [{ harness: "claude-code" }, { harness: "codex" }, { harness: "codex" }] },
  }));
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

test("with no limits every approved computer and every agent is on; unapproved computers are not offered", async () => {
  open(credential());
  await screen.findByRole("switch", { name: "Codex" });
  expect(screen.getAllByRole("switch").map((s) => s.getAttribute("aria-label"))).toEqual([
    "Studio",
    "Mini",
    "Claude Code",
    "Codex",
    "Ask each time",
  ]);
  expect([checked("Studio"), checked("Mini"), checked("Claude Code"), checked("Codex")]).toEqual([
    "true",
    "true",
    "true",
    "true",
  ]);
  expect(checked("Ask each time")).toBe("false");
});

test("switching one off from All limits the credential to the others", async () => {
  const { client, onSaved, user } = open(credential({ name: "AWS", env: "prod", provider: "aws" }));
  await user.click(await screen.findByRole("switch", { name: "Codex" }));
  await user.click(screen.getByRole("switch", { name: "Mini" }));
  expect([checked("Studio"), checked("Mini"), checked("Claude Code"), checked("Codex")]).toEqual([
    "true",
    "false",
    "true",
    "false",
  ]);
  await user.selectOptions(screen.getByLabelText("Lease length"), "4 hours");
  await user.click(screen.getByRole("switch", { name: "Ask each time" }));
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
  expect(client.sentOf("credentialSet")).toEqual([
    {
      kind: "env_var",
      name: "AWS",
      env: "prod",
      provider: "aws",
      value: "",
      expiresMs: 0n,
      machines: ["Studio"],
      agents: ["claude-code"],
      leaseS: 14400,
      askEachTime: true,
      description: "",
      values: [],
      hosts: [],
      plain: false,
    },
  ]);
});

test("an existing limit shows only its members on, and switching another on adds it", async () => {
  const { client, user } = open(credential({ machines: ["Mini"], agents: ["codex"], leaseS: 900 }));
  await screen.findByRole("switch", { name: "Codex" });
  expect([checked("Studio"), checked("Mini"), checked("Claude Code"), checked("Codex")]).toEqual([
    "false",
    "true",
    "false",
    "true",
  ]);
  expect(screen.getByLabelText<HTMLSelectElement>("Lease length").value).toBe("900");
  await user.click(screen.getByRole("switch", { name: "Studio" }));
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(client.sentOf("credentialSet")).toHaveLength(1));
  expect(client.sentOf("credentialSet")[0]).toMatchObject({
    machines: ["Mini", "Studio"],
    agents: ["codex"],
    leaseS: 900,
  });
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

test("a lease length of zero is shown as one hour", () => {
  open(credential({ leaseS: 0 }));
  expect(screen.getByLabelText<HTMLSelectElement>("Lease length").value).toBe("3600");
});

test("Cancel closes without saving", async () => {
  const { client, onClose, onSaved, user } = open(credential());
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(onClose).toHaveBeenCalledTimes(1);
  expect(onSaved).not.toHaveBeenCalled();
  expect(client.sentOf("credentialSet")).toEqual([]);
});
