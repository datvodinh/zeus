import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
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
  const onChosen = vi.fn();
  const p = project({ instructions: "Be kind", machines: ["m1"], icon: "box", avatar: "a3" });
  const c = renderScreen(<ChooseRepository project={p} onChosen={onChosen} />, { client: reach() });
  await user.click(screen.getByTestId("choose-repository-open"));
  const site = await screen.findByRole("radio", { name: /site/ });
  const primary = screen.getByTestId<HTMLButtonElement>("sheet-primary");
  expect(primary.disabled).toBe(true);
  await user.click(site);
  expect(primary.disabled).toBe(false);
  await user.click(primary);
  await waitFor(() => expect(onChosen).toHaveBeenCalledOnce());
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
  const onChosen = vi.fn();
  const client = reach().fail("projectUpdate", "conflict", "Another project has acme/site");
  renderScreen(<ChooseRepository project={project({ repos: ["acme/site"] })} onChosen={onChosen} />, {
    client,
  });
  await user.click(screen.getByTestId("choose-repository-open"));
  expect(await screen.findByRole("radio", { name: /site/, checked: true })).toBeTruthy();
  await user.click(screen.getByTestId("sheet-primary"));
  await screen.findByText("Another project has acme/site");
  expect(onChosen).not.toHaveBeenCalled();
  expect(screen.getByRole("dialog")).toBeTruthy();
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(false);
});
