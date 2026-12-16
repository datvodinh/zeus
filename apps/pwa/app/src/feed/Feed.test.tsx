import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ComponentProps } from "react";
import { describe, expect, test } from "vitest";
import { useToast } from "../lib/toast.ts";
import { FakeClient } from "../test/fakeClient.ts";
import { agentItem, item, messageItem, outputVm, relayItem, toolItem, youItem } from "../test/feedItems.ts";
import { wrapper } from "../test/render.tsx";
import { approvalVm, artifactVm, pullVm, questionVm, threadVm } from "../test/vm.ts";
import { Feed } from "./Feed.tsx";

type Props = ComponentProps<typeof Feed>;

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(items: Props["items"], over: Partial<Props> = {}, client = new FakeClient()) {
  const { Wrap } = wrapper({ client });
  render(
    <>
      <Feed items={items} stream="chat:p1" project="p1" {...over} />
      <Toasts />
    </>,
    { wrapper: Wrap },
  );
  return client;
}
const inThread = (over: Partial<Props> = {}): Partial<Props> => ({ stream: "thread:t1", ...over });

describe("messages", () => {
  test("your message is your bubble; the coordinator's is Markdown in its gray bubble, without a header", () => {
    show([messageItem({ author: "human", text: "do **it**" }), messageItem({ text: "on **it**" })]);
    expect(screen.getByTestId("you-message").textContent).toBe("do **it**");
    const post = screen.getByTestId("coordinator-message");
    expect(post.querySelector(".cbub strong")?.textContent).toBe("it");
    expect(post.querySelector(".who")).toBeNull();
  });

  test("only messages are bubbles: a thread's post and an agent's own writing stay flat on the page", () => {
    show([messageItem({ author: "thread", thread: "t2", threadTitle: "Fix currency", text: "done" })]);
    expect(screen.getByTestId("thread-post").querySelector(".cbub")).toBeNull();
    show([agentItem("my notes")], inThread());
    expect(screen.getByTestId("agent-text").classList.contains("cbub")).toBe(false);
  });

  test("a peer's message says who it is from", () => {
    show([messageItem({ author: "peer", authorName: "Sam", text: "hello" })]);
    expect(screen.getByTestId("coordinator-message").querySelector(".who")?.textContent).toContain(
      "from Sam (peer)",
    );
  });

  test("a thread's post in the chat hangs under a connector to that thread", async () => {
    show([messageItem({ author: "thread", thread: "t7", threadTitle: "Fix currency", text: "done" })]);
    const post = screen.getByTestId("thread-post");
    const line = within(post).getByTestId("connector");
    expect(line.querySelector("b")?.textContent).toBe("Fix currency");
    await userEvent.click(line);
    expect(location.pathname).toBe("/t/t7");
  });

  test("a second post right after one from the same thread has no connector; another thread's has", () => {
    show([
      messageItem({ author: "thread", thread: "t7", text: "one" }),
      messageItem({ author: "thread", thread: "t7", text: "two" }),
      messageItem({ author: "thread", thread: "t8", text: "three" }),
    ]);
    const posts = screen.getAllByTestId("thread-post");
    expect(posts.map((p) => within(p).queryAllByTestId("connector").length)).toEqual([1, 0, 1]);
    expect(
      within(posts[0] as HTMLElement)
        .getByTestId("connector")
        .querySelector("b")?.textContent,
    ).toBe("Thread");
  });

  test("inside the thread its own posts have no connector", () => {
    show([messageItem({ author: "thread", thread: "t1", text: "one" })], inThread());
    expect(screen.queryByTestId("connector")).toBeNull();
  });

  test("a message without words shows only its outputs", () => {
    show([messageItem({ outputs: [outputVm()] })]);
    expect(screen.getByTestId("coordinator-message").querySelector(".ctext")).toBeNull();
    expect(screen.getByTestId("output-chip").textContent).toBe("report.pdf");
  });

  test("your message in a thread shows the lines it is about", () => {
    const quote = { path: "src/app/main.ts", startLine: 3, endLine: 9, side: "new" };
    show([youItem({ text: "why?", quote })], inThread());
    expect(screen.getByTestId("quote-chip").textContent).toBe("main.ts3–9");
    expect(screen.getByTestId("you-message").textContent).toBe("why?");
  });

  test("your message without lines has no quote chip", () => {
    show([youItem({ text: "hello" })], inThread());
    expect(screen.queryByTestId("quote-chip")).toBeNull();
  });

  test("the coordinator's note to a thread is a gray bubble labelled Coordinator, whole and never folded", () => {
    show([youItem({ author: "coordinator", text: "**Rebase** on main\n\nThen run the tests." })], inThread());
    const note = screen.getByTestId("coordinator-note");
    expect(note.classList.contains("cbub")).toBe(true);
    expect(note.querySelector(".cbub-label")?.textContent).toBe("Coordinator");
    expect(note.querySelector("strong")?.textContent).toBe("Rebase");
    expect(note.textContent).toContain("Then run the tests.");
    expect(note.querySelector("details")).toBeNull();
    expect(screen.queryByTestId("you-message")).toBeNull();
  });

  test("a relay the sender wrote is a sent relay to its thread", () => {
    show([relayItem({ thread: "t2", threadTitle: "Fix currency", text: "please rebase" })]);
    expect(screen.getByTestId("relay-sent").querySelector("summary")?.textContent).toContain(
      "Sent to Fix currency",
    );
  });

  test("agent text is Markdown; thoughts are never shown", () => {
    show([agentItem("# Plan"), item("thought", { text: "secret reasoning" })], inThread());
    expect(within(screen.getByTestId("agent-text")).getByRole("heading", { name: "Plan" })).toBeTruthy();
    expect(screen.getByTestId("feed").textContent).not.toContain("secret reasoning");
  });

  test("a quiet line shows its text", () => {
    show([item("quiet", { text: "Moved to Staging" })]);
    expect(screen.getByTestId("quiet-line").textContent).toBe("Moved to Staging");
  });
});

