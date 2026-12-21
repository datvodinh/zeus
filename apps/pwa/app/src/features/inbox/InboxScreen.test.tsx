import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen, wrapper } from "../../test/render.tsx";
import { approvalVm, inboxView, loginVm, questionVm } from "../../test/vm.ts";
import { clearDeletes } from "./deletes.ts";
import { held } from "./held.ts";
import { InboxScreen } from "./InboxScreen.tsx";

afterEach(() => {
  for (const t of held.values()) clearTimeout(t);
  held.clear();
  clearDeletes();
  vi.useRealTimers();
});

function Toasts() {
  const t = useToast();
  return (
    <output data-testid="toast">
      {t?.text}
      {t?.action && (
        <button type="button" onClick={t.onAction}>
          {t.action}
        </button>
      )}
    </output>
  );
}

function show(inbox: Parameters<typeof inboxView>[0], id?: string, wide = false): FakeClient {
  const c = new FakeClient();
  c.inbox = inboxView(inbox);
  return renderScreen(
    <>
      <Toasts />
      <InboxScreen id={id} />
    </>,
    { client: c, wide },
  );
}

const rowText = (el: Element, cls: string) => el.querySelector(`.${cls}`)?.textContent;

test("one list, newest first: each row has the project, the ask and where it comes from", () => {
  const now = Date.now();
  show({
    logins: [
      loginVm({
        id: "l1",
        harness: "codex",
        machineName: "Studio",
        code: "ABCD-1234",
        createdMs: now - 60_000,
      }),
    ],
    pending: [
      approvalVm({ id: "old", detail: "ls", why: "", createdMs: now - 3 * 60_000 }),
      approvalVm({
        id: "new",
        action: "pair",
        detail: "Laptop",
        projectName: "",
        threadTitle: "",
        createdMs: now,
      }),
    ],
    questions: [questionVm({ id: "q1", from: "coordinator", createdMs: now - 2 * 60_000 })],
  });
  const rows = screen.getAllByTestId("inbox-row");
  expect(rows.map((r) => rowText(r, "m b"))).toEqual(["New machine", "Studio", "Site", "Site"]);
  expect(rows.map((r) => rowText(r, "a"))).toEqual([
    "Add Laptop",
    "Sign in to ChatGPT",
    "Which database?",
    "ls",
  ]);
  expect(rows.map((r) => rowText(r, "c") ?? "")).toEqual([
    "",
    "ABCD-1234",
    "Coordinator",
    "Fix the login page",
  ]);
  expect(rows[1]?.querySelector(".c")?.className).toBe("c mono");
  expect(rowText(rows[3] as Element, "m [data-age]")).toBe("3m");
  expect(screen.queryByTestId("inbox-clear")).toBeNull();
});

test("a sign-in opens its page: the code, and Open opens its address in a new tab", async () => {
  const open = vi.spyOn(window, "open").mockReturnValue(null);
  show({ logins: [loginVm({ id: "l1", machine: "coordinator", harness: "claude-code" })] }, "l1");
  expect(screen.getByTestId("sign-in-page").textContent).toContain("Sign in to Claude for the coordinator");
  await userEvent.click(screen.getByTestId("open-login"));
  expect(open).toHaveBeenCalledExactlyOnceWith("https://example.com/device", "_blank", "noopener");
});

test("a question opens its own page with the question as the title and its options", async () => {
  show({ questions: [questionVm({ id: "q1", createdMs: Date.now() })] });
  await userEvent.click(screen.getByTestId("inbox-row"));
  expect(location.pathname).toBe("/inbox/q1");
  show({ questions: [questionVm({ id: "q2", createdMs: Date.now() })] }, "q2");
  expect(screen.getByTestId("item-title").textContent).toBe("Which database?");
  expect(
    within(screen.getByTestId("question-page")).getAllByTestId("question-option").length,
  ).toBeGreaterThan(0);
});

test("a decided step's page shows how it ended", () => {
  show({ decided: [approvalVm({ id: "a1", status: "denied" })] }, "a1");
  expect(screen.getByTestId("decided").textContent).toBe("Denied");
});

