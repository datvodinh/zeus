import type { QuestionVm } from "@app/client";
import { stepUp } from "@app/client";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { useToast } from "../lib/toast.ts";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
import { questionVm } from "../test/vm.ts";
import { QuestionPanel } from "./QuestionPanel.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  stepUp: vi.fn(),
}));

beforeEach(() => {
  vi.useFakeTimers();
  vi.mocked(stepUp).mockResolvedValue(undefined);
});
afterEach(() => {
  vi.useRealTimers();
});

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(q: QuestionVm, from: "chat" | "inbox" | "thread" = "chat", client = new FakeClient()) {
  const { Wrap } = wrapper({ client });
  const view = render(
    <>
      <QuestionPanel q={q} from={from} />
      <Toasts />
    </>,
    { wrapper: Wrap },
  );
  const again = (next: QuestionVm) =>
    view.rerender(
      <>
        <QuestionPanel q={next} from={from} />
        <Toasts />
      </>,
    );
  return { client, again };
}

const panel = () => screen.getByTestId("question");
const options = () => screen.getAllByTestId<HTMLButtonElement>("question-option");
const click = (el: Element) => fireEvent.click(el);
const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

const two = (over: Partial<QuestionVm> = {}): QuestionVm =>
  questionVm({
    items: [
      {
        prompt: "Which database?",
        header: "Database",
        options: [
          { label: "Postgres", detail: "" },
          { label: "SQLite", detail: "" },
        ],
        recommended: -1,
        multi: false,
      },
      {
        prompt: "Which regions?",
        header: "",
        options: [
          { label: "EU", detail: "" },
          { label: "US", detail: "" },
          { label: "Asia", detail: "" },
        ],
        recommended: -1,
        multi: true,
      },
    ],
    ...over,
  });

describe("an open question", () => {
  test("shows the prompt, each option with its detail, and marks the recommended one", () => {
    show(questionVm());
    expect(panel().dataset.state).toBe("open");
    expect(panel().querySelector(".qprompt")?.textContent).toBe("Which database?");
    expect(options().map((o) => o.textContent)).toEqual(["PostgresThe one in useRecommended", "SQLite"]);
    expect(options().map((o) => o.getAttribute("aria-pressed"))).toEqual(["false", "false"]);
  });

  test("choosing holds the answer for five seconds, then sends it with where it was answered", async () => {
    const { client } = show(questionVm(), "inbox");
    click(options()[1] as Element);
    expect(panel().dataset.state).toBe("held");
    expect(screen.getByTestId("question-answered").textContent).toContain("Answered");
    expect(options().map((o) => [o.disabled, o.getAttribute("aria-pressed")])).toEqual([
      [true, "false"],
      [true, "true"],
    ]);
    await wait(4999);
    expect(client.sent).toEqual([]);
    await wait(1);
    expect(client.sentOf("questionAnswer")).toEqual([
      { id: "q1", answers: [{ chosen: [1], text: "" }], from: "inbox" },
    ]);
  });

  test("Undo within the five seconds sends nothing and opens the question again", async () => {
    const { client } = show(questionVm());
    click(options()[0] as Element);
    click(screen.getByTestId("question-undo"));
    await wait(10000);
    expect(client.sent).toEqual([]);
    expect(panel().dataset.state).toBe("open");
    expect(options().every((o) => !o.disabled && o.getAttribute("aria-pressed") === "false")).toBe(true);
  });

  test("leaving the page within the five seconds sends nothing", async () => {
    const { Wrap, client } = wrapper();
    const view = render(<QuestionPanel q={questionVm()} from="chat" />, { wrapper: Wrap });
    click(options()[0] as Element);
    view.unmount();
    await wait(10000);
    expect(client.sent).toEqual([]);
  });

  test("a refused answer opens the question again and toasts why", async () => {
    const client = new FakeClient().fail("questionAnswer", "gone", "Someone else answered");
    show(questionVm(), "chat", client);
    click(options()[0] as Element);
    await wait(5000);
    expect(screen.getByTestId("toast").textContent).toBe("Someone else answered");
    expect(panel().dataset.state).toBe("open");
  });
});