const lines = () => screen.getAllByTestId("calls-line").map((l) => l.querySelector(".w")?.textContent);

describe("calls", () => {
  test("in a thread, calls in a row are one line and words between them start another", () => {
    show(
      [
        toolItem({ category: "read", title: "Read a.ts" }),
        toolItem({ category: "read", title: "Read b.ts" }),
        agentItem("words"),
        toolItem({ native: "Bash", title: "Run the tests" }),
      ],
      inThread(),
    );
    expect(lines()).toEqual(["Read 2 files", "Ran the tests"]);
  });

  test("the agent's bookkeeping calls are hidden and do not split a line", () => {
    show(
      [
        toolItem({ category: "read", title: "Read a.ts" }),
        toolItem({ native: "mcp__agent__checklist", title: "Checklist" }),
        toolItem({ category: "edit", title: "Edit a.ts" }),
      ],
      inThread(),
    );
    expect(lines()).toEqual(["Read 1 file, edited 1 file"]);
  });

  test("a thought and a host a call reached fold into the line: neither is a row of its own", () => {
    show(
      [
        item("thought", { text: "where to start" }),
        toolItem({ native: "Bash", title: "Install it" }),
        { ...item("quiet", { text: "Reached registry.npmjs.org" }), id: "host:t1:registry.npmjs.org" },
        agentItem("done"),
      ],
      inThread(),
    );
    expect(lines()).toEqual(["Installed it"]);
    expect(screen.queryByTestId("quiet")).toBeNull();
  });

  test("a running call names itself with the dots while the thread works; failures are counted in red", () => {
    const t = threadVm({ id: "t1", state: "working", active: true });
    show(
      [
        toolItem({ native: "Bash", title: "Run the tests", exitCode: 1 }),
        toolItem({ native: "Bash", title: "Run them again", status: "in_progress" }),
      ],
      inThread({ thread: t }),
    );
    const line = screen.getByTestId("calls-line");
    expect(line.querySelector(".w")?.textContent).toBe("Running them again");
    expect(line.querySelector(".fl")?.textContent).toContain("1 failed");
    expect(within(line).getByRole("img", { name: "Working" })).toBeTruthy();
  });

  test("the project chat shows no calls", () => {
    show([toolItem({ title: "A" })]);
    expect(screen.queryByTestId("calls-line")).toBeNull();
  });
});

describe("threads in the chat", () => {
  test("a thread the coordinator started is one line", () => {
    show([item("thread", { thread: threadVm({ id: "t5", title: "Fix currency" }) })]);
    expect(screen.getByTestId("thread-chip").querySelector("span")?.textContent).toBe("working");
  });

  test("a thread waiting on a sign-in offers to open it in the Inbox", async () => {
    show([item("thread", { thread: threadVm({ state: "needs_you", signIn: "login 1" }) })]);
    await userEvent.click(screen.getByTestId("open-sign-in"));
    expect(location.pathname).toBe("/inbox/login%201");
  });

  test("a thread that needs you for another reason has no sign-in button", () => {
    show([item("thread", { thread: threadVm({ state: "needs_you" }) })]);
    expect(screen.queryByTestId("open-sign-in")).toBeNull();
  });

  test("a thread whose open question is in the feed gets no second line", () => {
    show([
      item("thread", { thread: threadVm({ id: "t1", title: "Asker" }) }),
      item("thread", { thread: threadVm({ id: "t2", title: "Other" }) }),
      item("question", { question: questionVm({ thread: "t1", threadTitle: "Asker" }) }),
    ]);
    const chips = screen.getAllByTestId("thread-chip");
    expect(chips.map((c) => c.querySelector("b")?.textContent)).toEqual(["Other", "Asker asks"]);
  });

  test("thread items are not drawn inside a thread", () => {
    show([item("thread", { thread: threadVm() })], inThread());
    expect(screen.queryByTestId("thread-chip")).toBeNull();
  });
});

