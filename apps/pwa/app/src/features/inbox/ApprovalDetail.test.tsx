import { stepUp } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { approvalVm, fleetView, machineVm } from "../../test/vm.ts";
import { Detail } from "./ApprovalDetail.tsx";
import { held } from "./held.ts";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  stepUp: vi.fn(() => Promise.resolve()),
}));

afterEach(() => {
  for (const t of held.values()) clearTimeout(t);
  held.clear();
  vi.useRealTimers();
});

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(a = approvalVm(), opts: { client?: FakeClient; held?: boolean } = {}) {
  const client = opts.client ?? new FakeClient();
  client.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio" })] });
  const onDone = vi.fn();
  const send = vi.fn(() => Promise.resolve());
  renderScreen(
    <>
      <Toasts />
      <Detail a={a} held={opts.held ?? false} send={send} onDone={onDone} />
    </>,
    { client },
  );
  return { client, onDone, send };
}

const head = () => screen.getByTestId("item-head").textContent;
const title = () => screen.getByTestId("item-title").textContent;
const cell = (label: string) => screen.getByText(label).closest(".mcell")?.textContent;

test("a command's page: what it does as the title, the command under it, the thread, the agent and the machine", () => {
  show(approvalVm({ createdMs: Date.now(), why: "Cleans the build", harness: "claude-code" }));
  expect(head()).toBe("SiteFix the login pagenow");
  expect(title()).toBe("Cleans the build");
  expect(screen.getByTestId("command").textContent).toBe("rm -rf build");
  expect(cell("Agent")).toContain("Claude Code");
  expect(cell("Machine")).toContain("Studio");
});

test("an amount in the detail becomes the title and the command is dropped", () => {
  show(approvalVm({ action: "network", detail: "Pay $40 to Stripe", why: "" }));
  expect(title()).toBe("$40");
  expect(screen.getByTestId("item-title").className).toBe("ititle amt");
  expect(screen.queryByTestId("command")).toBeNull();
  expect(screen.getByText("Reaches the network")).toBeTruthy();
});

test("a capability names its node and whether it writes", () => {
  show(approvalVm({ action: "capability", nodeName: "db", write: true, detail: "db.exec" }));
  expect(cell("Node")).toContain("db");
  expect(screen.getByText("Write")).toBeTruthy();
});

test("a new schedule is labelled so and names the agent instead of a thread", () => {
  show(approvalVm({ action: "schedule", harness: "codex", thread: "", detail: "Daily report" }));
  expect(cell("Kind")).toContain("New schedule");
  expect(head()).toContain("Codex");
  expect(screen.queryByText("Machine")).toBeNull();
});

test("facts are listed with key and value", () => {
  show(approvalVm({ facts: ["branch main", "force"] }));
  const rows = [...screen.getByTestId("facts").children];
  expect(rows.map((r) => r.querySelector("b")?.textContent)).toEqual(["main", ""]);
  expect(rows[0]?.textContent.startsWith("branch")).toBe(true);
});

test("Approve holds the approval and leaves; nothing is sent by the page itself", async () => {
  const { onDone, client } = show();
  await userEvent.click(screen.getByTestId("approve"));
  expect(onDone).toHaveBeenCalledOnce();
  expect(held.has("a1")).toBe(true);
  expect(screen.getByTestId("toast").textContent).toBe("Approved");
  expect(client.sentOf("approvalResolve")).toEqual([]);
  expect(stepUp).not.toHaveBeenCalled();
});

test("Deny sends the denial, toasts and leaves", async () => {
  const { onDone, client } = show();
  await userEvent.click(screen.getByTestId("deny"));
  await waitFor(() => expect(onDone).toHaveBeenCalledOnce());
  expect(client.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "deny", scope: "once" }]);
  expect(screen.getByTestId("toast").textContent).toBe("Denied");
});

test("a refused denial is shown and the page stays", async () => {
  const client = new FakeClient().fail("approvalResolve", "not_found", "It expired");
  const { onDone } = show(approvalVm(), { client });
  await userEvent.click(screen.getByTestId("deny"));
  expect((await screen.findByTestId("approve-error")).textContent).toBe("It expired");
  expect(onDone).not.toHaveBeenCalled();
});

