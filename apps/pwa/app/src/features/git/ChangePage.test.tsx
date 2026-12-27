import { CheckRunSchema } from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { clearLater } from "../../lib/later.ts";
import type { Reply } from "../../test/fakeClient.ts";
import { changedFile, gitClient, type Host, pullRequest } from "../../test/gitKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { pullVm, threadView, threadVm } from "../../test/vm.ts";
import { ChangePage } from "./ChangePage.tsx";
import type { Place } from "./places.ts";

const pullPlace: Place = {
  base: "/p/p1",
  stream: "chat:p1",
  target: { kind: "pull", project: "p1", repo: "acme/site", number: 7 },
};
const workPlace: Place = { base: "/t/t1", stream: "thread:t1", target: { kind: "work", thread: "t1" } };

function show(place: Place, host: Host = {}, { path, wide }: { path?: string; wide?: boolean } = {}) {
  const client = gitClient(host);
  client.threads.set("t1", threadView({ thread: threadVm({ state: "review_ready" }) }));
  renderScreen(<ChangePage place={place} path={path} />, { client, wide, place: wide ? "pane" : "main" });
  return client;
}

const scrolled = vi.fn();
const state = () => screen.getByTestId("change-state").textContent;
const title = () => screen.getByTestId("title").textContent;
const last = () => screen.getByTestId("files").nextElementSibling;
/** One of the three pages of files that a big pull request has. */
const pageOf = (n: number) => ({
  case: "changedFiles" as const,
  value: { files: [changedFile({ path: `src/${n}.ts` })], nextPage: n < 3 ? n + 1 : 0 },
});

beforeEach(() => {
  scrolled.mockClear();
  Element.prototype.scrollIntoView = scrolled;
});