describe("questions and approvals", () => {
  test("an open question from a thread sits under an asking connector with its age", () => {
    show([item("question", { question: questionVm() })]);
    expect(screen.getByRole("button", { name: "Fix the login page, needs you" })).toBeTruthy();
    expect(screen.getByTestId("question").dataset.state).toBe("open");
  });

  test("an open question with several items says how many", () => {
    const q = questionVm();
    show([item("question", { question: { ...q, items: [...q.items, ...q.items] } })]);
    expect(screen.getByTestId("thread-chip").querySelector("span")?.textContent).toBe("2 questions");
  });

  test("the coordinator's own question, and any question inside its thread, has no connector", () => {
    show([item("question", { question: questionVm({ from: "coordinator" }) })]);
    expect(screen.queryByTestId("thread-chip")).toBeNull();
  });

  test("a question inside its thread has no connector", () => {
    show([item("question", { question: questionVm() })], inThread());
    expect(screen.queryByTestId("thread-chip")).toBeNull();
    expect(screen.getByTestId("question")).toBeTruthy();
  });

  test("a pending approval only points at the Inbox; a decided one shows nothing", () => {
    show([
      item("approval", { approval: approvalVm() }),
      item("approval", { approval: approvalVm({ action: "peer_message" }) }),
      item("approval", { approval: approvalVm({ status: "approved" }) }),
    ]);
    expect(screen.getAllByTestId("quiet-line").map((l) => l.textContent)).toEqual([
      "Waiting in the Inbox",
      "A message waits for you in the Inbox",
    ]);
  });

  test("choosing a decision sends its index for this stream", async () => {
    const d = item("decision", { question: "Ship it?", options: ["Yes", "No"], recommended: 0, chosen: -1 });
    const client = show([d]);
    expect(screen.getByRole("button", { name: "Yes" }).className).toContain("pri");
    await userEvent.click(screen.getByRole("button", { name: "No" }));
    expect(client.sentOf("decisionAnswer")).toEqual([{ stream: "chat:p1", id: d.id, chosen: 1 }]);
  });

  test("an answered decision is locked on what was chosen", () => {
    show([item("decision", { question: "Ship it?", options: ["Yes", "No"], recommended: 0, chosen: 1 })]);
    const yes = screen.getByRole<HTMLButtonElement>("button", { name: "Yes" });
    const no = screen.getByRole<HTMLButtonElement>("button", { name: "No" });
    expect([yes.disabled, no.disabled]).toEqual([true, true]);
    expect(no.className).toContain("pri");
    expect(yes.className).not.toContain("pri");
  });

  test("a refused decision answer is toasted", async () => {
    const client = new FakeClient().fail("decisionAnswer", "gone", "Already answered");
    show([item("decision", { question: "Q", options: ["Yes"], recommended: -1, chosen: -1 })], {}, client);
    await userEvent.click(screen.getByRole("button", { name: "Yes" }));
    await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Already answered"));
  });
});

describe("endings", () => {
  test("a finished thread's summary shows in the chat, and in the thread only when it failed", () => {
    const done = item("finished", { summary: "All **good**", failed: false, outputs: [] });
    show([done]);
    expect(screen.getByTestId("finished").querySelector("strong")?.textContent).toBe("good");
  });

  test("inside the thread a clean finish shows no summary and a failed one does", () => {
    show(
      [
        item("finished", { summary: "clean", failed: false, outputs: [] }),
        item("finished", { summary: "broke", failed: true, outputs: [] }),
      ],
      inThread(),
    );
    expect(screen.getAllByTestId("finished").map((f) => f.textContent)).toEqual(["", "broke"]);
  });

  test.each([
    ["completed", 0],
    ["end_turn", 0],
    ["", 0],
    ["max_tokens", 1],
    ["cancelled", 1],
  ])("a turn that ended with %j shows %d quiet lines", (reason, n) => {
    show([item("turnEnd", { reason })], inThread());
    expect(screen.queryAllByTestId("quiet-line")).toHaveLength(n);
  });
});

