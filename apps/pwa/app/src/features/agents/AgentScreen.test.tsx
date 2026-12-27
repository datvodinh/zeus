import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { match, usePath } from "../../lib/router.ts";
import { useToast } from "../../lib/toast.ts";
import { at, machine } from "../../test/controlKit.ts";
import type { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { settingsClient } from "../../test/settingsKit.ts";
import { fleetView, inboxView, loginVm, machineVm, usageVm } from "../../test/vm.ts";
import { AgentScreen, AgentsScreen } from "./index.ts";

type Kept = { id: string; harness: string; model?: string; machines?: string[]; maxParallel?: number };
type Host = { harness: string; model?: string; noLogin?: boolean };

const known = ["claude-code", "codex", "opencode"];

function Here() {
  const id = match("/machines/agents/:id", usePath())?.id;
  return id ? <AgentScreen id={id} /> : <AgentsScreen />;
}

function Said() {
  return <output data-testid="said">{useToast()?.text}</output>;
}

function show(
  path: string,
  opts: {
    records?: Kept[];
    hosts?: Host[];
    states?: string[];
    allowed?: string[];
    wide?: boolean;
    refuse?: string;
    signs?: () => object[];
  } = {},
): FakeClient {
  let agents = opts.records ?? [{ id: "a1", harness: "claude-code", model: "sonnet", maxParallel: 2 }];
  const states = opts.states ?? ["yes", "yes", "no"];
  const client = settingsClient(opts.hosts ? { coordinatorHosts: opts.hosts } : {})
    .on("agentList", () => ({ case: "agents", value: { agents } }))
    .on("credentialList", () => ({ case: "credentials", value: { credentials: [] } }))
    .on("machineList", () => ({
      case: "machines",
      value: {
        machines: [
          machine({
            signIns:
              opts.signs?.() ?? known.map((harness, i) => ({ harness, state: states[i] ?? "", plan: "Max" })),
          }),
        ],
      },
    }))
    .on("agentSet", ({ agent }: { agent: Kept }) => {
      agents = [...agents.filter((a) => a.id !== agent.id), { ...agent, id: agent.id || "a9" }];
      return { case: "agents", value: { agents } };
    });
  if (opts.refuse) client.fail("agentSet", "denied", opts.refuse).fail("settingsSet", "denied", opts.refuse);
  client.fleet = fleetView({
    machines: [machineVm({ harnesses: opts.allowed ?? known })],
    usage: [
      usageVm({
        login: "claude-code:subscription",
        windows: [{ name: "session", utilization: 0.41, resetsMs: at(2036, 3, 10, 15) }],
      }),
    ],
  });
  history.replaceState(null, "", path);
  renderScreen(
    <>
      <Here />
      <Said />
    </>,
    { client, wide: opts.wide },
  );
  return client;
}

const hostsSent = (c: FakeClient) =>
  ((c.sentOf("settingsSet").at(-1)?.coordinatorHosts ?? []) as Required<Host>[]).map(
    (h) => `${h.harness}:${h.model}`,
  );

const said = () => screen.getByTestId("said").textContent;

describe("the list", () => {
  test("on a phone those who run your projects stand apart, and a row opens its page", async () => {
    show("/machines/agents");
    const rows = await screen.findAllByTestId("agent-row");
    expect(rows.map((r) => r.textContent)).toEqual([
      "Claude CodeRuns your projects",
      "CodexOn Studio",
      "OpenCodeNot signed inSign In",
      "Gemini CLINot on a machine yet",
      "Grok BuildNot on a machine yet",
    ]);
    expect(rows[0]?.parentElement?.children).toHaveLength(1);
    await userEvent.click(rows[1] as HTMLElement);
    expect(location.pathname).toBe("/machines/agents/codex");
  });

  test("on the desk the table shows what is used and the model", async () => {
    show("/machines/agents", { wide: true });
    const [claude, codex] = await screen.findAllByTestId("agent-row");
    await waitFor(() => expect(claude?.textContent).toBe("Claude CodeRuns your projects41%Default"));
    expect(codex?.textContent).toContain("No data yet");
  });
});

describe("an agent's page", () => {
  test("a change is sent with the whole record, one at a time", async () => {
    const client = show("/machines/agents/claude-code");
    await userEvent.selectOptions(await screen.findByTestId("agent-model"), "opus");
    await userEvent.selectOptions(screen.getByTestId("agent-parallel"), "4");
    await userEvent.click(screen.getByRole("switch", { name: "Install packages" }));
    await waitFor(() => expect(client.sentOf("agentSet")).toHaveLength(3));
    expect(client.sentOf("agentSet").map((x) => x.agent)).toMatchObject([
      { id: "a1", harness: "claude-code", model: "opus", maxParallel: 2 },
      { id: "a1", model: "opus", maxParallel: 4 },
      { id: "a1", model: "opus", maxParallel: 4, autoPackages: true },
    ]);
  });

  test("an agent with no record yet gets one at the first change", async () => {
    const client = show("/machines/agents/codex");
    await userEvent.click(await screen.findByRole("switch", { name: "Install packages" }));
    await waitFor(() =>
      expect(client.sentOf("agentSet")[0]?.agent).toMatchObject({
        id: "",
        harness: "codex",
        maxParallel: 2,
        autoTests: true,
        autoEdits: true,
        autoPackages: true,
      }),
    );
  });

  test("a refused change is said and taken back", async () => {
    show("/machines/agents/claude-code", { refuse: "Only the owner changes agents" });
    const toggle = await screen.findByRole("switch", { name: "Install packages" });
    await userEvent.click(toggle);
    await waitFor(() => expect(said()).toBe("Only the owner changes agents"));
    expect(toggle.getAttribute("aria-checked")).toBe("false");
  });

  test("its limits say how much is used and when they start again", async () => {
    show("/machines/agents/claude-code");
    const usage = await screen.findByTestId("usage");
    expect(
      within(usage)
        .getAllByTestId("meter")
        .map((m) => m.textContent),
    ).toEqual([expect.stringMatching(/^This session41%, resets .+/)]);
  });

  test("one that is on no machine says how it gets there and offers nothing to set", async () => {
    show("/machines/agents/grok-build");
    expect((await screen.findByTestId("agent-nowhere")).textContent).toBe(
      "Install Grok Build on a machine and it shows here within a minute.",
    );
    expect(screen.queryByTestId("agent-model")).toBeNull();
  });

  test("one that a machine has but may not run is allowed there with one press", async () => {
    const client = show("/machines/agents/opencode", { allowed: ["claude-code"] });
    expect(screen.queryByTestId("agent-nowhere")).toBeNull();
    await userEvent.click(await screen.findByTestId("allow-on"));
    expect(client.sentOf("machineDecide")).toEqual([
      { machine: "m1", decision: "update", harnesses: ["claude-code", "opencode"] },
    ]);
  });

  test("one that is signed in nowhere offers the sign-in on each machine instead of its settings", async () => {
    show("/machines/agents/opencode");
    await userEvent.click(await screen.findByTestId("agent-sign-in"));
    expect(screen.getByTestId("sign-in-sheet").textContent).toContain("Run this on Studio.");
    expect(screen.getByTestId("sign-in-command").textContent).toContain("opencode auth login");
    expect(screen.queryByTestId("agent-model")).toBeNull();
  });

  describe("one whose machine can start its sign-in", () => {
    const codeless = { harness: "codex", state: "no", starts: true };

    function signsIn() {
      let sign: object = codeless;
      const client = show("/machines/agents/codex", { signs: () => [sign] });
      const open = vi.spyOn(window, "open").mockReturnValue(null);
      const copied = vi.fn(() => Promise.resolve());
      Object.defineProperty(navigator, "clipboard", { value: { writeText: copied }, configurable: true });
      return {
        client,
        open,
        copied,
        card: (code: string) => {
          const url = "https://auth.openai.com/codex/device";
          const login = loginVm({ harness: "codex", code, url, expiresMs: Date.now() + 900_000 });
          client.inbox = inboxView({ logins: code ? [login] : [] });
          act(() => client.emit("inbox"));
        },
        row: (next: object) => {
          sign = next;
          act(() => client.emit("fleet"));
        },
      };
    }

    test("shows the code in place, copies it and opens its page, and says when it is signed in", async () => {
      const { client, open, copied, card, row } = signsIn();
      await userEvent.click(await screen.findByTestId("agent-sign-in"));
      expect(client.sentOf("signInStart")).toEqual([{ machine: "m1", harness: "codex" }]);
      expect(screen.getByTestId("sign-in-waiting").textContent).toBe("Getting a code from Studio");
      expect(screen.getByTestId<HTMLButtonElement>("sign-in-open").disabled).toBe(true);
      card("4F7K-2Q9D");
      expect((await screen.findByTestId("sign-in-code")).textContent).toBe("4F7K-2Q9D");
      await userEvent.click(screen.getByTestId("sign-in-open"));
      expect(copied).toHaveBeenCalledWith("4F7K-2Q9D");
      expect(open).toHaveBeenCalledWith("https://auth.openai.com/codex/device", "_blank", "noopener");
      expect(screen.getByTestId("sign-in-open").textContent).toBe("Open Again");
      expect(screen.getByTestId("sign-in-waiting").textContent).toBe("Waiting for ChatGPT");
      card("");
      expect(screen.getByTestId("sign-in-code").textContent).toBe("4F7K-2Q9D");
      row({ harness: "codex", state: "yes", kind: "subscription", plan: "plus" });
      expect((await screen.findByTestId("sign-in-done")).textContent).toBe(
        "Signed in to ChatGPT PlusOn Studio",
      );
      await userEvent.click(screen.getByTestId("sign-in-finished"));
      await waitFor(() => expect(screen.queryByTestId("sign-in-sheet")).toBeNull());
      expect(client.sentOf("signInStart")).toHaveLength(1);
    });

    test("a refusal says why and leaves the command, and Try Again asks once more", async () => {
      const { client } = signsIn();
      client.fail("signInStart", "unavailable", "Studio is offline");
      await userEvent.click(await screen.findByTestId("agent-sign-in"));
      expect((await screen.findByTestId("sign-in-refused")).textContent).toBe("Studio is offline");
      expect(screen.getByTestId("sign-in-command").textContent).toContain("codex login");
      await userEvent.click(screen.getByTestId("sign-in-again"));
      await waitFor(() => expect(client.sentOf("signInStart")).toHaveLength(2));
    });
  });

  test("an agent nobody knows says it is gone", async () => {
    show("/machines/agents/nope");
    expect(await screen.findByTestId("gone")).toBeTruthy();
  });
});

async function openHosts() {
  await userEvent.click(await screen.findByTestId("open-hosts"));
  return screen.getAllByTestId("host");
}

describe("who runs your projects", () => {
  const hosts = [
    { harness: "claude-code", model: "opus" },
    { harness: "codex", model: "" },
    { harness: "opencode", model: "", noLogin: true },
  ];

  test("the only one cannot be turned off; another turned on takes the first place", async () => {
    const client = show("/machines/agents/claude-code");
    expect((await screen.findByTestId("runs-projects")).hasAttribute("disabled")).toBe(true);
    history.replaceState(null, "", "/machines/agents/codex");
    fireEvent.popState(window);
    await userEvent.click(await screen.findByTestId("runs-projects"));
    await waitFor(() => expect(hostsSent(client)).toEqual(["codex:", "claude-code:"]));
  });

  test("the row says who steps in, and the sheet changes the order", async () => {
    const client = show("/machines/agents/claude-code", { hosts });
    expect((await screen.findByTestId("open-hosts")).textContent).toBe("If it is busyCodex");
    await openHosts();
    await userEvent.click(screen.getByRole("button", { name: "Move Codex up" }));
    await waitFor(() => expect(hostsSent(client)).toEqual(["codex:", "claude-code:opus", "opencode:"]));
  });

  test("one dropped on another stands there; dropped on itself nothing is sent", async () => {
    const client = show("/machines/agents/claude-code", { hosts });
    const rows = await openHosts();
    fireEvent.dragStart(rows[2] as HTMLElement);
    fireEvent.drop(rows[2] as HTMLElement);
    expect(client.sentOf("settingsSet")).toEqual([]);
    fireEvent.dragStart(rows[2] as HTMLElement);
    fireEvent.drop(rows[0] as HTMLElement);
    await waitFor(() => expect(hostsSent(client)).toEqual(["opencode:", "claude-code:opus", "codex:"]));
  });

  test("one is removed or added in the sheet, and the last one has no Remove", async () => {
    const client = show("/machines/agents/claude-code", { hosts: hosts.slice(0, 2) });
    await openHosts();
    await userEvent.click(screen.getByRole("button", { name: "Remove Codex" }));
    await waitFor(() => expect(hostsSent(client)).toEqual(["claude-code:opus"]));
    expect(screen.queryByTestId("host-remove")).toBeNull();
    await userEvent.click(screen.getByTestId("add-host"));
    await userEvent.click(screen.getByTestId("add-opencode"));
    await waitFor(() => expect(hostsSent(client)).toEqual(["claude-code:opus", "opencode:"]));
  });

  test("a refused order is said and taken back", async () => {
    show("/machines/agents/claude-code", { hosts, refuse: "Not now" });
    await openHosts();
    await userEvent.click(screen.getByRole("button", { name: "Move Codex up" }));
    await waitFor(() => expect(said()).toBe("Not now"));
    expect(screen.getAllByTestId("host")[0]?.textContent).toContain("Claude Code");
  });
});
