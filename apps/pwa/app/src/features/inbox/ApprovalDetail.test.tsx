import { RequestError, stepUp } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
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

test.each([["shell"], ["network"], ["file_write"]])(
  "a %s step offers Deny and Approve alone: no Always Allow, no Allow This Host",
  (action) => {
    show(approvalVm({ action }));
    expect(screen.getByTestId("approve")).toBeTruthy();
    expect(screen.queryByTestId("always-allow")).toBeNull();
    expect(screen.queryByText(/Always Allow|Allow This Host/)).toBeNull();
    expect(screen.queryByTestId("ask-why")).toBeNull();
  },
);

test.each([
  [{ question: "q1" }],
  [{ action: "schedule" }],
  [{ action: "pair" }],
  [{ action: "secret" }],
  [{ action: "push_branch" }],
  [{ action: "capability", nodeName: "db", write: true }],
])("%j offers Ask Why", (over) => {
  show(approvalVm(over));
  expect(screen.getByTestId("ask-why")).toBeTruthy();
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

const pair = () =>
  approvalVm({
    action: "pair",
    machine: "m9",
    thread: "",
    project: "",
    detail: "Studio (linux, computer)",
    fingerprint: "K7QF 2MXD 9RTA",
  });

const passkeyFirst = (client: FakeClient) => {
  let n = 0;
  client.on("approvalResolve", () => {
    if (n++ === 0)
      throw new RequestError("forbidden", "Confirm with your passkey to approve a new computer", "passkey");
    return undefined;
  });
};

const stepUps = () => vi.mocked(fetch).mock.calls.filter((c) => c[0] === "/v1/auth/stepup/begin").length;

describe("a pair card", () => {
  const begin = vi.fn();
  const get = vi.fn();
  beforeEach(() => {
    begin.mockReset().mockResolvedValue({ none: true });
    get.mockReset();
    vi.stubGlobal(
      "fetch",
      vi.fn((path: string) =>
        Promise.resolve({
          ok: true,
          json: () => (path === "/v1/auth/stepup/begin" ? begin() : Promise.resolve({})),
          text: () => Promise.resolve(""),
        }),
      ),
    );
    Object.defineProperty(navigator, "credentials", { value: { get }, configurable: true });
  });

  test("shows the computer's fingerprint to compare with what it printed", () => {
    show(pair());
    expect(screen.getByTestId("fingerprint").textContent).toBe("Fingerprint K7QF 2MXD 9RTA");
    expect(screen.getByTestId("fingerprint-hint").textContent).toBe(
      "Approve only if the computer you set up prints the same",
    );
  });

  test("a card from a broker that sends no fingerprint shows no line", () => {
    show(approvalVm({ action: "pair", fingerprint: "" }));
    expect(screen.queryByTestId("fingerprint")).toBeNull();
  });

  test("Approve steps up when the broker asks and sends at once, with no undo hold", async () => {
    const client = new FakeClient();
    passkeyFirst(client);
    const { onDone, send } = show(pair(), { client });
    await userEvent.click(screen.getByTestId("approve"));
    await waitFor(() => expect(onDone).toHaveBeenCalledOnce());
    expect(client.sentOf("approvalResolve")).toEqual([
      { id: "a1", decision: "allow", scope: "once" },
      { id: "a1", decision: "allow", scope: "once" },
    ]);
    expect(stepUps()).toBe(1);
    expect(held.size).toBe(0);
    expect(send).not.toHaveBeenCalled();
    expect(screen.getByTestId("toast").textContent).toBe("Approved");
  });

  test("a cancelled passkey leaves the card pending with the broker's words", async () => {
    const client = new FakeClient();
    passkeyFirst(client);
    begin.mockResolvedValue({ publicKey: { challenge: "AQID" } });
    get.mockRejectedValue(
      new DOMException("The operation either timed out or was not allowed.", "NotAllowedError"),
    );
    const { onDone } = show(pair(), { client });
    await userEvent.click(screen.getByTestId("approve"));
    expect((await screen.findByTestId("approve-error")).textContent).toBe(
      "Confirm with your passkey to approve a new computer",
    );
    expect(onDone).not.toHaveBeenCalled();
    expect(client.sentOf("approvalResolve")).toHaveLength(1);
    expect(screen.getByTestId("approve")).toBeTruthy();
  });
});
