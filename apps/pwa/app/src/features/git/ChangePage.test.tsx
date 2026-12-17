import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { gitClient, type Host } from "../../test/gitKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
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
  test.each([
    ["merged", "Merged"],
    ["closed", "Closed"],
    ["draft", "Draft"],
    ["queued", "queued"],
  ])("a %s pull request says %s", async (state, word) => {
    show(pullPlace, { pull: { state } });
    await waitFor(() => expect(screen.getByTestId("change-state").textContent).toContain(word));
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
});

describe("a thread's work", () => {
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
});

describe("the pane beside the chat", () => {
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
