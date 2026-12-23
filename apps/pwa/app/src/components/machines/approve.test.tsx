import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import type { Approve } from "../../hooks/machines/useApprove.ts";
import type { PairCode } from "../../hooks/machines/usePairCode.ts";
import { ApproveButtons } from "./ApproveButtons.tsx";
import { ApproveGroups, countWord } from "./ApproveGroups.tsx";
import { CopyCommand } from "./CopyCommand.tsx";
import { PairCommand } from "./PairCommand.tsx";
import { PairStatus } from "./PairStatus.tsx";

function approve(over: Partial<Approve> = {}): Approve {
  return {
    machine: { id: "m1", name: "Studio", os: "darwin", arch: "arm64", harnesses: [] },
    offered: ["claude-code", "codex", "my-agent"],
    on: ["claude-code"],
    toggle: vi.fn(),
    agents: false,
    setAgents: vi.fn(),
    threads: true,
    setThreads: vi.fn(),
    err: "",
    decide: vi.fn(),
    passkey: false,
    ...over,
  };
}

function pair(over: Partial<PairCode> = {}): PairCode {
  return {
    os: 0,
    setOs: vi.fn(),
    code: "amber#x9k2",
    command: "curl https://b.example/i | sh -s amber#x9k2",
    copied: false,
    copy: vi.fn(),
    ...over,
  } as PairCode;
}

test.each([
  [0, 3, "None"],
  [3, 3, "All"],
  [2, 3, "2 of 3"],
  [0, 0, "None"],
])("%i of %i agents reads %s", (on, of, want) => {
  expect(countWord(on, of)).toBe(want);
});

describe("ApproveGroups", () => {
  test("the threads switch and the agents row report what was chosen", async () => {
    const a = approve();
    render(<ApproveGroups approve={a} />);
    await userEvent.click(screen.getByRole("switch", { name: "Runs threads" }));
    expect(a.setThreads).toHaveBeenCalledWith(false);
    await userEvent.click(screen.getByTestId("approve-agents"));
    expect(a.setAgents).toHaveBeenCalledWith(true);
  });

  test("with Agents open, each offered agent has its switch, named as the product names it", async () => {
    const a = approve({ agents: true });
    render(<ApproveGroups approve={a} />);
    expect(screen.queryByTestId("approve-machine")).toBeNull();
    const switches = screen.getAllByRole("switch");
    expect(switches.map((s) => [s.getAttribute("aria-label"), s.getAttribute("aria-checked")])).toEqual([
      ["Claude Code", "true"],
      ["Codex", "false"],
      ["my-agent", "false"],
    ]);
    await userEvent.click(screen.getByRole("switch", { name: "Codex" }));
    expect(a.toggle).toHaveBeenCalledWith("codex", true);
    await userEvent.click(screen.getByRole("switch", { name: "Claude Code" }));
    expect(a.toggle).toHaveBeenCalledWith("claude-code", false);
  });
});

test("the question is the code where the machine showed one, else its name", () => {
  const { rerender } = render(<ApproveGroups approve={approve()} />);
  expect(screen.getByText("Add Studio?")).toBeTruthy();
  expect(screen.queryByTestId("machine-fingerprint")).toBeNull();
  const machine = { ...approve().machine, fingerprint: "7F2C-91AB" } as Approve["machine"];
  rerender(<ApproveGroups approve={approve({ machine, threads: false })} />);
  expect(screen.getByText("Does it show this code?")).toBeTruthy();
  expect(screen.getByTestId("machine-fingerprint").textContent).toBe("7F2C-91AB");
  expect(screen.queryByTestId("approve-agents")).toBeNull();
});

test("No sends the machine away, Yes adds it", async () => {
  const a = approve();
  render(<ApproveButtons approve={a} />);
  await userEvent.click(screen.getByRole("button", { name: "No" }));
  await userEvent.click(screen.getByRole("button", { name: "Yes, Add It" }));
  expect(vi.mocked(a.decide).mock.calls).toEqual([["revoke"], ["approve"]]);
});

describe("CopyCommand", () => {
  test("copies, and says Copied once it has", async () => {
    const p = pair();
    const { rerender } = render(<CopyCommand pair={p} />);
    const b = screen.getByTestId("copy-command");
    expect(b.textContent).toBe("Copy Command");
    await userEvent.click(b);
    expect(p.copy).toHaveBeenCalledTimes(1);
    rerender(<CopyCommand pair={pair({ copied: true })} />);
    expect(b.textContent).toBe("Copied");
  });
});

describe("PairCommand", () => {
  test.each([
    [0, "It works once."],
    [1, "It works once, for 1 minute."],
    [12, "It works once, for 12 minutes."],
  ])("with %i minutes left it says %j", (minutesLeft, words) => {
    render(<PairCommand pair={pair({ minutesLeft })} />);
    expect(screen.getByTestId("pair-time").textContent).toBe(`Paste this in its terminal. ${words}`);
  });

  test("the command waits for its code, and says when the one before has expired", () => {
    render(<PairCommand pair={pair({ code: "", command: "", expired: true })} />);
    expect(screen.getByTestId("command").textContent).toContain("Getting a code");
    expect(screen.getByTestId("pair-expired").textContent).toContain("has expired");
  });

  test("the system picker shows the chosen system and reports another", async () => {
    const p = pair({ os: 1 });
    render(<PairCommand pair={p} />);
    expect(screen.getByRole("tab", { name: "Linux" }).getAttribute("aria-selected")).toBe("true");
    await userEvent.click(screen.getByRole("tab", { name: "Windows" }));
    expect(p.setOs).toHaveBeenCalledWith(2);
  });
});

describe("PairStatus", () => {
  test("an error replaces the waiting line", () => {
    render(<PairStatus error="That code has expired" />);
    expect(screen.queryByTestId("pair-waiting")).toBeNull();
    expect(screen.getByTestId("pair-error").textContent).toBe("That code has expired");
  });
});
