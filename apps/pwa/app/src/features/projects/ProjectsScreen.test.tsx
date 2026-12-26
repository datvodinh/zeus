import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { project, renderScreen } from "../../test/render.tsx";
import { ProjectsScreen } from "./ProjectsScreen.tsx";

beforeEach(() => history.replaceState(null, "", "/"));

const said = (text: string, over = {}) => ({ from: "coordinator", text, atMs: 1n, ...over });

const projects = [
  project({ id: "p1", name: "Site", openQuestions: 1, lastMessage: said("The page is live.") }),
  project({
    id: "p2",
    name: "Api",
    activeThreads: 2,
    muted: true,
    unread: 3,
    lastMessage: said("Tests pass", { from: "thread", threadTitle: "Fix the tests" }),
  }),
  project({ id: "p3", name: "Docs", repository: "acme/docs" }),
];

test("a row tells the last news; a project that asks only has its Glass ask", async () => {
  renderScreen(<ProjectsScreen onNewProject={() => {}} />, { projects });
  const rows = screen.getAllByTestId("project-card");
  expect(rows.map((r) => r.querySelector(".say")?.textContent)).toEqual([
    "The page is live.",
    "Fix the tests: Tests pass",
    "acme/docs",
  ]);
  const moods = rows.map((r) => within(r).getByTestId("glass").dataset.mood);
  expect(moods.slice(0, 2)).toEqual(["ask", "work"]);
  expect(rows.map((r) => r.className.replace("rowpress", "").trim())).toEqual([
    "project asks",
    "project new",
    "project",
  ]);
  expect(rows[1]?.textContent).toContain("Muted");
  await userEvent.click(rows[2] as HTMLElement);
  expect(location.pathname).toBe("/p/p3");
});

test("without a project the page offers the first one", async () => {
  const onNewProject = vi.fn();
  renderScreen(<ProjectsScreen onNewProject={onNewProject} />, { projects: [] });
  expect(screen.queryByTestId("archived-entry")).toBeNull();
  await userEvent.click(within(screen.getByTestId("projects-empty")).getByRole("button"));
  expect(onNewProject).toHaveBeenCalledOnce();
});