afterEach(() => {
  clearLater();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe("a pull request", () => {
  test("its head says where it goes, how the checks stand and how much changed", async () => {
    const checks = [
      { name: "unit", state: "passed" },
      { name: "lint", state: "passed", detail: "2 warnings", url: "https://ci.example/1" },
    ].map((c) => create(CheckRunSchema, c));
    show(pullPlace, { checks });
    await waitFor(() => expect(state()).toBe("#7 into main. 2 checks passed. 2 files +10 −3"));
    expect(screen.queryByTestId("checks")).toBeNull();
    await userEvent.click(screen.getByTestId("checks-row"));
    expect(screen.getAllByTestId("check").map((c) => c.textContent)).toEqual([
      "unitPassed",
      "lint2 warnings",
    ]);
    await userEvent.click(screen.getByTestId("checks-row"));
    expect(screen.queryByTestId("checks")).toBeNull();
  });

  test("a failed check is open from the start; checks GitHub denies are not mentioned", async () => {
    const checks = [create(CheckRunSchema, { name: "unit", state: "failed" })];
    show(pullPlace, { pull: { checks: "failed" }, checks });
    expect((await screen.findByTestId("check")).textContent).toBe("unitFailed");
    show(pullPlace, { denied: true });
    await waitFor(() => expect(screen.getAllByTestId("change-state")).toHaveLength(2));
    await waitFor(() => expect(screen.getAllByTestId("checks-row")).toHaveLength(1));
  });

  test("Merge waits five seconds with Undo, sends the head it showed and asks GitHub again", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    const host: Host = {};
    const client = show(pullPlace, host);
    await user.click(await screen.findByRole("button", { name: "Merge" }));
    await user.click(screen.getByRole("button", { name: "Undo" }));
    await act(() => vi.advanceTimersByTimeAsync(6000));
    expect(client.sentOf("prMerge")).toEqual([]);
    client.on("prMerge", () => {
      host.pull = { state: "merged" };
      return undefined;
    });
    await user.click(screen.getByRole("button", { name: "Merge" }));
    await act(() => vi.advanceTimersByTimeAsync(5000));
    expect(client.sentOf("prMerge")).toEqual([
      { project: "p1", repo: "acme/site", number: 7, headSha: "abc1234" },
    ]);
    expect(client.sentOf("prGet")).toHaveLength(2);
    expect(state()).toContain("Merged just now");
    expect(screen.getByRole<HTMLButtonElement>("button", { name: "Merged" }).disabled).toBe(true);
    await act(() => vi.advanceTimersByTimeAsync(10_000));
    expect(screen.queryByTestId("merge")).toBeNull();
    expect(state()).not.toContain("just now");
  });
});

describe("a pull request's files", () => {
  test("what is wrong stands in their place, and Try Again asks for all of it anew", async () => {
    const client = gitClient()
      .fail("prGet", "unavailable", "github.com does not answer")
      .fail("prFiles", "unavailable", "github.com does not answer");
    renderScreen(<ChangePage place={pullPlace} />, { client });
    expect((await screen.findByTestId("change-failed")).textContent).toBe(
      "Couldn’t load the changesgithub.com does not answerTry Again",
    );
    expect(screen.queryByTestId("change-loading")).toBeNull();
    expect(title()).toBe("#7");
    const waiting: ((answer: Reply) => void)[] = [];
    client
      .on("prGet", () => ({ case: "pullRequest", value: pullRequest() }))
      .on("prFiles", () => new Promise<Reply>((done) => waiting.push(done)));
    await userEvent.click(screen.getByTestId("try-again"));
    expect(screen.queryByTestId("change-failed")).toBeNull();
    expect(screen.getByTestId("change-loading")).toBeTruthy();
    waiting[0]?.({ case: "changedFiles", value: { files: [changedFile()] } });
    expect(await screen.findAllByTestId("file")).toHaveLength(1);
    expect(state()).toContain("#7 into main.");
  });

  test("the first ones stand there while the others are read, and stay when those do not come", async () => {
    const waiting: ((why: Error) => void)[] = [];
    const client = gitClient({ pull: { files: 3 } }).on("prFiles", (p) =>
      p.page < 3 ? pageOf(p.page) : new Promise<Reply>((_, fail) => waiting.push(fail)),
    );
    renderScreen(<ChangePage place={pullPlace} />, { client });
    await waitFor(() => expect(screen.queryAllByTestId("file")).toHaveLength(2));
    expect(last()).toBe(screen.getByTestId("change-loading"));
    expect(state()).toContain("3 files +10 −3");
    await waitFor(() => expect(waiting).toHaveLength(1));
    waiting[0]?.(new Error("github.com does not answer"));
    expect((await screen.findByTestId("change-failed")).textContent).toBe(
      "Couldn’t load the other filesgithub.com does not answerTry Again",
    );
    expect(last()).toBe(screen.getByTestId("change-failed"));
    expect(screen.getAllByTestId("file")).toHaveLength(2);
    const second: ((answer: Reply) => void)[] = [];
    client.on("prFiles", (p) =>
      p.page === 2 ? new Promise<Reply>((done) => second.push(done)) : pageOf(p.page),
    );
    await userEvent.click(screen.getByTestId("try-again"));
    await waitFor(() => expect(second).toHaveLength(1));
    expect(screen.getAllByTestId("file")).toHaveLength(2);
    expect(last()).toBe(screen.getByTestId("change-loading"));
    second[0]?.(pageOf(2));
    await waitFor(() => expect(screen.getAllByTestId("file")).toHaveLength(3));
    expect(last()).toBeNull();
  });

  test("they are asked for once as it opens, and again when it gets another commit", async () => {
    const client = show(pullPlace);
    await screen.findAllByTestId("file");
    await waitFor(() => expect(state()).toContain("#7 into main."));
    expect(client.sentOf("prFiles")).toHaveLength(1);
    client.pulls.set("p1", [pullVm({ headSha: "def5678", checkedMs: 9 })]);
    act(() => client.emit("chat:p1"));
    await waitFor(() => expect(client.sentOf("prFiles")).toHaveLength(2));
  });

  test("a pull request whose thread is gone says so", async () => {
    const place: Place = { ...pullPlace, base: "/t/t9", stream: "thread:t9" };
    const client = gitClient();
    client.threads.set("t9", threadView({ thread: null, loaded: true }));
    renderScreen(<ChangePage place={place} />, { client });
    expect((await screen.findByTestId("gone")).textContent).toContain("This thread is gone");
  });
});

describe("a thread's work", () => {
  test("gray blocks stand where the files will be until they are read", async () => {
    show(workPlace);
    expect(screen.getByTestId("change-loading")).toBeTruthy();
    await screen.findAllByTestId("file");
    expect(screen.queryByTestId("change-loading")).toBeNull();
  });

  test("nothing saved and the machine off says both", async () => {
    show(workPlace, { work: { files: [], source: "none", machineOnline: false } });
    expect(await screen.findByText("Nothing was saved")).toBeTruthy();
    expect(state()).toBe("Studio is offline");
    expect(screen.queryByTestId("file")).toBeNull();
  });

  test("the thread saving another turn reads the work again", async () => {
    const client = show(workPlace);
    await screen.findAllByTestId("file");
    client.threads.set(
      "t1",
      threadView({ thread: threadVm({ changes: { files: 1, additions: 1, deletions: 0, asOfMs: 77 } }) }),
    );
    client.emit("thread:t1");
    await waitFor(() => expect(client.sentOf("threadDiff")).toHaveLength(2));
  });

  test("the menu copies the branch, and names the thread only on a page of another place", async () => {
    const copied = vi.fn(() => Promise.resolve());
    vi.stubGlobal("navigator", { clipboard: { writeText: copied } });
    show(workPlace);
    await screen.findAllByTestId("file");
    await userEvent.click(screen.getByTestId("change-more"));
    expect(screen.queryByTestId("change-thread")).toBeNull();
    await userEvent.click(screen.getByRole("menuitem", { name: "Copy Branch" }));
    expect(copied).toHaveBeenCalledWith("work/fix-login");
  });
});

test("the title lists the files, and one of them opens and scrolls to its lines", async () => {
  show(pullPlace);
  const [, readme] = await screen.findAllByTestId("file-head");
  await userEvent.click(readme as HTMLElement);
  expect(readme?.getAttribute("aria-expanded")).toBe("false");
  await userEvent.click(screen.getByRole("button", { name: "Fix the login page, 2 files" }));
  await userEvent.click(screen.getByRole("menuitem", { name: /README.md/ }));
  expect(readme?.getAttribute("aria-expanded")).toBe("true");
  await waitFor(() =>
    expect(scrolled.mock.contexts).toEqual([document.querySelector('[data-path="README.md"]')]),
  );
});

test("a page opened for one file starts at it", async () => {
  show(pullPlace, {}, { path: "README.md" });
  await waitFor(() =>
    expect(scrolled.mock.contexts).toEqual([document.querySelector('[data-path="README.md"]')]),
  );
});

test("beside the chat it opens in a browser tab of its own, where the lines stand side by side", async () => {
  const open = vi.spyOn(window, "open").mockReturnValue(null);
  show(workPlace, {}, { wide: true });
  await userEvent.click(await screen.findByRole("button", { name: "Open in a New Tab" }));
  expect(open).toHaveBeenCalledWith("/t/t1/changes/files", "_blank", "noopener");
  expect(screen.queryByTestId("view-split")).toBeNull();
});
