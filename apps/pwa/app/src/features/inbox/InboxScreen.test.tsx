import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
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

function show(inbox: Parameters<typeof inboxView>[0], id?: string, wide = false): FakeClient {
  const c = new FakeClient();
  c.inbox = inboxView(inbox);
  return renderScreen(<InboxScreen id={id} />, { client: c, wide });
}

const rowText = (el: Element, cls: string) => el.querySelector(`.${cls}`)?.textContent;

test("a loaded inbox with nothing in it says nothing needs you", () => {
  const c = show({});
  expect(screen.getByTestId("inbox-clear").textContent).toContain("Nothing needs you");
  expect(screen.getByTestId("title").textContent).toBe("Inbox");
  expect(c.watched.has("inbox")).toBe(true);
});

test("an inbox that has not loaded shows no empty scene", () => {
  show({ loaded: false });
  expect(screen.queryByTestId("inbox-clear")).toBeNull();
});

test("Setup lists sign-ins first, then waiting steps newest first, with their words", () => {
  const now = Date.now();
  show({
    logins: [loginVm({ id: "l1", harness: "codex", machineName: "Studio", code: "ABCD-1234" })],
    pending: [
      approvalVm({ id: "old", detail: "ls", createdMs: now - 3 * 60_000 }),
      approvalVm({ id: "new", action: "pair", detail: "Laptop", createdMs: now }),
    ],
  });
  const rows = within(screen.getByTestId("inbox-group-setup")).getAllByTestId("inbox-row");
  expect(rows.map((r) => rowText(r, "a"))).toEqual(["Sign in to ChatGPT", "Add Laptop", "ls"]);
  expect(rowText(rows[0] as Element, "c")).toBe("ABCD-1234");
  expect(rowText(rows[1] as Element, "c")).toBe("Joins your machines");
  expect(rows[1]?.querySelector(".a")?.className).toBe("a");
  expect(rows[2]?.querySelector(".a")?.className).toBe("a mono");
  expect(rowText(rows[2] as Element, "m")).toBe("Site · Fix the login page3m");
  expect(screen.queryByTestId("inbox-clear")).toBeNull();
});

test("a sign-in for the coordinator says so and Open opens its address in a new tab", async () => {
  const open = vi.spyOn(window, "open").mockReturnValue(null);
  show({ logins: [loginVm({ machine: "coordinator", harness: "claude-code" })] });
  const row = screen.getByTestId("inbox-row");
  expect(rowText(row, "a")).toBe("Sign in to Claude for the coordinator");
  await userEvent.click(within(row).getByRole("button", { name: "Open" }));
  expect(open).toHaveBeenCalledExactlyOnceWith("https://example.com/device", "_blank", "noopener");
});

test("a sign-in named in the address is selected in the list, not opened as a page", () => {
  show({ logins: [loginVm({ id: "l1" })] }, "l1");
  expect(screen.getByTestId("inbox-list")).toBeTruthy();
  expect(screen.getByTestId("inbox-row").className).toContain("on");
});

test("open questions are listed under Needs you with project and thread; the coordinator's says Coordinator", () => {
  show({
    questions: [
      questionVm({ id: "q1", createdMs: Date.now() }),
      questionVm({ id: "q2", from: "coordinator", threadTitle: "ignored", createdMs: Date.now() }),
    ],
  });
  const items = screen.getAllByTestId("inbox-question");
  expect(items.map((i) => rowText(i, "inqwho"))).toEqual([
    "Site · Fix the login pagenow",
    "Site · Coordinatornow",
  ]);
  expect(within(items[0] as HTMLElement).getByText("Which database?")).toBeTruthy();
  expect(screen.queryByTestId("inbox-group-setup")).toBeNull();
});

test("a step whose question is listed is answered there: it is not under Setup, and its head opens the step", async () => {
  show({
    questions: [questionVm({ id: "q1" })],
    pending: [approvalVm({ id: "a1", question: "q1" }), approvalVm({ id: "a2", detail: "ls" })],
  });
  const setup = within(screen.getByTestId("inbox-group-setup")).getAllByTestId("inbox-row");
  expect(setup.map((r) => rowText(r, "a"))).toEqual(["ls"]);
  await userEvent.click(within(screen.getByTestId("inbox-question")).getByTestId("inbox-row"));
  expect(location.pathname).toBe("/inbox/a1");
});

