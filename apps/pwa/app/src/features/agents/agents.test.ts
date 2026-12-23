import { describe, expect, test } from "vitest";
import { at, machine } from "../../test/controlKit.ts";
import { settings } from "../../test/settingsKit.ts";
import { machineVm, usageVm } from "../../test/vm.ts";
import { agentsOf, hostOf, type Known, limitsOf, runBy } from "./agents.ts";

const now = at(2026, 3, 10, 12);

const signIns = (by: Record<string, string>) =>
  Object.entries(by).map(([harness, state]) => ({ harness, state }));

function known(over: Partial<Known> = {}): Known {
  return {
    records: [],
    settings: undefined,
    hosts: [hostOf("claude-code")],
    fleet: [
      machineVm({ id: "m1", name: "Studio", harnesses: ["claude-code", "codex", "opencode"] }),
      machineVm({ id: "m2", name: "Mini", harnesses: ["codex"] }),
      machineVm({ id: "m3", name: "New", harnesses: ["grok-build"], status: "pending" }),
    ],
    machines: [
      machine({ id: "m1", signIns: signIns({ "claude-code": "yes", codex: "yes", opencode: "no" }) }),
      machine({ id: "m2", signIns: signIns({ codex: "no" }) }),
    ],
    usage: [],
    modelName: (id) => id || "Default",
    now,
    ...over,
  };
}

const lines = (k: Known) => agentsOf(k).map((a) => `${a.name}: ${a.line}`);

const free = (agentMode: string) => {
  const [a] = agentsOf(known({ settings: settings({ agentMode }) }));
  return [a?.record.autoTests, a?.record.autoEdits, a?.record.autoPackages];
};

describe("the list", () => {
  test("who runs your projects comes first, then the signed in, the signed out and the absent", () => {
    expect(lines(known())).toEqual([
      "Claude Code: Runs your projects",
      "Codex: On Studio",
      "OpenCode: Not signed in",
      "Gemini CLI: Not on a machine yet",
      "Grok Build: Not on a machine yet",
    ]);
  });

  test("the next hosts say whom they step in for, by agent or by model", () => {
    const hosts = [hostOf("codex", "gpt"), hostOf("claude-code", "opus"), hostOf("opencode", "x")];
    expect(lines(known({ hosts })).slice(0, 3)).toEqual([
      "Codex: Runs your projects",
      "Claude Code: Steps in when Codex is busy",
      "OpenCode: Steps in when Claude is busy",
    ]);
  });

  test("a limit that was reached and a host nobody signed in to are said before anything else", () => {
    const limited = usageVm({
      login: "claude-code:subscription",
      status: "limited",
      resetsMs: at(2026, 3, 10, 15, 30),
    });
    expect(lines(known({ usage: [limited] }))[0]).toBe("Claude Code: At its limit until 15:30");
    expect(lines(known({ hosts: [{ ...hostOf("claude-code"), noLogin: true }] }))[0]).toBe(
      "Claude Code: No machine is signed in",
    );
  });

  test("an agent whose sign-in is not known yet counts the machines it is on", () => {
    const machines = [
      machine({ id: "m1", signIns: signIns({ codex: "unknown" }) }),
      machine({ id: "m2", signIns: signIns({ codex: "unknown" }) }),
    ];
    expect(lines(known({ machines }))[1]).toBe("Codex: On 2 machines");
  });

  test("one that is installed but not allowed anywhere is said to be there, and one allowed elsewhere too", () => {
    const machines = [
      machine({ id: "m2", signIns: signIns({ codex: "no", "gemini-cli": "yes", opencode: "yes" }) }),
    ];
    const found = agentsOf(known({ machines }));
    expect(found.find((a) => a.harness === "gemini-cli")).toMatchObject({
      line: "Found on Mini",
      on: [],
      off: [{ id: "m2" }],
    });
    expect(found.find((a) => a.harness === "opencode")).toMatchObject({
      line: "On Studio",
      off: [{ id: "m2" }],
    });
  });

  test("one without a record may test and edit without asking, but nothing when every step asks", () => {
    expect(free("auto")).toEqual([true, true, false]);
    expect(free("ask_every")).toEqual([false, false, false]);
  });

  test("Computer Use is listed only once a machine or a record has it", () => {
    expect(lines(known()).join()).not.toContain("Computer Use");
    const fleet = [machineVm({ harnesses: ["computer-use"] })];
    expect(lines(known({ fleet, machines: [] })).join()).toContain("Computer Use");
  });
});

describe("the limits", () => {
  const plan = usageVm({
    login: "codex:subscription",
    windows: [
      { name: "session", utilization: 0.4, resetsMs: at(2026, 3, 10, 15) },
      { name: "week", utilization: 0.9, resetsMs: at(2026, 3, 10, 11) },
    ],
  });

  test("a window whose time has come counts from zero again", () => {
    expect(limitsOf([plan], "codex", now)).toMatchObject({
      session: { used: 0.4, resetsMs: at(2026, 3, 10, 15) },
      week: { used: 0, resetsMs: 0 },
      until: 0,
    });
  });

  test("a key counts dollars, and another agent's plan is not its own", () => {
    const key = usageVm({ login: "codex:api_key", spendTodayUsd: 2.5, spendCapUsd: 10 });
    expect(limitsOf([plan, key], "codex", now).key).toEqual({ spent: 2.5, cap: 10 });
    expect(limitsOf([plan, key], "claude-code", now)).toEqual({
      session: undefined,
      week: undefined,
      key: undefined,
      until: 0,
    });
  });
});

test("turning an agent on puts it first with the models it had; turning it off takes it out", () => {
  const hosts = [hostOf("codex", "gpt"), hostOf("claude-code", "opus"), hostOf("claude-code", "sonnet")];
  const words = (list: typeof hosts) => list.map((h) => `${h.harness}:${h.model}`);
  expect(words(runBy(hosts, "claude-code", true))).toEqual([
    "claude-code:opus",
    "claude-code:sonnet",
    "codex:gpt",
  ]);
  expect(words(runBy(hosts, "opencode", true))[0]).toBe("opencode:");
  expect(words(runBy(hosts, "claude-code", false))).toEqual(["codex:gpt"]);
});
