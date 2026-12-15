import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { LibraryScreen } from "./LibraryScreen.tsx";

const out = (id: string, kind: string, name: string, url: string, createdMs: number, thread = "t1") => ({
  thread,
  threadTitle: `Thread ${thread}`,
  createdMs: BigInt(createdMs),
  output: { id, kind, name, url },
});

function client(): FakeClient {
  return new FakeClient().on("outputList", ({ project }: { project: string }) => ({
    case: "outputs",
    value: {
      outputs:
        project === "p1"
          ? [
              out("o1", "pr", "Fix login #7", "https://github.com/acme/site/pull/7", 10),
              out("o2", "file", "shot.PNG", "https://cdn.example/shot.png", 30),
              out("o3", "file", "report.md", "", 20, "t2"),
              { thread: "t1", threadTitle: "No output", createdMs: 99n },
            ]
          : [out("o4", "file", "run.log", "schedule:s1:r9", 40, "t3")],
    },
  }));
}

const two = [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Api" })];
const names = () => screen.getAllByTestId("library-tile").map((t) => t.querySelector("b")?.textContent);

test("lists the outputs of every project, newest first, and skips a row without an output", async () => {
  const c = renderScreen(<LibraryScreen />, { client: client(), projects: two });
  await screen.findAllByTestId("library-tile");
  expect(names()).toEqual(["run.log", "shot.PNG", "report.md", "Fix login #7"]);
  expect(screen.getByTestId("title").textContent).toBe("Library");
  expect(c.sentOf("outputList")).toEqual([{ project: "p1" }, { project: "p2" }]);
});

test("with a project it is Artifacts, asks only for that project and shows the Assets tab", async () => {
  const c = renderScreen(<LibraryScreen project="p2" />, { client: client(), projects: two });
  await screen.findAllByTestId("library-tile");
  expect(names()).toEqual(["run.log"]);
  expect(screen.getByTestId("title").textContent).toBe("Artifacts");
  expect(c.sentOf("outputList")).toEqual([{ project: "p2" }]);
  expect(screen.getByTestId("artifacts-assets").getAttribute("aria-selected")).toBe("true");
  await userEvent.click(screen.getByTestId("artifacts-files"));
  expect(location.pathname).toBe("/p/p2/artifacts/files");
});

test("the filters keep pull requests or links, which hold the files from before", async () => {
  const user = userEvent.setup();
  renderScreen(<LibraryScreen />, { client: client(), projects: two });
  await screen.findAllByTestId("library-tile");
  await user.click(screen.getByTestId("filter-prs"));
  expect(names()).toEqual(["Fix login #7"]);
  await user.click(screen.getByTestId("filter-links"));
  expect(names()).toEqual(["run.log", "shot.PNG", "report.md"]);
  await user.click(screen.getByTestId("filter-all"));
  expect(names()).toHaveLength(4);
});

test("an image with a web address is previewed; other tiles show their kind", async () => {
  renderScreen(<LibraryScreen project="p1" />, { client: client(), projects: two });
  const tiles = await screen.findAllByTestId("library-tile");
  expect(tiles[0]?.querySelector("img")?.getAttribute("src")).toBe("https://cdn.example/shot.png");
  expect(tiles[1]?.querySelector("img")).toBeNull();
  expect(tiles[1]?.textContent).toContain("MD");
  expect(tiles[2]?.textContent).toContain("PR");
  expect(tiles[1]?.querySelector("small")?.textContent).toBe("Thread t2");
});

test("a tile opens a web address in a new tab, a schedule run in the app, and its thread when it has no address", async () => {
  const user = userEvent.setup();
  const open = vi.spyOn(window, "open").mockReturnValue(null);
  renderScreen(<LibraryScreen />, { client: client(), projects: two });
  await screen.findAllByTestId("library-tile");
  await user.click(screen.getByRole("button", { name: /Fix login #7/ }));
  expect(open).toHaveBeenCalledExactlyOnceWith("https://github.com/acme/site/pull/7", "_blank", "noopener");
  expect(location.pathname).toBe("/");
  await user.click(screen.getByRole("button", { name: /run\.log/ }));
  expect(location.pathname).toBe("/p/p2/schedules/s1/runs/r9");
  await user.click(screen.getByRole("button", { name: /report\.md/ }));
  expect(location.pathname).toBe("/t/t2");
  expect(open).toHaveBeenCalledOnce();
});

test("wide: the toolbar carries the filters and a search by name", async () => {
  const user = userEvent.setup();
  renderScreen(<LibraryScreen />, { client: client(), projects: two, wide: true });
  await screen.findAllByTestId("library-tile");
  expect(screen.getByTestId("filter-all").getAttribute("aria-pressed")).toBe("true");
  expect(screen.queryByRole("tablist")).toBeNull();
  await user.type(screen.getByRole("textbox", { name: "Search" }), "SHOT");
  expect(names()).toEqual(["shot.PNG"]);
  await user.click(screen.getByTestId("filter-prs"));
  expect(screen.queryByTestId("library-tile")).toBeNull();
});

test("phone: no search field unless the page is embedded, where the Assets tabs are dropped", async () => {
  renderScreen(<LibraryScreen project="p1" />, { client: client(), projects: two, place: "embedded" });
  await screen.findAllByTestId("library-tile");
  expect(screen.getByRole("textbox", { name: "Search" })).toBeTruthy();
  expect(screen.queryByTestId("artifacts-assets")).toBeNull();
});

test("phone, not embedded: filters but no search field", async () => {
  renderScreen(<LibraryScreen project="p1" />, { client: client(), projects: two });
  await screen.findAllByTestId("library-tile");
  expect(screen.queryByRole("textbox", { name: "Search" })).toBeNull();
  expect(screen.getByTestId("filter-all").getAttribute("aria-selected")).toBe("true");
});

test("a refused list leaves the grid empty", async () => {
  const c = new FakeClient().fail("outputList", "internal", "boom");
  renderScreen(<LibraryScreen />, { client: c, projects: two });
  await waitFor(() => expect(c.sentOf("outputList")).toHaveLength(2));
  expect(screen.getByTestId("library-grid").children).toHaveLength(0);
});

test("a pull request two threads recorded is one tile, with its state, branches and both threads", async () => {
  const pr = "https://github.com/acme/site/pull/462";
  const c = new FakeClient()
    .on("outputList", () => ({
      case: "outputs",
      value: {
        outputs: [out("o1", "pr", "PR #462", pr, 10, "t1"), out("o2", "pr", "#462 Memory", pr, 20, "t2")],
      },
    }))
    .on("prGet", () => ({
      case: "pullRequest",
      value: {
        number: 462,
        state: "open",
        title: "Memory and summaries",
        head: "zeus/integration",
        base: "main",
      },
    }));
  renderScreen(<LibraryScreen project="p1" />, { client: c, projects: two });
  await waitFor(() => expect(screen.getByTestId("pr-state").textContent).toBe("Open"));
  expect(screen.getAllByTestId("library-tile")).toHaveLength(1);
  expect(names()).toEqual(["#462 Memory and summaries"]);
  expect(screen.getByTestId("pr-branch").textContent).toBe("zeus/integration → main");
  expect(screen.getByTestId("pr-threads").textContent).toBe("From 2 threads");
  expect(c.sentOf("prGet")).toEqual([{ project: "p1", repo: "acme/site", number: 462 }]);
});