describe("outputs", () => {
  test("a file opens in a new tab; a schedule run goes to its page inside the app", async () => {
    show([
      item("output", { output: outputVm() }),
      item("output", { output: outputVm({ id: "o2", name: "Nightly", url: "schedule:s1:r:2" }) }),
    ]);
    const [file, run] = screen.getAllByTestId("output-chip");
    expect(file?.getAttribute("href")).toBe("https://example.com/report.pdf");
    expect(file?.getAttribute("target")).toBe("_blank");
    expect(run?.getAttribute("href")).toBe("/p/p1/schedules/s1/runs/r:2");
    expect(run?.getAttribute("target")).toBeNull();
    await userEvent.click(run as HTMLElement);
    expect(location.pathname).toBe("/p/p1/schedules/s1/runs/r:2");
  });

  test("an output without an address is a plain chip, not a link", () => {
    show([item("output", { output: outputVm({ url: "" }) })]);
    expect(screen.getByTestId("output-chip").tagName).toBe("SPAN");
  });

  test("a pull request output the project knows is its pull chip, matched by address whatever the host's case", () => {
    const pulls = [pullVm({ thread: "" })];
    show([item("output", { output: outputVm({ kind: "pr", url: "https://GitHub.com/Acme/Site/pull/7" }) })], {
      pulls,
    });
    expect(screen.getByRole("button", { name: "Pull request 7, open" })).toBeTruthy();
    expect(screen.queryByTestId("output-chip")).toBeNull();
  });

  test("a pull request output the project does not know stays a link", () => {
    show([
      item("output", {
        output: outputVm({ kind: "pr", name: "PR 9", url: "https://github.com/acme/site/pull/9" }),
      }),
    ]);
    expect(screen.getByTestId("output-chip").textContent).toBe("PR 9");
  });
});

describe("artifacts", () => {
  const ref = { name: "q4-plan", version: 2, title: "Q4 plan", kind: "doc" };

  test("the coordinator's message carries a card for each artifact it reports, at the version it names", async () => {
    show([messageItem({ text: "Here it is", artifacts: [ref] })]);
    const card = within(screen.getByTestId("coordinator-message")).getByTestId("artifact-card");
    expect(card.textContent).toBe("Q4 planDoc · v2");
    await userEvent.click(card);
    expect(location.pathname).toBe("/p/p1/artifacts/q4-plan");
  });

  test("a thread's page shows a card where it published, and the chat never draws that mark", () => {
    const published = item("artifact", { artifact: artifactVm({ version: 3 }) });
    show([published]);
    expect(screen.queryByTestId("artifact-card")).toBeNull();
    show([published], inThread());
    expect(screen.getByTestId("artifact-card").textContent).toBe("Q4 planDoc · v3");
  });
});

describe("the thread's git row", () => {
  const t = threadVm({ id: "t1", changes: { files: 2, additions: 5, deletions: 1, asOfMs: 0 } });
  const pulls = [pullVm({ thread: "t1" }), pullVm({ number: 8, thread: "t2" })];

  test("sits under the last agent message with the thread's own pull requests and its changes", async () => {
    show([agentItem("first"), agentItem("last"), toolItem()], inThread({ thread: t, pulls }));
    const row = screen.getByTestId("git-row");
    expect(row.previousElementSibling?.textContent).toBe("last");
    expect(
      within(row)
        .getAllByTestId("pull-chip")
        .map((c) => c.textContent),
    ).toEqual(["#7"]);
    expect(within(row).getByTestId("changes-chip").textContent).toBe("2 files+5 −1");
    await userEvent.click(within(row).getByTestId("changes-chip"));
    expect(location.pathname).toBe("/t/t1/changes");
  });

  test("with no agent message yet it sits at the end", () => {
    show([youItem({ text: "go" })], inThread({ thread: t, pulls }));
    expect(screen.getByTestId("git-row")).toBeTruthy();
  });

  test("a thread with no pull request and no changes has no row", () => {
    show([agentItem("x")], inThread({ thread: threadVm({ id: "t1" }), pulls: [pullVm({ thread: "t2" })] }));
    expect(screen.queryByTestId("git-row")).toBeNull();
  });

  test("in its thread a pull request output is not repeated above the row", () => {
    const pr = outputVm({ kind: "pr", url: "https://github.com/acme/site/pull/7" });
    show([agentItem("x"), item("output", { output: pr })], inThread({ thread: t, pulls }));
    expect(screen.getAllByTestId("pull-chip")).toHaveLength(1);
  });

  test("the project chat has no git row", () => {
    show([agentItem("x")], { pulls });
    expect(screen.queryByTestId("git-row")).toBeNull();
  });
});

describe("presence at the end", () => {
  test("the chat shows the bubble while the coordinator works", () => {
    show([messageItem({ author: "human", text: "hi" })], { working: true });
    expect(screen.getByTestId("presence").dataset.mode).toBe("think");
  });

  test("a thread's bubble follows the thread, not the chat's working flag", () => {
    show([], inThread({ thread: threadVm({ state: "done" }), working: true }));
    expect(screen.queryByTestId("presence")).toBeNull();
  });

  test("an empty quiet feed is empty", () => {
    show([]);
    expect(screen.getByTestId("feed").children).toHaveLength(0);
    act(() => {});
  });
});
