import { MachineSchema } from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";
import { useToast } from "../../lib/toast.ts";
import type { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { settingsClient } from "../../test/settingsKit.ts";
import { fleetView, machineVm, usageVm } from "../../test/vm.ts";
import { AgentsScreen } from "./AgentsScreen.tsx";
import { signedInWords } from "./agents/SignedInOn.tsx";

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

type AgentInit = {
  id: string;
  harness: string;
  model?: string;
  machines?: string[];
  maxParallel?: number;
  autoTests?: boolean;
  autoEdits?: boolean;
  autoPackages?: boolean;
};
const wireMachine = (name: string, signIns: { harness: string; state: string }[]) =>
  create(MachineSchema, { id: name, name, signIns });

function show(
  props: { id?: string } = {},
  opts: {
    client?: FakeClient;
    agents?: AgentInit[];
    hosts?: { harness: string; model?: string; noLogin?: boolean }[];
    wide?: boolean;
  } = {},
) {
  let agents = opts.agents ?? [
    { id: "a1", harness: "claude-code", model: "sonnet", maxParallel: 2, autoTests: true },
    { id: "a2", harness: "computer-use" },
  ];
  const client = opts.client ?? settingsClient(opts.hosts ? { coordinatorHosts: opts.hosts } : {});
  client
    .on("agentList", () => ({ case: "agents", value: { agents } }))
    .on("machineList", () => ({
      case: "machines",
      value: {
        machines: [
          wireMachine("Studio", [{ harness: "claude-code", state: "yes" }]),
          wireMachine("Mini", []),
        ],
      },
    }));
  if (!opts.client)
    client.on("agentSet", ({ agent }: { agent: AgentInit }) => {
      const saved = { ...agent, id: agent.id || "a9" };
      agents = [...agents.filter((a) => a.id !== saved.id), saved];
      return { case: "agents", value: { agents } };
    });
  client.fleet = fleetView({
    machines: [machineVm({ id: "m1", name: "Studio" }), machineVm({ id: "m2", name: "Mini" })],
    usage: [
      usageVm({ login: "claude-code:subscription", provider: "anthropic", window: "5h", utilization: 0.5 }),
      usageVm({ login: "codex:subscription", provider: "openai", window: "7d", utilization: 0.1 }),
    ],
  });
  renderScreen(
    <>
      <AgentsScreen {...props} />
      <Toasts />
    </>,
    { client, wide: opts.wide },
  );
  return client;
}

describe("signedInWords", () => {
  const ms = [
    wireMachine("linux-03", [{ harness: "codex", state: "yes" }]),
    wireMachine("linux-02", [
      { harness: "codex", state: "yes" },
      { harness: "opencode", state: "unknown" },
    ]),
    wireMachine("mac", [
      { harness: "codex", state: "no" },
      { harness: "opencode", state: "unknown" },
    ]),
  ];

  test.each([
    ["codex", "Signed in on linux-02, linux-03"],
    ["opencode", "May be signed in on linux-02, mac"],
    ["claude-code", "Not signed in on any worker yet: sign in on the worker itself"],
  ])("%s reads %s", (harness, want) => {
    expect(signedInWords(harness, ms)).toBe(want);
  });

  test("with no worker at all nobody is signed in", () => {
    expect(signedInWords("codex", [])).toContain("Not signed in on any worker yet");
  });
});

describe("the list", () => {
  test("names each agent with its model as its CLI names it, Default for none", async () => {
    show();
    const rows = await screen.findAllByTestId("agent-row");
    await waitFor(() => expect(rows[0]?.textContent).toBe("Claude CodeSonnet"));
    expect(rows[1]?.textContent).toBe("Computer UseDefault");
    expect(screen.getByTestId("title").textContent).toBe("Agents");
  });

  test("a row opens the agent; Back goes to Machines, where the phone keeps Agents", async () => {
    show();
    await userEvent.click((await screen.findAllByTestId("agent-row"))[1] as HTMLElement);
    expect(location.pathname).toBe("/machines/agents/a2");
    await userEvent.click(screen.getByRole("button", { name: "Machines" }));
    expect(location.pathname).toBe("/machines");
  });
});

const sentHosts = (c: FakeClient, i = 0) =>
  ((c.sentOf("settingsSet")[i]?.coordinatorHosts ?? []) as { harness: string; model: string }[]).map(
    (h) => `${h.harness}:${h.model}`,
  );

describe("the coordinator's hosts", () => {
  const hosts = [
    { harness: "claude-code", model: "opus" },
    { harness: "codex", model: "" },
    { harness: "opencode", model: "", noLogin: true },
  ];
  test("each host reads its model, or that no worker is signed in to it", async () => {
    show({}, { hosts });
    const rows = await screen.findAllByTestId("host");
    await waitFor(() => expect(rows[0]?.textContent).toBe("Claude CodeOpus"));
    expect(rows[1]?.textContent).toBe("CodexDefault");
    expect(rows[2]?.textContent).toBe("OpenCodeNo worker is signed in to OpenCode");
  });

  test("arrow keys move a host up or down the order, and stop at the ends", async () => {
    const client = show({}, { hosts });
    const rows = await screen.findAllByTestId("host");
    fireEvent.keyDown(rows[0] as HTMLElement, { key: "ArrowUp" });
    fireEvent.keyDown(rows[2] as HTMLElement, { key: "ArrowDown" });
    expect(client.sentOf("settingsSet")).toEqual([]);
    fireEvent.keyDown(rows[0] as HTMLElement, { key: "ArrowDown" });
    await waitFor(() => expect(sentHosts(client)).toEqual(["codex:", "claude-code:opus", "opencode:"]));
  });

  test("dropping one host on another puts it there; dropping it on itself changes nothing", async () => {
    const client = show({}, { hosts });
    const rows = await screen.findAllByTestId("host");
    fireEvent.dragStart(rows[2] as HTMLElement);
    fireEvent.drop(rows[2] as HTMLElement);
    expect(client.sentOf("settingsSet")).toEqual([]);
    fireEvent.dragStart(rows[2] as HTMLElement);
    fireEvent.drop(rows[0] as HTMLElement);
    await waitFor(() => expect(sentHosts(client)).toEqual(["opencode:", "claude-code:opus", "codex:"]));
  });

  test("Add Host appends the agent and model chosen", async () => {
    const client = show({}, { hosts: hosts.slice(0, 1) });
    await userEvent.click(await screen.findByTestId("add-host"));
    const sheet = screen.getByRole("dialog", { name: "Add Host" });
    expect(within(sheet).queryByRole("button", { name: "Remove Host" })).toBeNull();
    await userEvent.selectOptions(within(sheet).getByLabelText("Agent"), "codex");
    await userEvent.selectOptions(await within(sheet).findByLabelText("Model"), "sonnet");
    await userEvent.click(within(sheet).getByRole("button", { name: "Add Host" }));
    await waitFor(() => expect(sentHosts(client)).toEqual(["claude-code:opus", "codex:sonnet"]));
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  test("a host opens to its sheet: changing the agent clears the model, Save replaces it in place", async () => {
    const client = show({}, { hosts });
    await userEvent.click((await screen.findAllByTestId("host"))[0] as HTMLElement);
    const sheet = screen.getByRole("dialog", { name: "Host" });
    expect((await within(sheet).findByLabelText<HTMLSelectElement>("Model")).value).toBe("opus");
    await userEvent.selectOptions(within(sheet).getByLabelText("Agent"), "opencode");
    await waitFor(() => expect(within(sheet).getByLabelText<HTMLSelectElement>("Model").value).toBe(""));
    await userEvent.click(within(sheet).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sentHosts(client)).toEqual(["opencode:", "codex:", "opencode:"]));
  });

  test("Remove Host takes it out; the only host cannot be removed", async () => {
    const client = show({}, { hosts });
    fireEvent.keyDown((await screen.findAllByTestId("host"))[1] as HTMLElement, { key: "Enter" });
    await userEvent.click(screen.getByRole("button", { name: "Remove Host" }));
    await waitFor(() => expect(sentHosts(client)).toEqual(["claude-code:opus", "opencode:"]));
  });

  test("the only host has no Remove Host", async () => {
    show({}, { hosts: hosts.slice(0, 1) });
    await userEvent.click(await screen.findByTestId("host"));
    expect(screen.getByRole("dialog", { name: "Host" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Remove Host" })).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  test("the Coordinator has no failover switches, and a refused change is said in a toast", async () => {
    const client = show({}, { hosts });
    const rows = await screen.findAllByTestId("host");
    expect(within(screen.getByTestId("coordinator-detail")).queryByRole("switch")).toBeNull();
    expect(screen.queryByText(/Switch on limit|Switch back after reset/)).toBeNull();
    client.fail("settingsSet", "denied", "Not now");
    fireEvent.keyDown(rows[1] as HTMLElement, { key: "ArrowUp" });
    await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Not now"));
  });
});

describe("an agent's page", () => {
  test.each([
    ["wide", true],
    ["phone", false],
  ])("has one way back to Agents, on the toolbar (%s)", async (_, wide) => {
    show({ id: "a1" }, { wide });
    await screen.findByTestId("agent-name");
    expect(screen.getAllByRole("button", { name: "Agents" })).toHaveLength(1);
  });

  test("shows its setup, where it is signed in, where it runs and its subscription's usage", async () => {
    show({ id: "a1" });
    expect((await screen.findByTestId("agent-name")).textContent).toBe("Claude Code");
    const page = screen.getByTestId("agent-detail");
    expect((await within(page).findByTestId("agent-signed-in")).textContent).toBe("Signed in on Studio");
    expect(within(page).getByText("Runs on").closest(".mcell")?.textContent).toBe("Runs onStudio, Mini");
    expect(within(screen.getByTestId("usage")).getAllByTestId("meter")).toHaveLength(1);
    expect(screen.getByTestId("usage").textContent).toContain("5-hour limit");
    expect(screen.getByTestId("usage").textContent).toContain("50%");
    expect(screen.queryByTestId("agent-list")).toBeNull();
  });

  test("an agent kept to some workers runs and is signed in only there", async () => {
    show({ id: "a1" }, { agents: [{ id: "a1", harness: "claude-code", machines: ["Mini"] }] });
    expect((await screen.findByTestId("agent-signed-in")).textContent).toContain(
      "Not signed in on any worker yet",
    );
    expect(screen.getByText("Runs on").closest(".mcell")?.textContent).toBe("Runs onMini");
  });

  test("an agent with no worker left runs on none and shows no usage of another's subscription", async () => {
    show({ id: "a1" }, { agents: [{ id: "a1", harness: "gemini-cli", machines: ["Gone"] }] });
    await screen.findByTestId("agent-detail");
    expect(screen.getByText("Runs on").closest(".mcell")?.textContent).toBe("Runs onNone");
    expect(screen.queryByTestId("usage")).toBeNull();
  });

  test("every control saves the whole agent with its one change", async () => {
    const client = show({ id: "a1" });
    await userEvent.selectOptions(await screen.findByTestId("agent-model"), "opus");
    await waitFor(() => expect(client.sentOf("agentSet")).toHaveLength(1));
    await userEvent.selectOptions(screen.getByLabelText("Threads at once"), "4");
    await userEvent.click(screen.getByRole("switch", { name: "Install packages" }));
    await userEvent.click(screen.getByRole("switch", { name: "Run tests and linters" }));
    await waitFor(() => expect(client.sentOf("agentSet")).toHaveLength(4));
    expect(client.sentOf("agentSet").map((r: { agent: AgentInit }) => r.agent)).toMatchObject([
      { id: "a1", harness: "claude-code", model: "opus", maxParallel: 2 },
      { id: "a1", model: "opus", maxParallel: 4 },
      { id: "a1", maxParallel: 4, autoPackages: true, autoTests: true },
      { id: "a1", autoPackages: true, autoTests: false },
    ]);
  });

  test("a refused save is said in a toast", async () => {
    const client = settingsClient().fail("agentSet", "denied", "Only the owner changes agents");
    show({ id: "a1" }, { client });
    await userEvent.click(await screen.findByRole("switch", { name: "Install packages" }));
    await waitFor(() =>
      expect(screen.getByTestId("toast").textContent).toBe("Only the owner changes agents"),
    );
  });

  test("an id that is no agent shows nothing, and Back goes to the list", async () => {
    const client = show({ id: "nope" });
    await waitFor(() => expect(client.sentOf("agentList")).toHaveLength(1));
    expect(screen.queryByTestId("agent-detail")).toBeNull();
    expect(screen.queryByTestId("agent-list")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Agents" }));
    expect(location.pathname).toBe("/machines/agents");
  });
});

const primary = () => screen.getByTestId("sheet-primary");

describe("Add an Agent", () => {
  test("three steps: harness, model and sign-in, then where it runs; all workers means any", async () => {
    const client = show();
    await userEvent.click(await screen.findByTestId("add-agent"));
    const sheet = screen.getByTestId("add-agent-sheet");
    await userEvent.click(within(sheet).getByTestId("harness-claude-code"));
    await userEvent.click(primary());
    await userEvent.selectOptions(await within(sheet).findByLabelText("Model"), "opus");
    expect((await within(sheet).findByTestId("agent-signed-in")).textContent).toBe("Signed in on Studio");
    await userEvent.click(primary());
    expect(within(sheet).getByRole("switch", { name: "Studio" }).getAttribute("aria-checked")).toBe("true");
    expect(within(sheet).getByRole("switch", { name: "Mini" }).getAttribute("aria-checked")).toBe("true");
    expect(primary().textContent).toBe("Add Agent");
    await userEvent.click(primary());
    await waitFor(() => expect(location.pathname).toBe("/machines/agents/a9"));
    expect(client.sentOf("agentSet")).toEqual([
      {
        agent: {
          id: "",
          harness: "claude-code",
          model: "opus",
          machines: [],
          maxParallel: 2,
          autoTests: true,
          autoEdits: true,
          autoPackages: false,
        },
      },
    ]);
    expect(screen.getByTestId("toast").textContent).toBe("Claude Code added");
    expect(screen.queryByTestId("add-agent-sheet")).toBeNull();
  });

  test("switching a worker off keeps the agent to the others; the defaults can be changed", async () => {
    const client = show();
    await userEvent.click(await screen.findByTestId("add-agent"));
    await userEvent.click(primary());
    await userEvent.click(primary());
    await userEvent.click(screen.getByRole("switch", { name: "Mini" }));
    await userEvent.click(screen.getByRole("switch", { name: "Install packages" }));
    await userEvent.click(screen.getByRole("switch", { name: "Edit files, open PRs" }));
    await userEvent.selectOptions(screen.getByLabelText("Threads at once"), "5");
    await userEvent.click(primary());
    await waitFor(() => expect(client.sentOf("agentSet")).toHaveLength(1));
    expect(client.sentOf("agentSet")[0].agent).toMatchObject({
      harness: "opencode",
      machines: ["Studio"],
      maxParallel: 5,
      autoEdits: false,
      autoPackages: true,
    });
  });

  test("picking another harness forgets the model chosen for the first", async () => {
    const client = show();
    await userEvent.click(await screen.findByTestId("add-agent"));
    await userEvent.click(screen.getByTestId("harness-codex"));
    await userEvent.click(primary());
    await userEvent.selectOptions(await screen.findByLabelText("Model"), "opus");
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    await userEvent.click(screen.getByTestId("harness-grok-build"));
    await userEvent.click(primary());
    await userEvent.click(primary());
    await userEvent.click(primary());
    await waitFor(() =>
      expect(client.sentOf("agentSet")[0]?.agent).toMatchObject({ harness: "grok-build", model: "" }),
    );
  });

  test("Cancel on the first step closes the sheet and adds nothing", async () => {
    const client = show();
    await userEvent.click(await screen.findByTestId("add-agent"));
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByTestId("add-agent-sheet")).toBeNull();
    expect(client.sentOf("agentSet")).toEqual([]);
  });

  test("a refused add is said in the sheet, which stays open", async () => {
    show({}, { client: settingsClient().fail("agentSet", "invalid", "This agent exists already") });
    await userEvent.click(await screen.findByTestId("add-agent"));
    await userEvent.click(primary());
    await userEvent.click(primary());
    await userEvent.click(primary());
    expect(await screen.findByText("This agent exists already")).toBeTruthy();
    expect(screen.getByTestId("add-agent-sheet")).toBeTruthy();
  });
});