test("a message between threads opens the message page", () => {
  show({ pending: [approvalVm({ id: "a1", action: "peer_message", detail: "hello" })] }, "a1");
  expect(screen.getByTestId("message-text").textContent).toBe("hello");
  expect(screen.getByTestId("allow-conversation")).toBeTruthy();
});

const view = (id?: string) => <InboxScreen id={id} />;

test("approving returns to the list, hides the step at once and sends allow once after the undo window", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  history.replaceState(null, "", "/inbox/a1");
  const c = new FakeClient();
  c.inbox = inboxView({
    pending: [approvalVm({ id: "a1", question: "q1" }), approvalVm({ id: "a2", detail: "ls" })],
    questions: [questionVm({ id: "q1" })],
  });
  const { rerender } = render(view("a1"), { wrapper: wrapper({ client: c }).Wrap });
  await act(async () => {
    screen.getByTestId("approve").click();
    await Promise.resolve();
  });
  expect(location.pathname).toBe("/inbox");
  rerender(view());
  expect(screen.getAllByTestId("inbox-row").map((r) => rowText(r, "a"))).toEqual(["ls"]);
  expect(c.sentOf("approvalResolve")).toEqual([]);
  await act(() => vi.advanceTimersByTimeAsync(4000));
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "allow", scope: "once" }]);
  expect(screen.getAllByTestId("inbox-row")).toHaveLength(2);
});

test("a held step's page says Approved while it waits", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  show({ pending: [approvalVm({ id: "a1" })] }, "a1");
  await act(async () => {
    screen.getByTestId("approve").click();
    await Promise.resolve();
  });
  expect(screen.getByTestId("decided").textContent).toBe("Approved");
});

test("deleting a question takes its row out, the toast says Deleted, and it closes without an answer after five seconds", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = show({ questions: [questionVm({ id: "q1" }), questionVm({ id: "q2" })] });
  act(() => screen.getAllByTestId("inbox-delete")[0]?.click());
  expect(screen.getAllByTestId("inbox-row")).toHaveLength(1);
  expect(screen.getByTestId("toast").textContent).toBe("DeletedUndo");
  await act(() => vi.advanceTimersByTimeAsync(4999));
  expect(c.sentOf("questionAnswer")).toEqual([]);
  await act(() => vi.advanceTimersByTimeAsync(1));
  expect(c.sentOf("questionAnswer")).toEqual([{ id: "q1", answers: [], from: "inbox", dismiss: true }]);
  expect(screen.getAllByTestId("inbox-row")).toHaveLength(1);
});

test("deletes in the same window are counted, and Undo brings them all back and sends nothing", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = show({ questions: [questionVm({ id: "q1" }), questionVm({ id: "q2" })] });
  act(() => screen.getAllByTestId("inbox-delete")[0]?.click());
  act(() => screen.getAllByTestId("inbox-delete")[0]?.click());
  expect(screen.queryAllByTestId("inbox-row")).toHaveLength(0);
  expect(screen.getByTestId("toast").textContent).toBe("2 DeletedUndo");
  act(() => within(screen.getByTestId("toast")).getByRole("button", { name: "Undo" }).click());
  expect(screen.getAllByTestId("inbox-row")).toHaveLength(2);
  await act(() => vi.advanceTimersByTimeAsync(6000));
  expect(c.sentOf("questionAnswer")).toEqual([]);
});

test("deleting a step denies it once after the undo window", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = show({ pending: [approvalVm({ id: "a1", action: "pair", detail: "Laptop" })] });
  act(() => screen.getByTestId("inbox-delete").click());
  expect(screen.queryByTestId("inbox-row")).toBeNull();
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "deny", scope: "once" }]);
});

test("Delete on an item's page deletes it and returns to the list", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  history.replaceState(null, "", "/inbox/a1");
  const c = show({ pending: [approvalVm({ id: "a1" })] }, "a1");
  act(() => screen.getByTestId("item-delete").click());
  expect(location.pathname).toBe("/inbox");
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "deny", scope: "once" }]);
});

