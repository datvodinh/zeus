import type { AuthState, QuestionVm } from "@app/client";
import { stepUp } from "@app/client";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { fleetView, machineVm, questionVm } from "../../test/vm.ts";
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

const three = (thread: boolean) => [
  { label: "Allow Once", detail: thread ? "This thread only" : "The next thread only" },
  { label: "Always Allow", detail: "Every thread in Site" },
  { label: "Don't Allow", detail: "" },
];

function ask(names: string[], over: Partial<QuestionVm> = {}): QuestionVm {
  return questionVm({
    from: "policy",
    action: "machine",
    allowText: false,
    items: names.map((n) => ({
      prompt: `Use ${n} for this project?`,
      header: "",
      options: three(true),
      recommended: -1,
      multi: false,
    })),
    machines: names.map((n) => ({ id: `m-${n}`, name: n, os: "linux", usedBy: "" })),
    ...over,
  });
}

function person(passkeys: number): { auth: AuthState; refresh: () => Promise<void> } {
  const providers = { email: true, github: false, apple: false };
  return {
    auth: { setup: true, signedIn: true, name: "Dana", passkeys, providers },
    refresh: async () => {},
  };
}

function show(q: QuestionVm, passkeys = 0) {
  const client = new FakeClient();
  client.fleet = fleetView({ machines: [machineVm({ id: "m-box", name: "box", online: true })] });
  const { Wrap } = wrapper({ client });
  const signedIn = person(passkeys);
  render(
    <AuthContext.Provider value={signedIn}>
      <QuestionPanel q={q} from="inbox" />
    </AuthContext.Provider>,
    { wrapper: Wrap },
  );
  return client;
}

const panel = () => screen.getByTestId("question");
const options = () => screen.getAllByTestId<HTMLButtonElement>("question-option");
const click = (el: Element) => fireEvent.click(el);
const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

describe("a project asks to use a machine", () => {
  test("shows the machine with its system and whether it is online, three answers and no other way to answer", () => {
    show(ask(["box"]));
    expect(screen.getByTestId("question-machine").textContent).toBe("boxLinux · Online");
    expect(options().map((o) => o.querySelector("b")?.textContent)).toEqual([
      "Allow Once",
      "Always Allow",
      "Don't Allow",
    ]);
    expect(panel().querySelector(".qrec")).toBeNull();
    expect(screen.queryByTestId("question-own-words")).toBeNull();
  });

  test("Allow Once folds to the machine and what you said, and is sent with no passkey", async () => {
    const client = show(ask(["box"]), 1);
    click(options()[0] as Element);
    expect(panel().dataset.state).toBe("held");
    expect(screen.getByTestId("question-summary").textContent).toBe("box · LinuxAllowed once");
    await wait(5000);
    expect(stepUp).not.toHaveBeenCalled();
    expect(client.sentOf("questionAnswer")[0].answers).toEqual([{ chosen: [0], text: "" }]);
  });

  test("Always Allow asks for your passkey before it folds", async () => {
    const client = show(ask(["box"]), 1);
    click(options()[1] as Element);
    expect(stepUp).toHaveBeenCalledOnce();
    await wait(0);
    expect(screen.getByTestId("question-answered").textContent).toBe("Always allowed");
    await wait(5000);
    expect(client.sentOf("questionAnswer")[0].answers).toEqual([{ chosen: [1], text: "" }]);
  });

  test("a passkey prompt you close leaves the question open and sends nothing", async () => {
    vi.mocked(stepUp).mockRejectedValue(new DOMException("closed", "NotAllowedError"));
    const client = show(ask(["box"]), 1);
    click(options()[1] as Element);
    await wait(10000);
    expect(panel().dataset.state).toBe("open");
    expect(options().every((o) => o.getAttribute("aria-pressed") === "false")).toBe(true);
    expect(client.sent).toEqual([]);
  });

  test("with no passkey Always Allow is sent as it is", async () => {
    const client = show(ask(["box"]));
    click(options()[1] as Element);
    await wait(5000);
    expect(stepUp).not.toHaveBeenCalled();
    expect(client.sentOf("questionAnswer")).toHaveLength(1);
  });

  test("several machines are answered one at a time and fold to one line each", async () => {
    const client = show(ask(["box", "mac"]));
    expect(panel().querySelector(".qstep")?.textContent).toBe("1 of 2");
    click(options()[0] as Element);
    expect(screen.getByTestId("question-machine").textContent).toBe("macLinux · Offline");
    click(options()[2] as Element);
    expect(screen.getAllByTestId("question-summary").map((s) => s.textContent)).toEqual([
      "box · LinuxAllowed once",
      "mac · LinuxNot allowed",
    ]);
    await wait(5000);
    expect(client.sentOf("questionAnswer")[0].answers).toEqual([
      { chosen: [0], text: "" },
      { chosen: [2], text: "" },
    ]);
  });
});

describe("an answered question", () => {
  test("is one line; a tap shows the options read only and another folds it again", () => {
    show(questionVm({ state: "answered", answers: [{ chosen: [1], text: "" }] }));
    expect(screen.queryAllByTestId("question-option")).toEqual([]);
    expect(screen.getByTestId("question-summary").textContent).toBe("DatabaseSQLite");
    click(screen.getByTestId("question-fold"));
    expect(options().map((o) => [o.disabled, o.getAttribute("aria-pressed")])).toEqual([
      [true, "false"],
      [true, "true"],
    ]);
    expect(panel().querySelector(".qrec")).toBeNull();
    click(screen.getByTestId("question-fold"));
    expect(screen.queryAllByTestId("question-option")).toEqual([]);
  });
});
