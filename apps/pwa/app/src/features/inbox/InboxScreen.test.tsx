import { lookOf, useDesk } from "@app/ui";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { clearLater } from "../../lib/later.ts";
import { match, usePath } from "../../lib/router.ts";
import { hideToast, takeToastAction, useToast, useToastSeat } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { approvalVm, inboxView, loginVm, questionVm } from "../../test/vm.ts";
import { InboxColumn } from "./InboxColumn.tsx";
import type { Place } from "./InboxDesk.tsx";
import { InboxScreen } from "./InboxScreen.tsx";

const FIVE = 5000;

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  history.replaceState(null, "", "/inbox");
});

afterEach(() => {
  clearLater();
  hideToast();
  vi.useRealTimers();
});

const user = userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) });

function Inbox({ beside }: { beside?: (p: Place) => React.ReactNode }) {
  const said = useToast();
  const seat = useToastSeat();
  const id = match("/inbox/:id", usePath())?.id;
  return (
    <>
      {useDesk() && <InboxColumn id={id} />}
      <div className="stage">
        <InboxScreen id={id} beside={beside} />
      </div>
      <output
        data-testid="said"
        data-face={said?.look?.color}
        data-seat={seat ? `${seat.x} ${seat.low}` : ""}
      >
        {said?.text}
      </output>
    </>
  );
}

function show(
  inbox: Parameters<typeof inboxView>[0],
  {
    wide = false,
    beside,
    client = new FakeClient(),
  }: Parameters<typeof Inbox>[0] & { wide?: boolean; client?: FakeClient } = {},
) {
  client.inbox = inboxView(inbox);
  return renderScreen(<Inbox beside={beside} />, { client, wide });
}

const open = () => screen.queryByTestId("item-title")?.textContent;
const rows = () =>
  screen.queryAllByTestId("inbox-row").map((r) => r.querySelector(".ask1, .two")?.textContent);
const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
const q = (id: string, prompt: string, createdMs: number) =>
  questionVm({ id, createdMs, items: [{ ...questionVm().items[0], prompt } as never] });

test("on a phone the newest stands open and the rest are rows; a row opens in its place", async () => {
  show({ questions: [q("q1", "Older?", 1), q("q2", "Newer?", 2)] });
  expect(open()).toBe("Newer?");
  expect(rows()).toEqual(["Older?"]);
  await user.click(screen.getByTestId("inbox-row"));
  expect(location.pathname).toBe("/inbox/q1");
  expect(open()).toBe("Older?");
  expect(rows()).toEqual(["Newer?"]);
});

test("an answer leaves the list, opens the next, and is sent once its Undo is over", async () => {
  const c = show({ questions: [q("q1", "Older?", 1), q("q2", "Newer?", 2)] });
  await user.click(screen.getAllByTestId("question-option")[1] as HTMLElement);
  expect(open()).toBe("Older?");
  expect(rows()).toEqual([]);
  expect(screen.getByTestId("said").textContent).toBe("Answered");
  await wait(FIVE - 200);
  expect(c.sentOf("questionAnswer")).toEqual([]);
  await wait(200);
  expect(c.sentOf("questionAnswer")).toEqual([
    { id: "q2", answers: [{ chosen: [1], text: "" }], from: "inbox" },
  ]);
});

test("Undo brings an answered question back and opens it", async () => {
  const c = show({ questions: [q("q1", "Older?", 1), q("q2", "Newer?", 2)] });
  await user.click(screen.getAllByTestId("question-option")[0] as HTMLElement);
  act(() => void takeToastAction());
  expect(open()).toBe("Newer?");
  await wait(FIVE * 2);
  expect(c.sentOf("questionAnswer")).toEqual([]);
});

test("a step waits for its Undo, then goes to the broker once", async () => {
  const c = show({ pending: [approvalVm({ id: "a1", why: "Clean the build?" })] });
  await user.click(screen.getByTestId("approve"));
  expect(screen.getByTestId("said").textContent).toBe("Allowed");
  expect(screen.getByTestId("inbox-clear")).toBeTruthy();
  await wait(FIVE);
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "allow", scope: "once" }]);
});

