import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { CredentialDetail } from "./CredentialDetail.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

const NOW = 1_000_000_000;
const min = (n: number) => BigInt(NOW + n * 60_000);

function show(c: ReturnType<typeof credential>) {
  const client = new FakeClient().on("agentList", () => ({
    case: "agents",
    value: { agents: [{ harness: "claude-code" }, { harness: "codex" }] },
  }));
  client.fleet = fleetView({
    machines: [machineVm({ name: "Studio" }), machineVm({ id: "m2", name: "Mini" })],
  });
  const onChanged = vi.fn();
  renderScreen(<CredentialDetail c={c} now={NOW} onChanged={onChanged} />, { client });
  return { client, onChanged, user: userEvent.setup() };
}

const head = () => screen.getByTestId("credential-detail").querySelector(".l2")?.textContent;
const value = (label: string) =>
  screen.getByText(label, { selector: ".mcell > span:first-child" }).parentElement?.querySelector(".v")
    ?.textContent;

test.each([
  [{ kind: "env_var", env: "prod", hint: "9f2c" }, "Environment variable · Prod · ••••9f2c"],
  [{ kind: "github_token", env: "" }, "GitHub"],
  [{ kind: "oauth", env: "staging" }, "oauth · Staging"],
])("the head of %j reads %s", (over, want) => {
  show(credential(over));
  expect(head()).toBe(want);
});

test("a credential nobody holds says Not in use and offers no Revoke", () => {
  show(
    credential({ leases: [{ run: "old", machineName: "Studio", issuedMs: min(-60), expiresMs: min(-1) }] }),
  );
  expect(screen.getByTestId("leases").textContent).toBe("Leases nowNot in use");
  expect(screen.queryByTestId("revoke-all")).toBeNull();
});

test("live leases show who holds them and the time left; expired ones are left out", () => {
  show(
    credential({
      leases: [
        {
          run: "r1",
          machineName: "Studio",
          harness: "claude-code",
          threadTitle: "Fix login",
          issuedMs: min(-30),
          expiresMs: min(30),
        },
        { run: "r2", machineName: "", harness: "mystery", issuedMs: min(-10), expiresMs: min(120) },
        { run: "r3", machineName: "Gone", issuedMs: min(-60), expiresMs: min(0) },
      ],
    }),
  );
  const text = screen.getByTestId("leases").textContent;
  expect(text).toContain("Studio · Claude Code · Fix login");
  expect(text).toContain("30 min left");
  expect(text).toContain("mystery");
  expect(text).toContain("2 h left");
  expect(text).not.toContain("Gone");
});

test("Revoke All Leases revokes without deleting, says so and reloads", async () => {
  const { client, onChanged, user } = show(
    credential({ env: "prod", leases: [{ run: "r1", issuedMs: min(-1), expiresMs: min(5) }] }),
  );
  await user.click(screen.getByTestId("revoke-all"));
  await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
  expect(client.sentOf("credentialRevoke")).toEqual([
    { kind: "env_var", name: "NPM_TOKEN", env: "prod", delete: false },
  ]);
  expect(toast).toHaveBeenCalledWith("Leases revoked");
});

test("who can use it reads All for no limits, else the computers and agent names, and the lease length", () => {
  show(credential());
  expect(value("Computers")).toBe("All");
  expect(value("Agents")).toBe("All");
  expect(value("Lease length")).toBe("1 hour");
});

test("limits are listed: computers by name, agents by their product name, an odd length in minutes", () => {
  show(credential({ machines: ["Studio", "Mini"], agents: ["codex", "mystery"], leaseS: 1500 }));
  expect(value("Computers")).toBe("Studio, Mini");
  expect(value("Agents")).toBe("Codex, mystery");
  expect(value("Lease length")).toBe("25 min");
});

test("Ask each time saves the flag and nothing else: no value, the same scope, hosts and visibility", async () => {
  const c = credential({
    kind: "connection",
    name: "stripe",
    env: "staging",
    provider: "stripe",
    machines: ["Studio"],
    agents: ["codex"],
    leaseS: 900,
    description: "Payments",
    hosts: ["api.stripe.com"],
    plain: false,
    keys: [{ key: "STRIPE_API_KEY", hint: "9f2c" }],
  });
  const { client, onChanged, user } = show(c);
  const sw = screen.getByRole("switch", { name: "Ask each time" });
  expect(sw.getAttribute("aria-checked")).toBe("false");
  await user.click(sw);
  await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
  expect(client.sentOf("credentialSet")).toEqual([
    {
      kind: "connection",
      name: "stripe",
      env: "staging",
      provider: "stripe",
      value: "",
      expiresMs: 0n,
      machines: ["Studio"],
      agents: ["codex"],
      leaseS: 900,
      askEachTime: true,
      description: "Payments",
      values: [],
      hosts: ["api.stripe.com"],
      plain: false,
    },
  ]);
});

test("only a connection shows what it is for and its values", () => {
  show(credential());
  expect(screen.queryByTestId("conn-about")).toBeNull();
});

test.each(["Computers", "Agents", "Lease length"])(
  "%s opens the scope sheet; saving closes it and reloads",
  async (row) => {
    const { client, onChanged, user } = show(credential({ machines: ["Studio"] }));
    await user.click(screen.getByText(row, { selector: ".mcell > span:first-child" }));
    const sheet = screen.getByRole("dialog", { name: "NPM_TOKEN" });
    expect(sheet).toBeTruthy();
    await user.click(screen.getByTestId("sheet-primary"));
    await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(client.sentOf("credentialSet")).toHaveLength(1);
  },
);
