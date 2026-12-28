import { cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";
import type { Post } from "../components/upload/outbox.ts";
import { FakeClient } from "../test/fakeClient.ts";
import { inThread, showFeed as show } from "../test/feed.tsx";
import { agentItem, item, messageItem, outputVm, toolItem, youItem } from "../test/feedItems.ts";
import { approvalVm, artifactVm, pullVm, questionVm, stepRow, stepsView, threadVm } from "../test/vm.ts";

const ids = (id: string) => screen.queryAllByTestId(id);
const words = (id: string) => ids(id).map((e) => e.textContent);
const post = (thread: string, text: string) =>
  messageItem({ author: "thread", thread, threadTitle: thread === "t7" ? "Fix currency" : "", text });
const started = (id: string, title: string, over = {}) => ({
  ...item("thread", { thread: threadVm({ id, title, ...over }) }),
  id: `card:${id}`,
});
const sends = (over: Partial<Post> = {}): Post => ({
  id: "m-1",
  project: "p1",
  text: "and now?",
  files: [],
  replyTo: "",
  after: "",
  atMs: 9 * 3_600_000,
  state: "sending",
  why: "",
  accepted: "",
  ...over,
});

describe("messages", () => {
  test("yours stands as you wrote it, the coordinator's is Markdown and carries no name", () => {
    show([messageItem({ author: "human", text: "do **it**" }), messageItem({ text: "on **it**" })]);
    expect(words("you-message")).toEqual(["do **it**"]);
    const said = screen.getByTestId("coordinator-message");
    expect(said.querySelector("strong")?.textContent).toBe("it");
    expect(said.textContent).toBe("on it");
  });

  test("a message from someone else says who it is from, over their words", () => {
    show([messageItem({ author: "peer", authorName: "Sam", text: "hello" })]);
    expect([words("from-line"), words("coordinator-message")]).toEqual([["From Sam"], ["hello"]]);
  });

  test("a thread's name stands over its words once in a row, as it is called now, and opens it", async () => {
    show([post("t7", "It **broke**"), post("t7", "Again"), post("t8", "Me too")], {
      threads: [threadVm({ id: "t7", title: "Fix the currency" })],
    });
    expect(words("thread-post")).toEqual(["It broke", "Again", "Me too"]);
    expect(words("connector")).toEqual(["Fix the currency", "Thread"]);
    await userEvent.click(ids("connector")[0] as HTMLElement);
    expect(location.pathname).toBe("/t/t7");
    expect(ids("connector").map((e) => e.classList.contains("on"))).toEqual([true, false]);
  });

  test("one on its way after a pause comes with its time, in the order it will have", () => {
    show([messageItem({ tsMs: 3_600_000, text: "Done." })], { posts: [sends()] });
    const rows = [...document.querySelectorAll("[data-testid=feed-time], [data-testid=pending-message]")];
    expect(rows.map((r) => r.getAttribute("data-testid"))).toEqual([
      "feed-time",
      "feed-time",
      "pending-message",
    ]);
  });

  test.each([
    ["open", "sending", false],
    ["open", "waits", false],
    ["offline", "waits", true],
    ["connecting", "sending", true],
    ["offline", "failed", false],
  ] as const)(
    "one on its way while the connection is %s and it %s: dimmed is %s",
    (connection, state, dimmed) => {
      const client = new FakeClient();
      client.setConnection(connection);
      show([], { client, posts: [sends({ state })] });
      expect(screen.getByTestId("you-message").classList.contains("wait")).toBe(dimmed);
    },
  );

  test("a message without words shows only what it made", () => {
    show([messageItem({ outputs: [outputVm()] })]);
    expect(ids("coordinator-message")).toEqual([]);
    expect(words("output-chip")).toEqual(["report.pdfexample.com"]);
    expect(ids("coordinator-message")).toEqual([]);
  });

  test("your message in a thread shows the lines it is about", () => {
    const quote = { path: "src/app/main.ts", startLine: 3, endLine: 9, side: "new" };
    show([youItem({ text: "why?", quote })], inThread());
    expect(screen.getByTestId("quote-chip").textContent).toContain("main.ts");
    expect(words("you-message")).toEqual(["why?"]);
  });

  test("the coordinator's note to a thread is a brief of its own, not a message of yours", () => {
    show([youItem({ author: "coordinator", text: "**Rebase** on main\n\nThen run the tests." })], inThread());
    const note = screen.getByTestId("coordinator-note");
    expect(note.querySelector("strong")?.textContent).toBe("Rebase");
    expect(note.textContent).toContain("Then run the tests.");
    expect(ids("note-more")).toEqual([]);
    expect(ids("you-message")).toEqual([]);
  });
});

describe("steps", () => {
  test("a thread says how many steps it ran, and words between them start another line", () => {
    show(
      [
        toolItem({ category: "read", title: "Read a.ts" }),
        toolItem({ category: "read", title: "Read b.ts" }),
        agentItem("words"),
        toolItem({ native: "Bash", title: "Run the tests", exitCode: 1 }),
      ],
      inThread(),
    );
    expect(words("calls-line")).toEqual(["Ran 2 steps", "Ran the tests, failed"]);
  });

  test("the chat says what the coordinator did in words, without the steps it draws itself", () => {
    show([
      toolItem({ category: "read", title: "Read a.ts" }),
      toolItem({ category: "read", title: "Read b.ts" }),
      toolItem({ native: "Bash", title: "Run the tests" }),
      toolItem({ native: "mcp__coordinator__start_thread", title: "Start a thread" }),
    ]);
    expect(words("calls-line")).toEqual(["Read 2 files, ran 1 command"]);
  });

  test("the last line opens the steps in hand", async () => {
    const running = toolItem({ native: "Bash", title: "Run the tests", status: "in_progress" });
    show([toolItem({ category: "read", title: "Read a.ts" }), running], {
      ...inThread(),
      live: { inTurn: true, blocked: false },
      now: { mood: "work", item: "laptop", words: "Running the tests", lingers: 0 },
    });
    const line = screen.getByTestId("presence");
    expect(line.getAttribute("aria-expanded")).toBe("false");
    await userEvent.click(line);
    expect(line.getAttribute("aria-expanded")).toBe("true");
    expect(ids("call-row").map((r) => r.querySelector(".one")?.textContent)).toEqual([
      "Read a.ts",
      "Running the tests",
    ]);
  });

  test("what you opened is open when you come back, what you closed is not, and each thread has its own", async () => {
    const all = [
      toolItem({ category: "read", title: "Read a.ts" }),
      toolItem({ category: "read", title: "Read b.ts" }),
      toolItem({ native: "Bash", title: "Run the tests" }),
    ];
    const comesBack = (to = "thread:t1") => {
      cleanup();
      show(all, { stream: to });
    };
    const shown = (id: string) => ids(id).map((e) => e.getAttribute("aria-expanded") === "true");
    comesBack();
    await userEvent.click(screen.getByTestId("calls-line"));
    await userEvent.click(screen.getByTestId("call-group"));
    await userEvent.click(ids("call-row")[1] as HTMLElement);
    comesBack();
    expect([shown("calls-line"), shown("call-group"), shown("call-row")]).toEqual([
      [true],
      [true],
      [false, true, false],
    ]);
    comesBack("thread:t2");
    expect(shown("calls-line")).toEqual([false]);
    comesBack();
    await userEvent.click(screen.getByTestId("call-group"));
    comesBack();
    expect([shown("calls-line"), shown("call-group"), shown("call-row")]).toEqual([[true], [false], [false]]);
  });

  test("a computer step shows the screen as it was, with why it was done; a lost picture leaves", async () => {
    const client = new FakeClient();
    client.steps.set("t1", stepsView({ rows: [stepRow({ index: 3, call: "c1", why: "Focus the field" })] }));
    const click = toolItem({
      id: "c1",
      native: "mcp__agent__computer_click",
      category: "computer",
      title: "Click Save",
    });
    show([click], inThread({ client }));
    await userEvent.click(screen.getByTestId("calls-line"));
    const picture = screen.getByTestId("step-picture");
    expect(picture.getAttribute("src")).toBe("/v1/threads/t1/steps/3");
    expect(screen.getByTestId("call-page").textContent).toBe("Focus the field");
    picture.dispatchEvent(new Event("error"));
    await waitFor(() => expect(ids("step-picture")).toEqual([]));
  });

  test("a step's page has its command, what it printed and the hosts it reached; a long print opens whole", async () => {
    const lines = Array.from({ length: 40 }, (_, i) => `line ${i + 1}`);
    const run = toolItem({
      native: "Bash",
      category: "execute",
      title: "Install it",
      input: '{"command":"pnpm i"}',
      output: lines.join("\n"),
    });
    const host = {
      ...item("quiet", { text: "Reached registry.npmjs.org" }),
      id: "host:t1:registry.npmjs.org",
    };
    show([run, host], inThread());
    await userEvent.click(screen.getByTestId("calls-line"));
    expect(screen.getByTestId("call-command").textContent).toContain("pnpm i");
    expect(words("call-host")).toEqual(["Reached registry.npmjs.org"]);
    const printed = screen.getByTestId("call-output");
    expect(printed.textContent).not.toContain("line 1line 2");
    expect(printed.textContent).toContain("line 40");
    await userEvent.click(screen.getByTestId("call-all"));
    expect(printed.querySelectorAll(".ol")).toHaveLength(40);
  });

  test("a read's page keeps the numbers of the lines it read", async () => {
    const read = toolItem({
      category: "read",
      title: "Read orders.ts",
      input: '{"file_path":"src/api/orders.ts"}',
      output: "    28→const ORDERS = 1\n    29→\n    30→export {}",
    });
    show([read], inThread());
    await userEvent.click(screen.getByTestId("calls-line"));
    const page = screen.getByTestId("call-file").textContent;
    expect(page).toContain("src/api/orders.ts");
    expect(page).toMatch(/28.*const ORDERS = 1.*29.*30.*export \{\}/);
  });
});

describe("threads in the chat", () => {
  const failing = { state: "failed", reason: "The disk is full", latest: "Ran the tests" } as const;
  test("each is its name under the words that started it, with nothing of how it does, and opens", async () => {
    show([
      messageItem({ text: "I'll find out who." }),
      started("t1", "Asker"),
      started("t2", "Other", failing),
      item("question", { question: questionVm({ thread: "t1", threadTitle: "Asker" }) }),
    ]);
    expect(words("thread-chip")).toEqual(["Asker", "Other"]);
    expect(ids("question")).toEqual([]);
    const row = screen.getByTestId("coordinator-message").closest(".row, .turn")?.parentElement;
    expect(row?.textContent).toBe("I'll find out who.AskerOther");
    await userEvent.click(ids("thread-chip")[1] as HTMLElement);
    expect(location.pathname).toBe("/t/t2");
  });

  test("that one failed is not said in the chat, with what it made neither", () => {
    const outputs = [outputVm()];
    show([
      messageItem({ text: "On it." }),
      item("finished", { summary: "exit status 1", failed: true, outputs }),
    ]);
    expect([ids("finished"), ids("output-chip")]).toEqual([[], []]);
    cleanup();
    show([item("finished", { summary: "exit status 1", failed: true, outputs })], inThread());
    expect(screen.getByTestId("finished").textContent).toContain("exit status 1");
  });

  test("what the coordinator told one opens in place, and stays open when more words come", async () => {
    const told = item("relay", { thread: "t2", threadTitle: "Fix currency", text: "Use the **EU** rates." });
    const client = show([told]);
    await userEvent.click(screen.getByTestId("relay-sent"));
    cleanup();
    show([told, messageItem({ text: "I passed that on." })], { client });
    const line = screen.getByTestId("relay-sent");
    expect([line.textContent, line.getAttribute("aria-expanded")]).toEqual(["Told Fix currency", "true"]);
  });
});

describe("what waits for you", () => {
  test("a pending approval is one line that opens it in the Inbox", async () => {
    show([
      item("approval", { approval: approvalVm({ id: "a 1" }) }),
      item("approval", { approval: approvalVm({ id: "a2", action: "peer_message" }) }),
    ]);
    expect(words("waits-in-inbox")).toEqual(["Needs you, in the Inbox", "A message needs you, in the Inbox"]);
    await userEvent.click(ids("waits-in-inbox")[0] as HTMLElement);
    expect(location.pathname).toBe("/inbox/a%201");
  });

  test("a decision is answered here, and a refused answer is said", async () => {
    const d = item("decision", { question: "Ship it?", options: ["Yes", "No"], recommended: 0, chosen: -1 });
    const client = show([d]);
    expect(screen.getByRole("button", { name: "Yes" }).className).toContain("main");
    await userEvent.click(screen.getByRole("button", { name: "No" }));
    expect(client.sentOf("decisionAnswer")).toEqual([{ stream: "chat:p1", id: d.id, chosen: 1 }]);
    client.fail("decisionAnswer", "gone", "Already answered");
    await userEvent.click(screen.getByRole("button", { name: "Yes" }));
    await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("Already answered"));
  });

  test("an answered decision is the question and your answer, with nothing to press", () => {
    show([item("decision", { question: "Ship it?", options: ["Yes", "No"], recommended: 0, chosen: 1 })]);
    expect(screen.getByTestId("decision").textContent).toBe("Ship it?No");
    expect(within(screen.getByTestId("decision")).queryByRole("button")).toBeNull();
  });
});