describe("answering in your own words", () => {
  test("is offered only when the question allows text", () => {
    show(questionVm({ allowText: false }));
    expect(screen.queryByTestId("question-own-words")).toBeNull();
  });

  test("sends the trimmed text with no option chosen", async () => {
    const { client } = show(questionVm());
    click(screen.getByTestId("question-own-words"));
    const send = screen.getByRole<HTMLButtonElement>("button", { name: "Send" });
    fireEvent.change(screen.getByLabelText("Your answer"), { target: { value: "   " } });
    expect(send.disabled).toBe(true);
    fireEvent.submit(screen.getByLabelText("Your answer"));
    expect(panel().dataset.state).toBe("open");
    fireEvent.change(screen.getByLabelText("Your answer"), { target: { value: "  MySQL please " } });
    click(send);
    expect(panel().dataset.state).toBe("held");
    await wait(5000);
    expect(client.sentOf("questionAnswer")[0].answers).toEqual([{ chosen: [], text: "MySQL please" }]);
  });

  test("Cancel goes back to the options", () => {
    show(questionVm());
    click(screen.getByTestId("question-own-words"));
    click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByLabelText("Your answer")).toBeNull();
    expect(screen.getByTestId("question-own-words")).toBeTruthy();
  });
});

describe("several questions", () => {
  test("go one at a time; a multiple choice waits for Done; the answers fold into a summary", async () => {
    const { client } = show(two());
    expect(panel().querySelector(".qstep")?.textContent).toBe("1 of 2");
    click(options()[0] as Element);
    expect(panel().querySelector(".qstep")?.textContent).toBe("2 of 2");
    expect(panel().querySelector(".qprompt")?.textContent).toBe("Which regions?");
    const done = screen.getByRole<HTMLButtonElement>("button", { name: "Done" });
    expect(done.disabled).toBe(true);
    click(options()[0] as Element);
    click(options()[2] as Element);
    click(options()[0] as Element);
    click(options()[1] as Element);
    expect(panel().dataset.state).toBe("open");
    click(done);
    expect(panel().dataset.state).toBe("held");
    expect(screen.getAllByTestId("question-summary").map((s) => s.textContent)).toEqual([
      "DatabasePostgres",
      "Which regions?Asia, US",
    ]);
    await wait(5000);
    expect(client.sentOf("questionAnswer")[0].answers).toEqual([
      { chosen: [0], text: "" },
      { chosen: [2, 1], text: "" },
    ]);
  });

  test("a multiple choice that is not last moves on with Next", () => {
    const q = two();
    show({ ...q, items: [q.items[1], q.items[0]] as QuestionVm["items"] });
    click(options()[1] as Element);
    click(screen.getByRole("button", { name: "Next" }));
    expect(panel().querySelector(".qprompt")?.textContent).toBe("Which database?");
  });

  test("your own words answer the question shown and move to the next", async () => {
    const { client } = show(two());
    click(screen.getByTestId("question-own-words"));
    fireEvent.change(screen.getByLabelText("Your answer"), { target: { value: "Mongo" } });
    click(screen.getByRole("button", { name: "Send" }));
    expect(panel().querySelector(".qstep")?.textContent).toBe("2 of 2");
    expect(screen.queryByLabelText("Your answer")).toBeNull();
    click(options()[0] as Element);
    click(screen.getByRole("button", { name: "Done" }));
    await wait(5000);
    expect(client.sentOf("questionAnswer")[0].answers).toEqual([
      { chosen: [], text: "Mongo" },
      { chosen: [0], text: "" },
    ]);
  });

  test("Undo goes back to the first question with nothing chosen", () => {
    show(two());
    click(options()[0] as Element);
    click(options()[0] as Element);
    click(screen.getByRole("button", { name: "Done" }));
    click(screen.getByTestId("question-undo"));
    expect(panel().querySelector(".qstep")?.textContent).toBe("1 of 2");
    expect(options().every((o) => o.getAttribute("aria-pressed") === "false")).toBe(true);
  });
});

const confirm = (env: string) =>
  questionVm({
    from: "policy",
    env,
    detail: "terraform apply",
    items: [
      {
        prompt: "Run this?",
        header: "",
        options: [
          { label: "Allow", detail: "" },
          { label: "Deny", detail: "" },
        ],
        recommended: 0,
        multi: false,
      },
    ],
  });