test("a step whose question is not in the list waits under Setup", () => {
  show({ pending: [approvalVm({ id: "a1", question: "gone" })] });
  expect(within(screen.getByTestId("inbox-group-setup")).getAllByTestId("inbox-row")).toHaveLength(1);
});

test("a row opens its page", async () => {
  show({ pending: [approvalVm({ id: "a9" })] });
  await userEvent.click(screen.getByTestId("inbox-row"));
  expect(location.pathname).toBe("/inbox/a9");
});

test("a pending step's page has Approve and Deny; Back returns to the list", async () => {
  history.replaceState(null, "", "/inbox/a1");
  show({ pending: [approvalVm({ id: "a1" })] }, "a1");
  const page = screen.getByTestId("approval-detail");
  expect(within(page).getByTestId("approve")).toBeTruthy();
  expect(within(page).getByTestId("deny")).toBeTruthy();
  expect(screen.queryByTestId("inbox-list")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Inbox" }));
  expect(location.pathname).toBe("/inbox");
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

test("an unknown id shows the list", () => {
  show({ pending: [approvalVm({ id: "a1" })] }, "nope");
  expect(screen.getByTestId("inbox-list")).toBeTruthy();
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
  expect(screen.queryByTestId("inbox-question")).toBeNull();
  expect(within(screen.getByTestId("inbox-group-setup")).getAllByTestId("inbox-row")).toHaveLength(1);
  expect(c.sentOf("approvalResolve")).toEqual([]);
  await act(() => vi.advanceTimersByTimeAsync(4000));
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "allow", scope: "once" }]);
  expect(screen.getByTestId("inbox-question")).toBeTruthy();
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

test("the list follows the inbox stream", async () => {
  const c = show({});
  c.inbox = inboxView({ pending: [approvalVm({ detail: "make deploy" })] });
  c.emit("inbox");
  expect(await screen.findByText("make deploy")).toBeTruthy();
});

test("wide: the title sits in the toolbar, not as a large title", () => {
  show({}, undefined, true);
  expect(screen.getByTestId("title").tagName).toBe("B");
});

test("deleting a question folds it to Deleted · Undo, then closes it without an answer after five seconds", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = show({ questions: [questionVm({ id: "q1" }), questionVm({ id: "q2" })] });
  act(() => screen.getAllByTestId("inbox-delete")[0]?.click());
  expect(screen.getAllByTestId("inbox-question")).toHaveLength(1);
  expect(screen.getByTestId("inbox-deleted").textContent).toBe("Deleted·Undo");
  await act(() => vi.advanceTimersByTimeAsync(4999));
  expect(c.sentOf("questionAnswer")).toEqual([]);
  await act(() => vi.advanceTimersByTimeAsync(1));
  expect(c.sentOf("questionAnswer")).toEqual([{ id: "q1", answers: [], from: "inbox", dismiss: true }]);
  expect(screen.queryByTestId("inbox-deleted")).toBeNull();
  expect(screen.getAllByTestId("inbox-question")).toHaveLength(1);
});

test("Undo puts the question back where it was and sends nothing", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = show({ questions: [questionVm({ id: "q1" })] });
  act(() => screen.getByTestId("inbox-delete").click());
  act(() => screen.getByTestId("inbox-undo").click());
  expect(screen.getByTestId("inbox-question")).toBeTruthy();
  await act(() => vi.advanceTimersByTimeAsync(6000));
  expect(c.sentOf("questionAnswer")).toEqual([]);
});

test("deleting a setup step denies it once after the undo window", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = show({ pending: [approvalVm({ id: "a1", action: "pair", detail: "Laptop" })] });
  act(() => screen.getByTestId("inbox-delete").click());
  expect(within(screen.getByTestId("inbox-group-setup")).getByTestId("inbox-deleted")).toBeTruthy();
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "deny", scope: "once" }]);
  expect(screen.queryByTestId("inbox-group-setup")).toBeNull();
});

test("a refused delete brings the question back", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const c = new FakeClient().fail("questionAnswer", "conflict", "already answered");
  c.inbox = inboxView({ questions: [questionVm({ id: "q1" })] });
  renderScreen(<InboxScreen />, { client: c });
  act(() => screen.getByTestId("inbox-delete").click());
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(screen.getByTestId("inbox-question")).toBeTruthy();
});

test("sign-ins have no delete", () => {
  show({ logins: [loginVm({ id: "l1" })] });
  expect(screen.queryByTestId("inbox-delete")).toBeNull();
});