test("Delete on the row that has the focus deletes it and moves the focus to the next row", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = show({ questions: [questionVm({ id: "q1" }), questionVm({ id: "q2" })] }, undefined, true);
  const rows = screen.getAllByTestId("inbox-row");
  act(() => rows[0]?.focus());
  act(() => {
    fireEvent.keyDown(rows[0] as HTMLElement, { key: "Delete" });
  });
  expect(screen.getAllByTestId("inbox-row")).toHaveLength(1);
  expect(document.activeElement).toBe(screen.getByTestId("inbox-row"));
  expect(screen.getByTestId("toast").textContent).toBe("DeletedUndo");
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(c.sentOf("questionAnswer")).toHaveLength(1);
});

test("what the shell puts over the list shows while the list stands alone, not beside an item", () => {
  const head = <p data-testid="head">Getting Started</p>;
  const clear = new FakeClient();
  clear.inbox = inboxView({});
  renderScreen(<InboxScreen head={head} />, { client: clear, wide: true });
  expect(within(screen.getByTestId("inbox-list")).getByTestId("head")).toBeTruthy();
  cleanup();
  const waiting = new FakeClient();
  waiting.inbox = inboxView({ questions: [questionVm({ id: "q1" })] });
  renderScreen(<InboxScreen head={head} />, { client: waiting, wide: true });
  expect(screen.getByTestId("inbox-row")).toBeTruthy();
  expect(screen.queryByTestId("head")).toBeNull();
});

test("a refused delete brings the row back", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = new FakeClient().fail("questionAnswer", "conflict", "already answered");
  c.inbox = inboxView({ questions: [questionVm({ id: "q1" })] });
  renderScreen(<InboxScreen />, { client: c });
  act(() => screen.getByTestId("inbox-delete").click());
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(screen.getByTestId("inbox-row")).toBeTruthy();
});

test("sign-ins have no delete, in the list or on their page", () => {
  show({ logins: [loginVm({ id: "l1" })] });
  expect(screen.queryByTestId("inbox-delete")).toBeNull();
  show({ logins: [loginVm({ id: "l1" })] }, "l1");
  expect(screen.queryByTestId("item-delete")).toBeNull();
});

test("on the desk the list stays beside the item: the first is open until you pick, and the picked row is marked", async () => {
  history.replaceState(null, "", "/inbox");
  const now = Date.now();
  show(
    {
      pending: [
        approvalVm({ id: "a1", detail: "ls", createdMs: now }),
        approvalVm({ id: "a2", detail: "pwd", createdMs: now - 60_000 }),
      ],
    },
    undefined,
    true,
  );
  const rows = screen.getAllByTestId("inbox-row");
  expect(rows.map((r) => r.classList.contains("on"))).toEqual([true, false]);
  expect(within(screen.getByTestId("approval-detail")).getByTestId("item-title").textContent).toBe("ls");
  expect(screen.queryByRole("button", { name: "Inbox" })).toBeNull();
  await userEvent.click(rows[1] as HTMLElement);
  expect(location.pathname).toBe("/inbox/a2");
});

test("on the desk, answering opens the next item, and Command Return approves", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  history.replaceState(null, "", "/inbox/a1");
  const c = new FakeClient();
  c.inbox = inboxView({
    pending: [approvalVm({ id: "a1", detail: "ls" }), approvalVm({ id: "a2", detail: "pwd" })],
  });
  const { rerender } = render(view("a1"), { wrapper: wrapper({ client: c, wide: true }).Wrap });
  await act(async () => {
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", metaKey: true }));
    await Promise.resolve();
  });
  expect(location.pathname).toBe("/inbox");
  rerender(view());
  expect(within(screen.getByTestId("approval-detail")).getByTestId("item-title").textContent).toBe("pwd");
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "allow", scope: "once" }]);
});

test("on the desk an empty Inbox is one scene, with no column beside it", () => {
  show({}, undefined, true);
  expect(screen.getByTestId("inbox-clear")).toBeTruthy();
  expect(screen.queryByTestId("approval-detail")).toBeNull();
});
