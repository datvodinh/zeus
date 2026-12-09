import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { changedFile, gitClient, type Host } from "../../test/gitKit.ts";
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

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(
  place: Place,
  host: Host = {},
  opts: { pane?: boolean; client?: ReturnType<typeof gitClient> } = {},
) {
  const client = opts.client ?? gitClient(host);
  if (!client.threads.has("t1"))
    client.threads.set("t1", threadView({ thread: threadVm({ state: "review_ready" }) }));
  renderScreen(
    <>
      <ChangePage place={place} pane={opts.pane} />
      <Toasts />
    </>,
    { client },
  );
  return client;
}

const scrolled = vi.fn();

beforeEach(() => {
  scrolled.mockClear();
  Element.prototype.scrollIntoView = scrolled;
});

describe("a pull request on a phone", () => {
  test("shows what GitHub says: title, state, number, thread, branches, counts and files", async () => {
    const client = show(pullPlace);
    expect((await screen.findByTestId("change-title")).textContent).toBe("Fix the login page");
    const state = screen.getByTestId("change-state").textContent;
    expect(state).toContain("Open");
    expect(state).toContain("#7");
    expect(state).toContain("Fix the login page");
    expect(screen.getByTestId("change-branch").textContent).toBe("fix-login → main");
    const files = await screen.findAllByTestId("file");
    expect(files.map((f) => f.querySelector(".fn")?.textContent)).toEqual(["main.ts", "README.md"]);
    expect(files[0]?.querySelector(".fd")?.textContent).toBe("src/app");
    expect(files[0]?.textContent).toContain("+1 −2");
    expect(files[1]?.querySelector(".fd")).toBeNull();
    expect(screen.getByTestId("change-counts").textContent).toContain("+10 −3");
    expect(client.sentOf("prGet")).toEqual([{ project: "p1", repo: "acme/site", number: 7 }]);
    expect(client.sentOf("prFiles")).toEqual([{ project: "p1", repo: "acme/site", number: 7, page: 1 }]);
    expect(screen.getByRole("button", { name: "Back" })).toBeTruthy();
  });

  test.each([
    ["merged", "Merged"],
    ["closed", "Closed"],
    ["draft", "Draft"],
    ["queued", "queued"],
  ])("a %s pull request says %s", async (state, word) => {
    show(pullPlace, { pull: { state } });
    await waitFor(() => expect(screen.getByTestId("change-state").textContent).toContain(word));
  });

  test("files come page by page until GitHub says there are no more", async () => {
    const client = gitClient().on("prFiles", ({ page }: { page: number }) => ({
      case: "changedFiles",
      value: { files: [changedFile({ path: `f${page}.ts` })], nextPage: page < 3 ? page + 1 : 0 },
    }));
    show(pullPlace, {}, { client });
    await waitFor(() => expect(screen.getAllByTestId("file")).toHaveLength(3));
    expect(client.sentOf("prFiles").map((r: { page: number }) => r.page)).toEqual([1, 2, 3]);
  });

  test("a very large pull request stops at ten pages", async () => {
    const client = gitClient().on("prFiles", ({ page }: { page: number }) => ({
      case: "changedFiles",
      value: { files: [changedFile({ path: `f${page}.ts` })], nextPage: page + 1 },
    }));
    show(pullPlace, {}, { client });
    await waitFor(() => expect(screen.getAllByTestId("file")).toHaveLength(10));
    expect(client.sentOf("prFiles")).toHaveLength(10);
  });

  test("a file opens its own page", async () => {
    show(pullPlace);
    await userEvent.click((await screen.findAllByTestId("file"))[0] as HTMLElement);
    expect(location.pathname).toBe("/p/p1/pr/acme/site/7/files/src%2Fapp%2Fmain.ts");
  });

  test("Back returns to the chat it was opened from", async () => {
    history.replaceState(null, "", "/p/p1/pr/acme/site/7");
    show(pullPlace);
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(location.pathname).toBe("/p/p1");
  });

  test("checks are shown with their count", async () => {
    show(pullPlace, { checks: [{ name: "unit", state: "passed" }] });
    await waitFor(() => expect(screen.getByTestId("checks-row").textContent).toContain("1 passed"));
  });

  test("checks GitHub refused to show are left out", async () => {
    const client = show(pullPlace, { denied: true });
    await screen.findAllByTestId("file");
    await waitFor(() => expect(client.sentOf("prChecks")).toHaveLength(1));
    await waitFor(() => expect(screen.queryByTestId("checks")).toBeNull());
  });

  test("a refusal from the code host is shown instead of the page", async () => {
    show(pullPlace, {}, { client: gitClient().fail("prGet", "not_found", "No such pull request") });
    expect((await screen.findByText("No such pull request")).className).toBe("err");
    expect(screen.queryByTestId("change-head")).toBeNull();
    expect(screen.queryByTestId("merge")).toBeNull();
  });

  test("the chat's newer word about the pull request wins over the one asked for", async () => {
    const client = gitClient({ pull: { state: "open", checkedMs: 5n } });
    client.pulls.set("p1", [pullVm({ state: "merged", checkedMs: 9 })]);
    show(pullPlace, {}, { client });
    await waitFor(() => expect(screen.getByTestId("change-state").textContent).toContain("Merged"));
    await waitFor(() => expect(client.sentOf("prGet")).toHaveLength(1));
    expect(screen.getByTestId("change-state").textContent).toContain("Merged");
    expect(screen.queryByTestId("merge")).toBeNull();
  });

  test("merging from the page asks GitHub again for the pull request", async () => {
    const client = show(pullPlace);
    await userEvent.click(await screen.findByTestId("merge"));
    await userEvent.click(screen.getByTestId("merge-confirm"));
    await waitFor(() => expect(client.sentOf("prGet")).toHaveLength(2));
    expect(client.sentOf("prMerge")).toEqual([
      { project: "p1", repo: "acme/site", number: 7, headSha: "abc1234" },
    ]);
  });

  test("the menu opens the pull request on GitHub or copies its link", async () => {
    const opened = vi.spyOn(window, "open").mockReturnValue(null);
    const copied = vi.fn(() => Promise.resolve());
    vi.stubGlobal("navigator", { clipboard: { writeText: copied } });
    show(pullPlace);
    await screen.findAllByTestId("file");
    await userEvent.click(screen.getByTestId("change-more"));
    await userEvent.click(screen.getByRole("menuitem", { name: "Open on GitHub" }));
    expect(opened).toHaveBeenCalledWith("https://github.com/acme/site/pull/7", "_blank", "noreferrer");
    await userEvent.click(screen.getByTestId("change-more"));
    await userEvent.click(screen.getByRole("menuitem", { name: "Copy Link" }));
    expect(copied).toHaveBeenCalledWith("https://github.com/acme/site/pull/7");
    await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Copied"));
  });

  test("opened from a thread, the project is the thread's", async () => {
    const client = gitClient();
    client.threads.set("t1", threadView({ thread: threadVm({ project: "p9" }) }));
    show(
      {
        base: "/t/t1",
        stream: "thread:t1",
        target: { kind: "pull", project: "", repo: "acme/site", number: 7 },
      },
      {},
      { client },
    );
    await waitFor(() =>
      expect(client.sentOf("prGet")).toEqual([{ project: "p9", repo: "acme/site", number: 7 }]),
    );
  });
});

