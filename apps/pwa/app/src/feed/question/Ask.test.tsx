import type { AuthState, QuestionVm } from "@app/client";
import { stepUp } from "@app/client";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { keepDraft } from "../../lib/drafts.ts";
import { clearLater } from "../../lib/later.ts";
import { hideToast, useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { item } from "../../test/feedItems.ts";
import { wrapper } from "../../test/render.tsx";
import { fleetView, machineVm, questionVm } from "../../test/vm.ts";
import { Answered } from "./Answered.tsx";
import { AskOr, useOpenQuestions } from "./AskOr.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  stepUp: vi.fn(),
}));

beforeEach(() => {
  vi.useFakeTimers();
  vi.mocked(stepUp).mockReset().mockResolvedValue(undefined);
});
afterEach(() => {
  clearLater();
  keepDraft("chat:p1", "");
  hideToast();
  vi.useRealTimers();
});

function Chat({ qs }: { qs: QuestionVm[] }) {
  const open = useOpenQuestions(qs.map((q) => item("question", { question: q })));
  return (
    <>
      {qs.map((q) => (
        <Answered key={q.id} q={q} from="chat" />
      ))}
      <AskOr open={open} stream="chat:p1" project="p1" from="chat">
        {(tucked) => (
          <div data-testid="box">
            {tucked}
            <textarea aria-label="Message" />
          </div>
        )}
      </AskOr>
      <output data-testid="said">{useToast()?.text}</output>
    </>
  );
}

interface Opts {
  client?: FakeClient;
  wide?: boolean;
  passkeys?: number;
}

function show(q: QuestionVm | QuestionVm[], { client = new FakeClient(), wide, passkeys = 0 }: Opts = {}) {
  client.fleet = fleetView({ machines: [machineVm({ id: "m-box", name: "box", online: true })] });
  const { Wrap } = wrapper({ client, wide });
  const auth: AuthState = {
    setup: true,
    signedIn: true,
    name: "Dana",
    passkeys,
    providers: { email: true, github: false, apple: false },
  };
  const session = { auth, refresh: async () => {} };
  const ui = (now: QuestionVm | QuestionVm[]) => (
    <AuthContext value={session}>
      <Chat qs={[now].flat()} />
    </AuthContext>
  );
  const view = render(ui(q), { wrapper: Wrap });
  return { client, again: (next: QuestionVm) => view.rerender(ui(next)) };
}

const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
const states = () => screen.queryAllByTestId("question").map((q) => q.dataset.state);
const options = () => screen.getAllByTestId<HTMLButtonElement>("question-option");
const press = async (el: Element | undefined) => {
  fireEvent.click(el as Element);
  await wait(0);
};
const answers = (c: FakeClient) => c.sentOf("questionAnswer").map((x) => x.answers);
const said = () => screen.queryAllByTestId("question-answered").map((x) => x.textContent);

const choices = (prompt: string, labels: string[], multi = false) => ({
  prompt,
  header: "",
  options: labels.map((label) => ({ label, detail: "" })),
  recommended: -1,
  multi,
});

const allow = (over: Partial<QuestionVm> = {}) =>
  questionVm({
    from: "policy",
    detail: "terraform apply",
    items: [choices("Run this?", ["Allow", "Don't allow"])],
    ...over,
  });

const machines = (...names: string[]) =>
  questionVm({
    from: "policy",
    action: "machine",
    allowText: false,
    items: names.map((n) =>
      choices(`Use ${n} for this project?`, ["Allow Once", "Always Allow", "Don't Allow"]),
    ),
    machines: names.map((n) => ({ id: `m-${n}`, name: n, os: "linux", usedBy: "" })),
  });

