import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { ProjectsScreen } from "./ProjectsScreen.tsx";

const projects = [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Billing" })];

test("the search field sits under the title; typing swaps the cards for what matches; search focuses it", async () => {
  const client = new FakeClient();
  renderScreen(<ProjectsScreen onNewProject={() => {}} search />, { client, projects });
  const field = screen.getByRole("textbox", { name: "Search" });
  expect(document.activeElement).toBe(field);
  await userEvent.type(field, "bill");
  expect(screen.queryAllByTestId("project-card")).toHaveLength(0);
  expect(screen.getAllByTestId("search-project").map((x) => x.textContent)).toEqual(["Billing"]);
});
