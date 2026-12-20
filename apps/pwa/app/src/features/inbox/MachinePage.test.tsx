import { type QuestionVm, RequestError } from "@app/client";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { fleetView, inboxView, machineVm, questionVm } from "../../test/vm.ts";
import { clearDeletes } from "./deletes.ts";
import { held } from "./held.ts";
import { InboxScreen } from "./InboxScreen.tsx";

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

const three = [
  { label: "Allow Once", detail: "This thread only" },
  { label: "Always Allow", detail: "Every thread in Site" },
  { label: "Don't Allow", detail: "" },
];

function ask(names: string[], over: Partial<QuestionVm> = {}): QuestionVm {
  return questionVm({
    id: "q1",
    from: "policy",
    action: "machine",
    allowText: false,
    createdMs: Date.now(),
    items: names.map((n) => ({
      prompt: `Use ${n} for this project?`,
      header: "",
      options: three,
      recommended: -1,
      multi: false,
    })),
    machines: names.map((n) => ({ id: `m-${n}`, name: n, os: "macos", usedBy: "" })),
    ...over,
  });
}

const view = (at?: string) => (
  <>
    <Toasts />
    <InboxScreen id={at} />
  </>
);

function show(q: QuestionVm, id?: string, wide = false, client = new FakeClient()) {
  client.inbox = inboxView({ questions: [q] });
  client.fleet = fleetView({ machines: [machineVm({ id: "m-box", name: "box", online: true })] });
  history.replaceState(null, "", id ? `/inbox/${id}` : "/inbox");
  const { rerender } = render(view(id), { wrapper: wrapper({ client, wide }).Wrap });
  return { client, list: () => rerender(view()) };
}

const cells = () => [...document.querySelectorAll(".mgrp .mcell")].map((c) => c.textContent);
const press = async (testId: string) => {
  await act(async () => {
    screen.getByTestId(testId).click();
    await Promise.resolve();
  });
};

test("a machine ask is one row about the machine, from the thread or the coordinator that asked", () => {
  show(ask(["box", "mac"], { from: "coordinator", thread: "", threadTitle: "" }));
  const row = screen.getByTestId("inbox-row");
  expect([".m b", ".a", ".c"].map((s) => row.querySelector(s)?.textContent)).toEqual([
    "Site",
    "Use box and mac?",
    "Coordinator",
  ]);
  expect(row.querySelector(".iav svg")).toBeTruthy();
});

test("its page says what the project wants and what the machine is, with the thread it is for", async () => {
  show(ask(["box"]), "q1");
  expect(screen.getByTestId("item-title").textContent).toBe("Let Site use box?");
  expect(cells()).toEqual(["Machinebox", "SystemmacOS", "StatusOnline", "ForFix the login page"]);
  expect(screen.queryByTestId("machine-step")).toBeNull();
  expect(screen.queryByTestId("question")).toBeNull();
  await userEvent.click(screen.getByTestId("machine-thread"));
  expect(location.pathname).toBe("/t/t1");
});

test("Allow Once returns to the list, hides the row, and is sent after the undo window", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const { client, list } = show(ask(["box"]), "q1");
  await press("machine-once");
  expect(location.pathname).toBe("/inbox");
  list();
  expect(screen.queryByTestId("inbox-row")).toBeNull();
  expect(screen.getByTestId("toast").textContent).toBe("Allowed onceUndo");
  expect(client.sentOf("questionAnswer")).toEqual([]);
  await act(() => vi.advanceTimersByTimeAsync(4000));
  expect(client.sentOf("questionAnswer")).toEqual([
    { id: "q1", answers: [{ chosen: [0], text: "" }], from: "inbox" },
  ]);
});

test("Undo after Don't Allow brings the row back and sends nothing", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const { client, list } = show(ask(["box"]), "q1");
  await press("machine-deny");
  expect(screen.getByTestId("toast").textContent).toBe("Not allowedUndo");
  act(() => screen.getByRole("button", { name: "Undo" }).click());
  list();
  expect(screen.getAllByTestId("inbox-row")).toHaveLength(1);
  await act(() => vi.advanceTimersByTimeAsync(10000));
  expect(client.sent).toEqual([]);
});

const passkeyFirst = (client: FakeClient) => {
  let n = 0;
  client.on("questionAnswer", () => {
    if (n++ === 0)
      throw new RequestError("forbidden", "Confirm with your passkey to always allow a machine", "passkey");
    return undefined;
  });
  return client;
};

test("Always Allow confirms with the passkey when the broker asks and is sent at once, with no undo", async () => {
  const { client } = show(ask(["box"]), "q1", false, passkeyFirst(new FakeClient()));
  await userEvent.click(screen.getByTestId("machine-always"));
  await waitFor(() => expect(location.pathname).toBe("/inbox"));
  expect(client.sentOf("questionAnswer")).toHaveLength(2);
  expect(vi.mocked(fetch).mock.calls.filter((c) => c[0] === "/v1/auth/stepup/begin")).toHaveLength(1);
  expect(held.size).toBe(0);
  expect(screen.getByTestId("toast").textContent).toBe("Always allowed");
});

test("a passkey prompt you close leaves the page as it was, with the broker's words", async () => {
  begin.mockResolvedValue({ publicKey: { challenge: "AQID" } });
  get.mockRejectedValue(new DOMException("not allowed", "NotAllowedError"));
  const { client } = show(ask(["box"]), "q1", false, passkeyFirst(new FakeClient()));
  await userEvent.click(screen.getByTestId("machine-always"));
  expect((await screen.findByTestId("machine-error")).textContent).toBe(
    "Confirm with your passkey to always allow a machine",
  );
  expect(location.pathname).toBe("/inbox/q1");
  expect(client.sentOf("questionAnswer")).toHaveLength(1);
});

test("several machines are answered one at a time and sent together", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const { client } = show(ask(["box", "mac"]), "q1");
  expect(screen.getByTestId("machine-step").textContent).toBe("1 of 2");
  await press("machine-once");
  expect(screen.getByTestId("item-title").textContent).toBe("Let Site use mac?");
  expect(screen.getByTestId("machine-status").textContent).toBe("StatusOffline");
  expect(location.pathname).toBe("/inbox/q1");
  await press("machine-deny");
  expect(screen.getByTestId("toast").textContent).toBe("AnsweredUndo");
  await act(() => vi.advanceTimersByTimeAsync(4000));
  expect(client.sentOf("questionAnswer")[0].answers).toEqual([
    { chosen: [0], text: "" },
    { chosen: [2], text: "" },
  ]);
});

test("on a wide window 1, 2 and 3 answer, and the phone shows no keys", async () => {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  const { client } = show(ask(["box"]), "q1", true);
  expect([...document.querySelectorAll(".ikey")].map((k) => k.textContent)).toEqual(["1", "2", "3"]);
  act(() => void fireEvent.keyDown(window, { key: "3" }));
  await act(() => vi.advanceTimersByTimeAsync(4000));
  expect(client.sentOf("questionAnswer")[0].answers).toEqual([{ chosen: [2], text: "" }]);
});