describe("an answer", () => {
  test("waits five seconds with Undo, which sends nothing and asks again", async () => {
    const { client } = show(questionVm());
    await press(options()[0]);
    expect(states()).toEqual(["held"]);
    expect(said()).toEqual(["Postgres"]);
    await press(screen.getByTestId("question-undo"));
    await wait(10_000);
    expect(client.sent).toEqual([]);
    expect(states()).toEqual(["open"]);
  });

  test("one the broker refuses says why and asks again", async () => {
    show(questionVm(), { client: new FakeClient().fail("questionAnswer", "gone", "Someone else answered") });
    await press(options()[0]);
    await wait(5000);
    expect(screen.getByTestId("said").textContent).toBe("Someone else answered");
    expect(states()).toEqual(["open"]);
  });

  test("from another device wins over yours, which is never sent", async () => {
    const { client, again } = show(questionVm());
    await press(options()[0]);
    again(questionVm({ state: "answered", answers: [{ chosen: [1], text: "" }], answeredFrom: "inbox" }));
    await wait(10_000);
    expect(client.sent).toEqual([]);
    expect(said()).toEqual(["SQLite"]);
    expect(screen.queryByTestId("question-undo")).toBeNull();
  });

  test("in your own words is sent trimmed, with nothing chosen", async () => {
    const { client } = show(questionVm());
    fireEvent.change(screen.getByTestId("question-text"), { target: { value: "  MySQL please " } });
    fireEvent.keyDown(screen.getByTestId("question-text"), { key: "Enter" });
    await wait(5000);
    expect(answers(client)).toEqual([[{ chosen: [], text: "MySQL please" }]]);
  });
});

test("while the app is away nothing can be answered, by hand or by key, and what you typed stays", async () => {
  const { client } = show(questionVm(), { wide: true });
  const text = screen.getByTestId<HTMLTextAreaElement>("question-text");
  fireEvent.change(text, { target: { value: "MySQL" } });
  for (const away of ["offline", "connecting"] as const) {
    act(() => client.setConnection(away));
    expect(options().every((o) => o.disabled)).toBe(true);
    fireEvent.keyDown(window, { key: "1" });
    fireEvent.keyDown(text, { key: "Enter" });
  }
  await wait(10_000);
  expect([states(), client.sent]).toEqual([["open"], []]);
  act(() => client.setConnection("open"));
  expect(options().some((o) => o.disabled)).toBe(false);
  fireEvent.keyDown(text, { key: "Enter" });
  await wait(5000);
  expect(answers(client)).toEqual([[{ chosen: [], text: "MySQL" }]]);
});

const step = () => screen.getByTestId("question-step").textContent;

describe("several questions in one", () => {
  const two = questionVm({
    items: [
      choices("Which database?", ["Postgres", "SQLite"]),
      choices("Which regions?", ["EU", "US", "Asia"], true),
    ],
  });

  test("go one at a time; one with several choices waits for Done", async () => {
    const { client } = show(two);
    expect(step()).toBe("1 of 2");
    await press(options()[0]);
    expect([step(), screen.getByTestId("item-title").textContent]).toEqual(["2 of 2", "Which regions?"]);
    const done = screen.getByTestId<HTMLButtonElement>("question-next");
    expect([done.textContent, done.disabled]).toEqual(["Done", true]);
    await press(options()[0]);
    await press(options()[2]);
    await press(options()[0]);
    await press(options()[1]);
    expect(states()).toEqual(["open"]);
    await press(done);
    expect(said()).toEqual(["Postgres", "Asia, US"]);
    await wait(5000);
    expect(answers(client)).toEqual([
      [
        { chosen: [0], text: "" },
        { chosen: [2, 1], text: "" },
      ],
    ]);
  });

  test("Undo starts from the first again with nothing chosen", async () => {
    show(two);
    await press(options()[0]);
    await press(options()[0]);
    await press(screen.getByTestId("question-next"));
    await press(screen.getByTestId("question-undo"));
    expect(step()).toBe("1 of 2");
    await press(options()[1]);
    expect(options().map((o) => o.getAttribute("aria-pressed"))).toEqual(["false", "false", "false"]);
  });
});

