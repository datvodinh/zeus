import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView, threadVm } from "../../test/vm.ts";
import { ProjectSearch } from "./ProjectSearch.tsx";

function show() {
  history.replaceState(null, "", "/search");
  const c = new FakeClient().on("filesSearch", () => ({
    case: "fileSearch",
    value: {
      names: [{ project: "p1", path: "login.csv", name: "login.csv", kind: "file", size: 10n }],
      lines: [],
    },
  }));
  const threads = [
    threadVm({ id: "t1", title: "Fix the Login page", state: "needs_you", updatedMs: 2 }),
    threadVm({ id: "t2", title: "Write docs", goal: "Explain the login flow", updatedMs: 1 }),
  ];
  c.chats.set("p1", chatView({ threads }));
  renderScreen(<ProjectSearch />, {
    client: c,
    projects: [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Login service" })],
  });
  return screen.getByRole("searchbox", { name: "Search" });
}

test("the field is ready to type in, and the page is blank until you do", async () => {
  const field = show();
  expect(document.activeElement).toBe(field);
  expect(screen.queryByTestId("search-empty")).toBeNull();
  await userEvent.type(field, "zzz");
  expect(screen.getByTestId("search-empty").textContent).toContain("zzz");
  await userEvent.click(screen.getByTestId("search-close"));
  expect(location.pathname).toBe("/");
});

test("it finds projects, threads and files; a thread that asks shows its Glass, any other its time", async () => {
  await userEvent.type(show(), "login");
  expect((await screen.findByTestId("search-file")).textContent).toContain("login.csv");
  expect(screen.getByTestId("search-project").textContent).toContain("Login service");
  const [asks, quiet] = screen.getAllByTestId("search-thread");
  expect(asks?.querySelector<HTMLElement>("[data-testid=glass]")?.dataset.mood).toBe("ask");
  expect(quiet?.querySelector("[data-testid=glass]")).toBeNull();
  await userEvent.click(asks as HTMLElement);
  expect(location.pathname).toBe("/t/t1");
});
