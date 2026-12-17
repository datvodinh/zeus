import { screen } from "@testing-library/react";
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
