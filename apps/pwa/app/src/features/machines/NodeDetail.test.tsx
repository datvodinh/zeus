import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { at } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { machineVm } from "../../test/vm.ts";
import { NodeDetail } from "./NodeDetail.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
});

afterEach(() => {
  vi.useRealTimers();
});

const node = (over: Parameters<typeof machineVm>[0] = {}) =>
  machineVm({ id: "n1", name: "DB", role: "capability", ...over });

function show(
  m = node(),
  opts: { client?: FakeClient; projects?: ReturnType<typeof project>[]; calls?: object[] } = {},
) {
  const client = opts.client ?? new FakeClient();
  client.on("nodeCalls", () => ({ case: "nodeCalls", value: { calls: opts.calls ?? [] } }));
  renderScreen(<NodeDetail m={m} />, { client, projects: opts.projects });
  return { client, user: userEvent.setup() };
}

test("lists the node's commands with whether each reads or writes", () => {
  show(
    node({
      commands: [
        { name: "query", signature: "query(sql)", write: false },
        { name: "migrate", signature: "migrate(file)", write: true },
      ],
    }),
  );
  expect(screen.getAllByTestId("node-command").map((c) => c.textContent)).toEqual([
    "query(sql)Read",
    "migrate(file)Write",
  ]);
});

const call = (id: string, atMs: number, status: string, rows: number, thread = "") => ({
  id,
  atMs: BigInt(atMs),
  status,
  rows,
  thread,
  threadTitle: `Thread ${id}`,
});

test("recent calls show when, for which thread and how each ended; one with a thread opens it", async () => {
  const { client, user } = show(node(), {
    calls: [
      call("a", at(2026, 3, 10, 9, 5), "ok", 1, "t4"),
      call("b", at(2026, 3, 10, 8), "ok", 12),
      call("c", at(2026, 3, 9, 8), "denied", 0),
      call("d", at(2026, 3, 1, 8), "running", 0),
      call("e", at(2026, 3, 1, 7), "error", 0),
    ],
  });
  const rows = await screen.findAllByTestId("node-call");
  expect(rows.map((r) => r.textContent)).toEqual([
    "9:05 AM · Thread aSucceeded · 1 row",
    "8:00 AM · Thread bSucceeded · 12 rows",
    "Yesterday, 8:00 AM · Thread cDenied",
    "Mar 1, 8:00 AM · Thread dRunning",
    "Mar 1, 7:00 AM · Thread eFailed",
  ]);
  expect(client.sentOf("nodeCalls")[0]).toEqual({ machine: "n1" });
  expect(rows.map((r) => r.tagName)).toEqual(["BUTTON", "DIV", "DIV", "DIV", "DIV"]);
  await user.click(rows[0] as HTMLElement);
  expect(location.pathname).toBe("/t/t4");
});

test("a node without calls shows no Recent calls group", async () => {
  const { client } = show();
  await waitFor(() => expect(client.sentOf("nodeCalls")).toHaveLength(1));
  expect(screen.queryByText("Recent calls")).toBeNull();
});

const projectsCell = () => screen.getByText("Projects").parentElement?.querySelector(".v")?.textContent;

test.each([
  [[[], []], "All projects"],
  [[["DB"], []], "All projects"],
  [[["DB"], ["Other"]], "Site"],
  [[["Other"], ["Other", "DB"]], "Docs"],
  [[["Other"], ["Other"]], "None"],
])("projects limited to machines %j may use the node: %s", (limits, want) => {
  show(node(), {
    projects: [
      project({ id: "p1", name: "Site", machines: limits[0] }),
      project({ id: "p2", name: "Docs", machines: limits[1] }),
    ],
  });
  expect(projectsCell()).toBe(want);
});

test("changing the environment sends an update that keeps the node's agents", async () => {
  const { client, user } = show(node({ harnesses: ["script"] }));
  await user.selectOptions(screen.getByTestId("machine-env"), "staging");
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "n1", decision: "update", env: "staging", harnesses: ["script"] },
  ]);
});

test("a refused environment change is told in a toast", async () => {
  const client = new FakeClient().fail("machineDecide", "denied", "Not allowed");
  const { user } = show(node(), { client });
  await user.selectOptions(screen.getByTestId("machine-env"), "prod");
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Not allowed"));
});

test("Remove asks first, then revokes the node and returns to Machines", async () => {
  const { client, user } = show();
  await user.click(screen.getByTestId("remove"));
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(client.sentOf("machineDecide")).toEqual([]);
  await user.click(screen.getByTestId("remove"));
  expect(screen.getByTestId("remove-confirm").textContent).toBe("Remove DB");
  await user.click(screen.getByTestId("remove-confirm"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "n1", decision: "revoke", env: "", harnesses: [] },
  ]);
  await waitFor(() => expect(location.pathname).toBe("/machines"));
});