describe("a confirmation from policy", () => {
  test("shows the command and recommends nothing", () => {
    show(confirm("dev"));
    expect(panel().querySelector(".qdetail")?.textContent).toBe("terraform apply");
    expect(panel().textContent).not.toContain("Recommended");
  });

  test("on production the passkey is asked before the answer is sent", async () => {
    const { client } = show(confirm("prod"));
    click(options()[0] as Element);
    await wait(5000);
    expect(stepUp).toHaveBeenCalledOnce();
    expect(client.sentOf("questionAnswer")).toHaveLength(1);
  });

  test("a refused passkey sends nothing, opens the question again and toasts why", async () => {
    vi.mocked(stepUp).mockRejectedValue(new Error("No passkey was used"));
    const { client } = show(confirm("prod"));
    click(options()[0] as Element);
    await wait(5000);
    expect(client.sent).toEqual([]);
    expect(panel().dataset.state).toBe("open");
    expect(screen.getByTestId("toast").textContent).toBe("No passkey was used");
  });

  test("off production no passkey is asked", async () => {
    const { client } = show(confirm("staging"));
    click(options()[0] as Element);
    await wait(5000);
    expect(stepUp).not.toHaveBeenCalled();
    expect(client.sentOf("questionAnswer")).toHaveLength(1);
  });

  test("an agent's question about production asks for no passkey", async () => {
    show(questionVm({ env: "prod" }));
    click(options()[0] as Element);
    await wait(5000);
    expect(stepUp).not.toHaveBeenCalled();
  });
});

describe("a question already settled", () => {
  test("an answered one shows the answer it got, locked, and where it was answered when elsewhere", () => {
    show(
      questionVm({ state: "answered", answers: [{ chosen: [1], text: "" }], answeredFrom: "inbox" }),
      "chat",
    );
    expect(panel().dataset.state).toBe("answered");
    expect(options().map((o) => [o.disabled, o.getAttribute("aria-pressed")])).toEqual([
      [true, "false"],
      [true, "true"],
    ]);
    expect(screen.getByTestId("question-answered").textContent).toContain("Answered in the inbox");
    expect(screen.queryByTestId("question-undo")).toBeNull();
    expect(panel().textContent).not.toContain("Recommended");
  });

  test("answered in this same place says only Answered", () => {
    show(
      questionVm({ state: "answered", answers: [{ chosen: [0], text: "" }], answeredFrom: "chat" }),
      "chat",
    );
    expect(screen.getByTestId("question-answered").textContent.trim()).toBe("Answered");
  });

  test("several answered questions fold into the summary, with text answers and unknown options handled", () => {
    show(two({ state: "answered", answers: [{ chosen: [9], text: "Mongo" }] }));
    expect(screen.getAllByTestId("question-summary").map((s) => s.textContent)).toEqual([
      "DatabaseMongo",
      "Which regions?",
    ]);
  });

  test("a closed one says Closed and cannot be answered", async () => {
    const { client } = show(questionVm({ state: "closed" }));
    expect(panel().dataset.state).toBe("closed");
    expect(panel().querySelector(".qlast")?.textContent).toBe("Closed");
    expect(options().every((o) => o.disabled)).toBe(true);
    expect(screen.queryByTestId("question-own-words")).toBeNull();
    await wait(10000);
    expect(client.sent).toEqual([]);
  });

  test("one deleted in the Inbox says so in the chat", () => {
    show(questionVm({ state: "closed", answeredFrom: "inbox" }));
    expect(panel().querySelector(".qlast")?.textContent).toBe("Deleted in the Inbox");
  });

  test("an answer arriving from elsewhere while yours is held wins: yours is never sent", async () => {
    const { client, again } = show(questionVm());
    click(options()[0] as Element);
    again(questionVm({ state: "answered", answers: [{ chosen: [1], text: "" }], answeredFrom: "inbox" }));
    await wait(10000);
    expect(client.sent).toEqual([]);
    expect(options().map((o) => o.getAttribute("aria-pressed"))).toEqual(["false", "true"]);
    expect(screen.queryByTestId("question-undo")).toBeNull();
  });

  test("a question with no items shows only its state", () => {
    show(questionVm({ items: [] }));
    expect(screen.queryAllByTestId("question-option")).toEqual([]);
    expect(screen.getByTestId("question-own-words")).toBeTruthy();
  });
});
