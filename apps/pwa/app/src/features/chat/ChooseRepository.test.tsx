import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen, wrapper } from "../../test/render.tsx";
import { ChooseRepository } from "./ChooseRepository.tsx";

const reach = (owners: string[] = ["acme"]) =>
  new FakeClient().on("repositoryList", () => ({
    case: "repositories",
    value: {
      app: true,
      owners,
      repositories: [
        { name: "acme/taken", private: true, takenBy: "p9" },
        { name: "acme/site", private: true, takenBy: "" },
        { name: "acme/docs", private: false, takenBy: "" },
      ],
    },
  }));

test("Choose is disabled until a repository is picked, then sends the whole project with it", async () => {
  const user = userEvent.setup();
  const reloadProjects = vi.fn();
  const p = project({ instructions: "Be kind", machines: ["m1"], icon: "box", avatar: "a3" });
  const c = renderScreen(<ChooseRepository project={p} />, { client: reach(), reloadProjects });
  await user.click(screen.getByTestId("choose-repository-open"));
  const site = await screen.findByRole("radio", { name: /site/ });
  const primary = screen.getByTestId<HTMLButtonElement>("sheet-primary");
  expect(primary.disabled).toBe(true);
  await user.click(site);
  expect(primary.disabled).toBe(false);
  await user.click(primary);
  await waitFor(() => expect(reloadProjects).toHaveBeenCalledOnce());
  expect(c.sentOf("projectUpdate")).toEqual([
    {
      id: "p1",
      name: "Site",
      instructions: "Be kind",
      repos: [],
      sessionVisibility: "",
      icon: "box",
      color: "",
      avatar: "",
      repository: "acme/site",
    },
  ]);
  expect(screen.queryByRole("dialog")).toBeNull();
});

test("a refused update shows the broker's words and keeps the sheet open", async () => {
  const user = userEvent.setup();
  const reloadProjects = vi.fn();
  const client = reach().fail("projectUpdate", "conflict", "Another project has acme/site");
  renderScreen(<ChooseRepository project={project({ repos: ["acme/site"] })} />, { client, reloadProjects });
  await user.click(screen.getByTestId("choose-repository-open"));
  expect(await screen.findByRole("radio", { name: /site/, checked: true })).toBeTruthy();
  await user.click(screen.getByTestId("sheet-primary"));
  await screen.findByText("Another project has acme/site");
  expect(reloadProjects).not.toHaveBeenCalled();
  expect(screen.getByRole("dialog")).toBeTruthy();
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(false);
});

const card = () => screen.queryByTestId("choose-repository");

test("Close folds the card away and tells the broker, so no other device shows it again", async () => {
  const reloadProjects = vi.fn();
  const c = renderScreen(<ChooseRepository project={project()} />, { reloadProjects });
  await userEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(c.sentOf("projectFlags")).toEqual([{ id: "p1", close: "repository" }]);
  expect(reloadProjects).toHaveBeenCalledOnce();
  await waitFor(() => expect(card()).toBeNull());
});

test("a card the broker could not close stays, and one closed before never shows", async () => {
  const client = new FakeClient().fail("projectFlags", "unavailable", "Its computer is offline");
  const { unmount } = render(<ChooseRepository project={project({ closed: ["repository"] })} />, {
    wrapper: wrapper({ client }).Wrap,
  });
  expect(card()).toBeNull();
  unmount();
  renderScreen(<ChooseRepository project={project()} />, { client });
  await userEvent.click(screen.getByRole("button", { name: "Close" }));
  await waitFor(() => expect(card()?.closest("[inert]")).toBeNull());
  expect(card()).toBeTruthy();
});