test("while the app is away a step can't be allowed, by hand or by key", async () => {
  const client = new FakeClient();
  client.connection = "offline";
  show(
    { pending: [approvalVm({ id: "a1", thread: "t1", why: "Clean the build?" })] },
    { wide: true, client },
  );
  const off = ["approve", "deny", "ask-why"].map((id) => screen.getByTestId<HTMLButtonElement>(id).disabled);
  expect(off).toEqual([true, true, true]);
  fireEvent.keyDown(window, { key: "Enter", ctrlKey: true });
  await wait(FIVE * 2);
  expect(client.sentOf("approvalResolve")).toEqual([]);
  expect(open()).toBe("Clean the build?");
});

test("a message between threads can be allowed for the whole conversation", async () => {
  const c = show({ pending: [approvalVm({ id: "a1", action: "peer_message", detail: "hello" })] });
  expect(screen.getByTestId("message-text").textContent).toBe("hello");
  await user.click(screen.getByTestId("allow-conversation"));
  await wait(FIVE);
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "allow", scope: "conversation" }]);
});

test("a new machine joins at the press, with nothing to undo", async () => {
  const pair = approvalVm({
    id: "a1",
    action: "pair",
    detail: "Mini",
    project: "",
    fingerprint: "AB12 CD34",
  });
  const c = show({ pending: [pair] });
  expect(screen.getByTestId("fingerprint").textContent).toBe("AB12 CD34");
  await user.click(screen.getByTestId("approve"));
  expect(c.sentOf("approvalResolve")).toHaveLength(1);
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("Mini joined"));
  expect(takeToastAction()).toBe(false);
});

test("a machine the broker refuses stays, and the reason is said", async () => {
  const c = new FakeClient().fail("approvalResolve", "conflict", "This code is used up.");
  show({ pending: [approvalVm({ id: "a1", action: "pair", detail: "Mini", project: "" })] }, { client: c });
  await user.click(screen.getByTestId("approve"));
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("This code is used up."));
  expect(open()).toBe("Add Mini?");
});

test("Ask Why writes to the thread that asks and goes there", async () => {
  const c = show({ pending: [approvalVm({ id: "a1", detail: "rm -rf build" })] });
  await user.click(screen.getByTestId("ask-why"));
  expect(c.sentOf("threadSend")).toEqual([{ thread: "t1", text: "Why do you need this: rm -rf build?" }]);
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
});

test("a sign-in shows its code and opens its page in a new tab", async () => {
  const away = vi.spyOn(window, "open").mockReturnValue(null);
  show({ logins: [loginVm({ id: "l1", harness: "codex", code: "ABCD-1234" })] });
  expect(screen.getByTestId("sign-in-code").textContent).toBe("ABCD-1234");
  await user.click(screen.getByTestId("open-login"));
  expect(away).toHaveBeenCalledExactlyOnceWith("https://example.com/device", "_blank", "noopener");
});

test.each([
  ["Close on its card", "sign-in-close"],
  ["Delete under its row", "inbox-delete"],
])("%s takes a sign-in away on every device, once its Undo is over", async (_, button) => {
  const c = show({ logins: [loginVm({ id: "l1", harness: "codex", machine: "m2" })] });
  fireEvent.click(screen.getByTestId(button));
  expect(screen.getByTestId("inbox-clear")).toBeTruthy();
  act(() => void takeToastAction());
  expect(screen.getByTestId("sign-in-page")).toBeTruthy();
  await wait(FIVE * 2);
  expect(c.sent).toEqual([]);
  fireEvent.click(screen.getByTestId(button));
  await wait(FIVE);
  expect(c.sentOf("signInClose")).toEqual([{ machine: "m2", harness: "codex" }]);
});

function deleteTwo() {
  for (let i = 0; i < 2; i++) fireEvent.click(screen.getAllByTestId("inbox-delete")[0] as HTMLElement);
}

test("deletes close a question without an answer and turn a step down; Undo takes back all that wait", async () => {
  const c = show(
    { questions: [q("q1", "Older?", 1)], pending: [approvalVm({ id: "a1", createdMs: 2 })] },
    { wide: true },
  );
  deleteTwo();
  expect(screen.getByTestId("said").textContent).toBe("2 deleted");
  expect(rows()).toEqual([]);
  act(() => void takeToastAction());
  expect(rows()).toHaveLength(2);
  await wait(FIVE * 2);
  expect(c.sent).toEqual([]);
  deleteTwo();
  await wait(FIVE);
  expect(c.sentOf("questionAnswer")).toEqual([{ id: "q1", answers: [], from: "inbox", dismiss: true }]);
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "deny", scope: "once" }]);
});

