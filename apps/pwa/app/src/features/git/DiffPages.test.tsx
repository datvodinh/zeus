import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";
import { gitClient, type Host } from "../../test/gitKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { DiffPage } from "./DiffPage.tsx";
import { DiffWindow } from "./DiffWindow.tsx";
import type { Place } from "./places.ts";

const pullPlace: Place = {
  base: "/p/p1",
  stream: "chat:p1",
  target: { kind: "pull", project: "p1", repo: "acme/site", number: 7 },
};
const workPlace: Place = { base: "/t/t1", stream: "thread:t1", target: { kind: "work", thread: "t1" } };

function client(host: Host = {}) {
  const c = gitClient(host);
  c.threads.set("t1", threadView({ thread: threadVm() }));
  return c;
}
const button = (name: string) => screen.getByRole<HTMLButtonElement>("button", { name });

describe("DiffPage, one file on a phone", () => {
  test("shows the file's name, folder, counts and lines, and where it is among the files", async () => {
    renderScreen(<DiffPage place={pullPlace} path="src/app/main.ts" />, { client: client() });
    expect((await screen.findAllByTestId("diff-line")).length).toBe(5);
    expect(document.body.textContent).toContain("main.ts");
    expect(document.querySelector(".gpath")?.textContent).toBe("src/app+1 −2");
    expect(screen.getByTestId("file-step").textContent).toBe("1/2");
    expect(button("Previous file").disabled).toBe(true);
    expect(button("Next file").disabled).toBe(false);
  });

  test("next and previous replace the page with the neighbouring file", async () => {
    history.replaceState(null, "", "/start");
    const before = history.length;
    renderScreen(<DiffPage place={pullPlace} path="src/app/main.ts" />, { client: client() });
    await screen.findAllByTestId("diff-line");
    await userEvent.click(button("Next file"));
    expect(location.pathname).toBe("/p/p1/pr/acme/site/7/files/README.md");
    expect(history.length).toBe(before);
  });

  test("the last file has no next", async () => {
    renderScreen(<DiffPage place={pullPlace} path="README.md" />, { client: client() });
    await screen.findAllByTestId("diff-line");
    expect(screen.getByTestId("file-step").textContent).toBe("2/2");
    expect(button("Next file").disabled).toBe(true);
    await userEvent.click(button("Previous file"));
    expect(location.pathname).toBe("/p/p1/pr/acme/site/7/files/src%2Fapp%2Fmain.ts");
  });

  test("a path that is not among the files shows no lines and no stepper", async () => {
    const c = client();
    renderScreen(<DiffPage place={pullPlace} path="gone.ts" />, { client: c });
    await waitFor(() => expect(c.sentOf("prFiles")).toHaveLength(1));
    expect(screen.queryByTestId("diff")).toBeNull();
    expect(screen.queryByTestId("file-step")).toBeNull();
  });

  test("Back replaces the page with the change it belongs to", async () => {
    renderScreen(<DiffPage place={workPlace} path="src/app/main.ts" />, { client: client() });
    await userEvent.click(button("Back"));
    expect(location.pathname).toBe("/t/t1/changes");
  });

  test("a refused read is shown", async () => {
    const c = client().fail("threadDiff", "unavailable", "The machine did not answer");
    renderScreen(<DiffPage place={workPlace} path="src/app/main.ts" />, { client: c });
    expect(await screen.findByText("The machine did not answer")).toBeTruthy();
  });
});

describe("DiffWindow, every file on a wide screen", () => {
  test("lists the files, shows the first one, and marks it as the one shown", async () => {
    renderScreen(<DiffWindow place={pullPlace} />, { client: client(), wide: true });
    const side = await screen.findAllByTestId("side-file");
    expect(side.map((b) => b.querySelector("b")?.textContent)).toEqual(["main.ts", "README.md"]);
    expect(side.map((b) => b.getAttribute("aria-pressed"))).toEqual(["true", "false"]);
    expect(side[0]?.querySelector("small")?.textContent).toBe("src/app");
    expect(screen.getByTestId("title").textContent).toBe("Fix the login page");
    expect(screen.getAllByTestId("diff-line")).toHaveLength(5);
  });

  test("the path in the address picks the file; a path not in the change falls back to the first", async () => {
    renderScreen(<DiffWindow place={pullPlace} path="README.md" />, { client: client(), wide: true });
    const side = await screen.findAllByTestId("side-file");
    expect(side.map((b) => b.getAttribute("aria-pressed"))).toEqual(["false", "true"]);
    expect(screen.getAllByTestId("diff-line")).toHaveLength(1);
  });

  test("a file in the list goes to its address", async () => {
    renderScreen(<DiffWindow place={pullPlace} />, { client: client(), wide: true });
    await userEvent.click((await screen.findAllByTestId("side-file"))[1] as HTMLElement);
    expect(location.pathname).toBe("/p/p1/pr/acme/site/7/files/README.md");
  });

  test("Split puts old and new side by side; Unified goes back", async () => {
    renderScreen(<DiffWindow place={pullPlace} />, { client: client(), wide: true });
    await screen.findAllByTestId("diff-line");
    expect(document.querySelector(".gpair")).toBeNull();
    await userEvent.click(screen.getByTestId("view-split"));
    expect(document.querySelectorAll(".gpair").length).toBe(4);
    await userEvent.click(screen.getByTestId("view-unified"));
    expect(document.querySelector(".gpair")).toBeNull();
  });

  test.each([
    [[{ name: "unit", state: "passed" }], "passed", "1 check passed"],
    [
      [
        { name: "unit", state: "failed" },
        { name: "lint", state: "failed" },
      ],
      "failed",
      "2 checks failed",
    ],
    [[], "running", "Running"],
  ])("the foot of the list sums the checks: %#", async (checks, state, want) => {
    renderScreen(<DiffWindow place={pullPlace} />, {
      client: client({ checks, pull: { checks: state } }),
      wide: true,
    });
    await waitFor(() => expect(screen.getByTestId("side-checks").textContent.trim()).toBe(want));
  });

  test("a pull request without checks has no foot", async () => {
    renderScreen(<DiffWindow place={pullPlace} />, {
      client: client({ pull: { checks: "none" } }),
      wide: true,
    });
    await screen.findAllByTestId("side-file");
    expect(screen.queryByTestId("side-checks")).toBeNull();
  });

  test("a thread's work is titled by the thread and has no merge button", async () => {
    renderScreen(<DiffWindow place={workPlace} />, { client: client(), wide: true });
    await screen.findAllByTestId("side-file");
    expect(screen.getByTestId("title").textContent).toBe("Fix the login page");
    expect(screen.queryByTestId("merge")).toBeNull();
  });

  test("Back returns to the change's page", async () => {
    renderScreen(<DiffWindow place={pullPlace} />, { client: client(), wide: true });
    await userEvent.click(button("Back"));
    expect(location.pathname).toBe("/p/p1/pr/acme/site/7");
  });
});
