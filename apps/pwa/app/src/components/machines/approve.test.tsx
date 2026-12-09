import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import type { Approve } from "../../hooks/useApprove.ts";
import type { PairCode } from "../../hooks/usePairCode.ts";
import { ApproveButtons } from "./ApproveButtons.tsx";
import { ApproveCount } from "./ApproveCount.tsx";
import { ApproveGroups } from "./ApproveGroups.tsx";
import { CopyCommand } from "./CopyCommand.tsx";
import { PairCommand } from "./PairCommand.tsx";
import { PairStatus } from "./PairStatus.tsx";

function approve(over: Partial<Approve> = {}): Approve {
  return {
    machine: { id: "m1", name: "Studio", os: "darwin", arch: "arm64", harnesses: [], env: "dev" },
    env: "dev",
    setEnv: vi.fn(),
    offered: ["claude-code", "codex", "my-agent"],
    on: ["claude-code"],
    toggle: vi.fn(),
    agents: false,
    setAgents: vi.fn(),
    threads: true,
    setThreads: vi.fn(),
    err: "",
    decide: vi.fn(),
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

describe("ApproveCount", () => {
  test.each([
    [0, 3, "None"],
    [3, 3, "All"],
    [2, 3, "2 of 3"],
    [0, 0, "None"],
  ])("%i of %i reads %s", (on, of, want) => {
    const { container } = render(<ApproveCount on={on} of={of} />);
    expect(container.textContent).toBe(want);
  });
});

describe("ApproveGroups", () => {
  test("no computer draws nothing", () => {
    const { container } = render(<ApproveGroups approve={approve({ machine: undefined })} />);
    expect(container.firstChild).toBeNull();
  });

  test("names the computer and its system, and counts the agents that are on", () => {
    render(<ApproveGroups approve={approve()} />);
    const page = screen.getByTestId("approve-machine");
    expect(page.querySelector(".askcell")?.textContent).toBe("StudiomacOS · arm64");
    expect(screen.getByTestId("approve-agents").textContent).toContain("1 of 3");
    expect(screen.getByRole("tab", { name: "Dev" }).getAttribute("aria-selected")).toBe("true");
  });

  test("an agent switched on that the computer does not offer is not counted", () => {
    render(<ApproveGroups approve={approve({ on: ["claude-code", "ghost"] })} />);
    expect(screen.getByTestId("approve-agents").textContent).toContain("1 of 3");
  });

  test("the environment, the threads switch and the agents row report what was chosen", async () => {
    const a = approve({ env: "staging" });
    render(<ApproveGroups approve={a} />);
    expect(screen.getByRole("tab", { name: "Staging" }).getAttribute("aria-selected")).toBe("true");
    await userEvent.click(screen.getByRole("tab", { name: "Prod" }));
    expect(a.setEnv).toHaveBeenCalledWith("prod");
    await userEvent.click(screen.getByRole("switch", { name: "Runs Threads" }));
    expect(a.setThreads).toHaveBeenCalledWith(false);
    await userEvent.click(screen.getByTestId("approve-agents"));
    expect(a.setAgents).toHaveBeenCalledWith(true);
  });

  test("an environment the app does not know shows Dev", () => {
    render(<ApproveGroups approve={approve({ env: "qa" })} />);
    expect(screen.getByRole("tab", { name: "Dev" }).getAttribute("aria-selected")).toBe("true");
  });

  test("a computer that runs coordinators only cannot have its environment or agents touched", () => {
    render(<ApproveGroups approve={approve({ threads: false })} />);
    const [, seg, agents] = [...screen.getByTestId("approve-machine").children] as HTMLElement[];
    expect(seg?.style.pointerEvents).toBe("none");
    expect(agents?.style.pointerEvents).toBe("none");
    expect(agents?.contains(screen.getByTestId("approve-agents"))).toBe(true);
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

describe("ApproveButtons", () => {
  test("Reject revokes and Approve and Add approves", async () => {
    const a = approve();
    render(<ApproveButtons approve={a} />);
    await userEvent.click(screen.getByTestId("reject"));
    expect(a.decide).toHaveBeenLastCalledWith("revoke");
    await userEvent.click(screen.getByTestId("approve-add"));
    expect(a.decide).toHaveBeenLastCalledWith("approve");
  });
});

describe("CopyCommand", () => {
  test("is off until there is a command to copy", async () => {
    const p = pair({ command: "" });
    render(<CopyCommand pair={p} />);
    const b = screen.getByTestId<HTMLButtonElement>("copy-command");
    expect(b.disabled).toBe(true);
    await userEvent.click(b);
    expect(p.copy).not.toHaveBeenCalled();
  });

  test("copies, and says Copied with a check once it has", async () => {
    const p = pair();
    const { rerender } = render(<CopyCommand pair={p} />);
    const b = screen.getByTestId("copy-command");
    expect(b.textContent).toBe("Copy Command");
    expect(b.querySelector("svg")).toBeNull();
    await userEvent.click(b);
    expect(p.copy).toHaveBeenCalledTimes(1);
    rerender(<CopyCommand pair={pair({ copied: true })} />);
    expect(b.textContent).toBe("Copied");
    expect(b.querySelector("svg")).not.toBeNull();
  });
});

describe("PairCommand", () => {
  test("shows the whole command with the code's word in bold", () => {
    render(<PairCommand pair={pair()} />);
    const box = screen.getByTestId("command");
    expect(box.textContent).toBe("curl https://b.example/i | sh -s amber#x9k2");
    expect(box.querySelector("b")?.textContent).toBe("amber");
  });

  test.each([
    ["no code yet", { code: "", command: "Getting a code" }],
    ["a command that does not carry the code", { code: "amber#x9k2", command: "curl | sh" }],
  ])("with %s the command is shown plain", (_, over) => {
    render(<PairCommand pair={pair(over)} />);
    expect(screen.getByTestId("command").textContent).toBe(over.command);
    expect(screen.getByTestId("command").querySelector("b")).toBeNull();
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
  test("is an empty reserved line until waiting", () => {
    render(<PairStatus />);
    expect(screen.getByTestId("pair-waiting").textContent).toBe("");
  });

  test("says it is waiting", () => {
    render(<PairStatus waiting />);
    expect(screen.getByRole("status").textContent).toBe("Waiting for your computer");
  });

  test("an error replaces the waiting line", () => {
    render(<PairStatus waiting error="That code has expired" />);
    expect(screen.queryByTestId("pair-waiting")).toBeNull();
    expect(screen.getByTestId("pair-error").textContent).toBe("That code has expired");
  });
});