describe("what was made", () => {
  test("a link opens in a new tab, a schedule's run and a file inside the app, one with no address is no link", async () => {
    show([
      item("output", { output: outputVm() }),
      item("output", { output: outputVm({ id: "o2", name: "Nightly", url: "schedule:s1:r:2" }) }),
      item("output", { output: outputVm({ id: "o3", name: "notes", url: "" }) }),
      item("output", { output: outputVm({ id: "o4", name: "plan.md", url: "project:outputs/plan.md" }) }),
    ]);
    const [link, run, plain, file] = ids("output-chip");
    expect([link?.getAttribute("href"), link?.getAttribute("target")]).toEqual([
      "https://example.com/report.pdf",
      "_blank",
    ]);
    expect(run?.getAttribute("target")).toBeNull();
    expect(plain?.tagName).toBe("DIV");
    await userEvent.click(run as HTMLElement);
    expect(location.pathname).toBe("/p/p1/schedules/s1/runs/r:2");
    expect(file?.textContent).toBe("plan.mdDocument");
    await userEvent.click(file as HTMLElement);
    expect(location.pathname).toBe("/p/p1/file/outputs%2Fplan.md");
  });

  test("a pull request the project knows is its own row, whatever case the host was written in", async () => {
    const pulls = [pullVm({ thread: "" })];
    show([item("output", { output: outputVm({ kind: "pr", url: "https://GitHub.com/Acme/Site/pull/7" }) })], {
      pulls,
    });
    expect(ids("output-chip")).toEqual([]);
    await userEvent.click(screen.getByTestId("pull-row"));
    expect(location.pathname).toBe("/p/p1/pr/acme/site/7");
  });

  test("an artifact stands where it was reported, at the version it names, and opens", async () => {
    const ref = { name: "q4-plan", version: 2, title: "Q4 plan", kind: "doc" };
    show([messageItem({ text: "Here it is", artifacts: [ref] })]);
    const card = screen.getByTestId("artifact-card");
    expect(card.textContent).toContain("Q4 plan");
    await userEvent.click(card);
    expect(location.pathname).toBe("/p/p1/artifacts/q4-plan");
  });

  test("a finished thread's words are the thread's own in the chat", () => {
    show([item("finished", { summary: "All **good**", failed: false, outputs: [] })]);
    expect(screen.getByTestId("finished").querySelector("strong")?.textContent).toBe("good");
  });
});

describe("a thread's changes", () => {
  const t = threadVm({ id: "t1", changes: { files: 2, additions: 5, deletions: 1, asOfMs: 0 } });

  test("stand at its end until a pull request takes their place", async () => {
    show([youItem({ text: "go" })], inThread({ thread: t }));
    await userEvent.click(screen.getByTestId("changes-chip"));
    expect(location.pathname).toBe("/t/t1/changes");
  });

  test("only its own pull request shows, and the chat shows neither", () => {
    const pulls = [pullVm({ thread: "t1" }), pullVm({ number: 8, thread: "t2" })];
    show([youItem({ text: "go" })], inThread({ thread: t, pulls }));
    expect(ids("pull-row")).toHaveLength(1);
    expect(ids("changes-chip")).toEqual([]);
    show([agentItem("x")], { pulls });
    expect(ids("git-row")).toHaveLength(1);
  });

  test("an artifact it published shows in the thread", () => {
    show([item("artifact", { artifact: artifactVm({ version: 3 }) })], inThread());
    expect(screen.getByTestId("artifact-card").textContent).toContain("Q4 plan");
  });
});