test("a wide window keeps the list beside the open item; Delete on a row moves the focus to the next", () => {
  show({ questions: [q("q1", "Older?", 1), q("q2", "Newer?", 2)] }, { wide: true });
  expect(rows()).toEqual(["Newer?", "Older?"]);
  expect(within(screen.getByTestId("approval-detail")).getByTestId("item-title").textContent).toBe("Newer?");
  const [first, second] = screen.getAllByTestId("inbox-row");
  expect(first?.getAttribute("aria-current")).toBe("true");
  act(() => second?.focus());
  fireEvent.keyDown(second as HTMLElement, { key: "Delete" });
  expect(rows()).toEqual(["Newer?"]);
  expect(document.activeElement).toBe(first);
});

test("in a wide window the keys answer: a number picks, Ctrl and Return allows", async () => {
  const c = show(
    { questions: [q("q1", "Which?", 2)], pending: [approvalVm({ id: "a1", why: "Clean?", createdMs: 1 })] },
    { wide: true },
  );
  fireEvent.keyDown(window, { key: "2" });
  await waitFor(() => expect(open()).toBe("Clean?"));
  fireEvent.keyDown(window, { key: "Enter", ctrlKey: true });
  await wait(FIVE);
  expect(c.sentOf("questionAnswer")[0]).toMatchObject({ id: "q1", answers: [{ chosen: [1] }] });
  expect(c.sentOf("approvalResolve")).toEqual([{ id: "a1", decision: "allow", scope: "once" }]);
});

const beside = (p: Place) => <div data-testid="feed-of">{`${p.project} ${p.thread}`}</div>;

test("beside the list stands the chat that asks; what no project asks stands alone", async () => {
  show(
    {
      questions: [q("q1", "Which?", 2)],
      logins: [loginVm({ id: "l1", machineName: "Studio", createdMs: 1 })],
    },
    { wide: true, beside },
  );
  expect(screen.getByTestId("feed-of").textContent).toBe("p1 t1");
  await user.click(screen.getAllByTestId("inbox-row")[1] as HTMLElement);
  expect(screen.queryByTestId("feed-of")).toBeNull();
  expect(screen.getByTestId("sign-in-page")).toBeTruthy();
});

test("a machine's card has a page of its own: whose it is, what it is, and its code in big", () => {
  const pair = approvalVm({ id: "a1", action: "pair", detail: "Mini", project: "", fingerprint: "482 913" });
  show({ pending: [pair] }, { wide: true, beside });
  const page = within(screen.getByTestId("approval-detail"));
  expect(page.getByTestId("title").parentElement?.parentElement?.textContent).toBe("MiniNew machine");
  expect(page.getByTestId("fingerprint").textContent).toBe("482 913");
  expect(screen.getByTestId("inbox-fact").textContent).toBe("482 913");
});

const dock = (p: Place) => (
  <div
    className="dockwrap"
    ref={(el) => {
      if (el) Object.defineProperty(el, "offsetTop", { value: 700 });
    }}
  >
    {p.ask}
  </div>
);

test("Undo stands over the box of the next question, with the face of the project that was answered", async () => {
  const height = vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockReturnValue(900);
  const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(1000);
  show(
    { questions: [q("q1", "Older?", 1), q("q2", "Newer?", 2)], logins: [loginVm({ id: "l1" })] },
    { wide: true, beside: dock },
  );
  const said = screen.getByTestId("said").dataset;
  await user.click(screen.getAllByTestId("question-option")[0] as HTMLElement);
  expect([said.seat, said.face]).toEqual(["500 210", lookOf("p1", "").color]);
  await user.click(screen.getAllByTestId("question-option")[0] as HTMLElement);
  expect(said.seat).toBe("500 20");
  act(() => history.replaceState(null, "", "/settings"));
  act(() => void dispatchEvent(new PopStateEvent("popstate")));
  expect(said.seat).toBe("");
  height.mockRestore();
  width.mockRestore();
});

test("an item that is gone leads back to the Inbox", async () => {
  history.replaceState(null, "", "/inbox/old");
  show({ questions: [q("q1", "Which?", 1)] });
  await waitFor(() => expect(location.pathname).toBe("/inbox"));
  expect(open()).toBe("Which?");
});

test("with nothing asked the Inbox says so, on a wide window too", () => {
  show({}, { wide: true });
  expect(screen.getByTestId("inbox-clear").textContent).toContain("Nothing needs you");
  expect(screen.queryByTestId("approval-detail")).toBeNull();
});