test.each([
  ["shell", "Always Allow"],
  ["network", "Allow This Host"],
])("a %s step offers %s", (action, label) => {
  show(approvalVm({ action }));
  expect(screen.getByTestId("always-allow").textContent).toBe(label);
  expect(screen.queryByTestId("ask-why")).toBeNull();
});

test.each([
  [{ question: "q1" }],
  [{ action: "schedule" }],
  [{ action: "pair" }],
  [{ action: "secret" }],
  [{ action: "push_branch" }],
  [{ action: "capability", nodeName: "db", write: true }],
])("%j offers Ask Why instead of a rule", (over) => {
  show(approvalVm(over));
  expect(screen.getByTestId("ask-why")).toBeTruthy();
  expect(screen.queryByTestId("always-allow")).toBeNull();
});

test("a read through a capability can still get a rule", () => {
  show(approvalVm({ action: "capability", nodeName: "db", write: false }));
  expect(screen.getByTestId("always-allow")).toBeTruthy();
});

test("Ask Why asks the thread and opens it", async () => {
  const { client } = show(approvalVm({ action: "secret", detail: "GITHUB_TOKEN" }));
  await userEvent.click(screen.getByTestId("ask-why"));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
  expect(client.sentOf("threadSend")).toEqual([
    { thread: "t1", text: "Why do you need this: GITHUB_TOKEN?" },
  ]);
});

test("Ask Why without a thread asks the project's chat", async () => {
  const { client } = show(approvalVm({ action: "schedule", thread: "", detail: "Daily report" }));
  await userEvent.click(screen.getByTestId("ask-why"));
  await waitFor(() => expect(location.pathname).toBe("/p/p1"));
  expect(client.sentOf("chatSend")).toEqual([{ project: "p1", text: "Why do you need this: Daily report?" }]);
});

test("a refused Ask Why is shown and the page stays", async () => {
  const client = new FakeClient().fail("threadSend", "unavailable", "The thread is gone");
  show(approvalVm({ action: "secret" }), { client });
  await userEvent.click(screen.getByTestId("ask-why"));
  expect((await screen.findByTestId("approve-error")).textContent).toBe("The thread is gone");
  expect(location.pathname).toBe("/");
});

test("Always Allow opens the rule sheet; saving approves with the rule and leaves", async () => {
  const user = userEvent.setup();
  const { client, onDone } = show(approvalVm({ detail: "npm test" }));
  await user.click(screen.getByTestId("always-allow"));
  expect(screen.getByTestId<HTMLInputElement>("rule-pattern").value).toBe("npm test*");
  await user.click(screen.getByRole("button", { name: "Save and Approve" }));
  await waitFor(() => expect(onDone).toHaveBeenCalledOnce());
  expect(client.sentOf("approvalResolve")[0]).toMatchObject({ id: "a1", decision: "allow", scope: "always" });
  expect(screen.getByTestId("toast").textContent).toBe("Approved");
  expect(screen.queryByRole("dialog")).toBeNull();
});

test("a write through a capability is approved with Approve, with no passkey", async () => {
  const { onDone } = show(approvalVm({ action: "capability", nodeName: "db", write: true }));
  expect(screen.queryByTestId("hold-to-approve")).toBeNull();
  await userEvent.click(screen.getByTestId("approve"));
  expect(stepUp).not.toHaveBeenCalled();
  expect(onDone).toHaveBeenCalledOnce();
});

test.each([
  [{ status: "allowed", decidedBy: "Ana" }, false, "Approved by Ana"],
  [{ status: "allowed" }, false, "Approved"],
  [{ status: "denied" }, false, "Denied"],
  [{ status: "expired" }, false, "Expired"],
  [{ status: "pending" }, true, "Approved"],
])("%j (held %j) shows %s and no buttons", (over, isHeld, word) => {
  show(approvalVm(over), { held: isHeld });
  expect(screen.getByTestId("decided").textContent).toBe(word);
  expect(screen.queryByTestId("approve")).toBeNull();
  expect(screen.queryByTestId("deny")).toBeNull();
});