describe("a thread's work", () => {
  test("shows the thread, its branch that is not pushed yet, and the files read from its machine", async () => {
    const client = show(workPlace);
    expect((await screen.findByTestId("change-title")).textContent).toBe("Fix the login page");
    expect(screen.getByTestId("change-state").textContent).toContain("Ready for review");
    expect(screen.getByTestId("change-branch").textContent).toBe("work/fix-login · not pushed yet");
    expect(screen.getAllByTestId("file")).toHaveLength(1);
    expect(screen.getByTestId("change-counts").textContent).toContain("+1 −2");
    expect(client.sentOf("threadDiff")).toEqual([{ thread: "t1" }]);
    expect(client.sentOf("prGet")).toEqual([]);
    expect(screen.queryByTestId("merge")).toBeNull();
    expect(screen.queryByTestId("checks")).toBeNull();
  });

  test("a pushed branch does not say it is not pushed", async () => {
    show(workPlace, { work: { pushed: true } });
    expect((await screen.findByTestId("change-branch")).textContent).toBe("work/fix-login");
  });

  test("when its machine is offline the page says so and as of when the files were saved", async () => {
    show(workPlace, { work: { machineOnline: false, source: "saved", asOfMs: 1000n } });
    expect((await screen.findByTestId("change-state")).textContent).toContain("Studio is offline");
    expect(screen.getByTestId("change-branch").textContent).toContain("as of");
  });

  test("nothing saved and the machine off says nothing was saved", async () => {
    show(workPlace, { work: { files: [], source: "none", machineOnline: false } });
    expect(await screen.findByText("Nothing was saved")).toBeTruthy();
    expect(screen.queryByTestId("files")).toBeNull();
  });

  test("a thread with no changes at all shows neither files nor the nothing-saved line", async () => {
    show(workPlace, { work: { files: [] } });
    await screen.findByTestId("change-head");
    expect(screen.queryByTestId("files")).toBeNull();
    expect(screen.queryByText("Nothing was saved")).toBeNull();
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

  test("the menu copies the branch", async () => {
    const copied = vi.fn(() => Promise.resolve());
    vi.stubGlobal("navigator", { clipboard: { writeText: copied } });
    show(workPlace);
    await screen.findAllByTestId("file");
    await userEvent.click(screen.getByTestId("change-more"));
    await userEvent.click(screen.getByRole("menuitem", { name: "Copy Branch" }));
    expect(copied).toHaveBeenCalledWith("work/fix-login");
  });

  test("a refused read is shown", async () => {
    show(
      workPlace,
      {},
      { client: gitClient().fail("threadDiff", "unavailable", "The machine did not answer") },
    );
    expect(await screen.findByText("The machine did not answer")).toBeTruthy();
  });
});

describe("the pane beside the chat", () => {
  test("has its own bar and every file's lines under the list", async () => {
    show(pullPlace, {}, { pane: true });
    const pane = screen.getByTestId("change-pane");
    expect(within(pane).getByTestId("pane-title").textContent).toBe("Pull Request");
    await waitFor(() => expect(within(pane).getAllByTestId("diff")).toHaveLength(2));
    expect([...pane.querySelectorAll("section[data-path]")].map((s) => s.getAttribute("data-path"))).toEqual([
      "src/app/main.ts",
      "README.md",
    ]);
    expect(screen.queryByTestId("change-more")).toBeNull();
  });

  test("a file in the list scrolls to its lines instead of leaving the page", async () => {
    history.replaceState(null, "", "/p/p1/pr/acme/site/7");
    show(pullPlace, {}, { pane: true });
    await userEvent.click((await screen.findAllByTestId("file"))[1] as HTMLElement);
    expect(location.pathname).toBe("/p/p1/pr/acme/site/7");
    const section = document.querySelector('section[data-path="README.md"]');
    expect(scrolled.mock.contexts).toEqual([section]);
  });

  test("a double click on a file, or Expand, opens the wide diff", async () => {
    show(workPlace, {}, { pane: true });
    expect(screen.getByTestId("pane-title").textContent).toBe("Changes");
    await userEvent.dblClick((await screen.findAllByTestId("file"))[0] as HTMLElement);
    expect(location.pathname).toBe("/t/t1/changes/files/src%2Fapp%2Fmain.ts");
    await userEvent.click(screen.getByTestId("expand"));
    expect(location.pathname).toBe("/t/t1/changes/files");
  });
});