describe("a project asks to use a machine", () => {
  test("it names the machine, its system and whether it is online, and takes no other words", () => {
    show(machines("box"));
    expect(screen.getByTestId("question-machine").textContent).toBe("box, Linux, online");
    expect(options().map((o) => o.querySelector(".t-strong")?.textContent)).toEqual([
      "Allow Once",
      "Always Allow",
      "Don’t Allow",
    ]);
    expect(screen.queryByTestId("question-text")).toBeNull();
  });

  test("Always Allow asks for your passkey first; Allow Once does not", async () => {
    const { client } = show(machines("box"), { passkeys: 1 });
    await press(options()[0]);
    expect(stepUp).not.toHaveBeenCalled();
    await press(screen.getByTestId("question-undo"));
    await press(options()[1]);
    expect(stepUp).toHaveBeenCalledTimes(1);
    await wait(5000);
    expect(answers(client)).toEqual([[{ chosen: [1], text: "" }]]);
  });

  test("a passkey prompt you close leaves it open and sends nothing", async () => {
    vi.mocked(stepUp).mockRejectedValue(new DOMException("closed", "NotAllowedError"));
    const { client } = show(machines("box"), { passkeys: 1 });
    await press(options()[1]);
    await wait(10_000);
    expect(states()).toEqual(["open"]);
    expect(client.sent).toEqual([]);
  });

  test("with no passkey yet, Always Allow is sent as it is", async () => {
    const { client } = show(machines("box"));
    await press(options()[1]);
    await wait(5000);
    expect(stepUp).not.toHaveBeenCalled();
    expect(answers(client)).toHaveLength(1);
  });

  test("several machines are answered one at a time", async () => {
    const { client } = show(machines("box", "mac"));
    await press(options()[0]);
    expect(screen.getByTestId("question-machine").textContent).toBe("mac, Linux, offline");
    await press(options()[2]);
    expect(said()).toEqual(["Allow Once", "Don’t Allow"]);
    await wait(5000);
    expect(answers(client)[0].map((a: { chosen: number[] }) => a.chosen)).toEqual([[0], [2]]);
  });
});

describe("a question that is settled", () => {
  test("opens to what was offered with your choice ticked", async () => {
    show(questionVm({ state: "answered", answers: [{ chosen: [1], text: "on a volume" }] }));
    expect(said()).toEqual(["SQLite\non a volume"]);
    const fold = screen.getByTestId("question-fold");
    await press(fold);
    expect(fold.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByTestId("question").querySelectorAll(".offer svg")).toHaveLength(1);
  });

  test("closed from elsewhere it is one quiet line", () => {
    show(questionVm({ state: "closed", answeredFrom: "inbox" }));
    expect(screen.getByTestId("question-closed").textContent).toBe("Database, deleted in the Inbox");
  });
});

describe("the box under a question", () => {
  test("the oldest question is asked first, the next one after your answer", async () => {
    const later = questionVm({ id: "q2", createdMs: 20, items: [choices("Which name?", ["A"])] });
    show([later, questionVm({ createdMs: 10 })]);
    expect(screen.getByTestId("item-title").textContent).toBe("Which database?");
    await press(options()[0]);
    expect(screen.getByTestId("item-title").textContent).toBe("Which name?");
  });

  test("it folds to its first line so you can write, and opens again", async () => {
    show(questionVm());
    await press(screen.getByRole("button", { name: "Write a Message" }));
    expect(screen.getByLabelText("Message")).toBeTruthy();
    const line = screen.getByTestId("question-fold");
    expect(line.textContent).toBe("Which database?");
    await press(line);
    expect(states()).toEqual(["open"]);
  });

  test("a message you were writing is not taken away by a question that comes", () => {
    keepDraft("chat:p1", "Also, ");
    show(questionVm());
    expect(screen.getByTestId("box")).toBeTruthy();
    expect(states()).toEqual([]);
  });
});

async function key(over: KeyboardEventInit) {
  fireEvent.keyDown(document.activeElement ?? document.body, over);
  await wait(0);
}

describe("the keys", () => {
  test("a number picks its choice, and one past the last does nothing", async () => {
    show(questionVm(), { wide: true });
    await key({ key: "3" });
    expect(states()).toEqual(["open"]);
    await key({ key: "2" });
    expect(said()).toEqual(["SQLite"]);
  });

  test("a number typed in the field is a number", async () => {
    show(questionVm(), { wide: true });
    screen.getByTestId("question-text").focus();
    await key({ key: "2" });
    expect(states()).toEqual(["open"]);
  });

  test("the command key with Return allows and with Delete does not; plain Return does nothing", async () => {
    show(allow(), { wide: true });
    await key({ key: "Enter" });
    expect(states()).toEqual(["open"]);
    await key({ key: "Enter", metaKey: true });
    expect(said()).toEqual(["Allow"]);
    await press(screen.getByTestId("question-undo"));
    await key({ key: "Backspace", ctrlKey: true });
    expect(said()).toEqual(["Don’t allow"]);
  });

  test("they rest while a menu or a dialog is open", async () => {
    show(questionVm(), { wide: true });
    const dialog = document.body.appendChild(document.createElement("div"));
    dialog.setAttribute("role", "dialog");
    await key({ key: "2" });
    dialog.remove();
    expect(states()).toEqual(["open"]);
  });
});
