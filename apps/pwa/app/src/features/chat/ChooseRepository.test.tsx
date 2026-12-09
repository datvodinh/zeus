import { screen, waitFor, within } from "@testing-library/react";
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

test("a project that has its repository shows no banner", () => {
  renderScreen(<ChooseRepository project={project({ repository: "acme/site" })} onChosen={() => {}} />);
  expect(screen.queryByTestId("choose-repository")).toBeNull();
});

test("a project naming several repositories is asked to choose one of them", () => {
  const p = project({ repos: ["acme/site", "acme/docs"] });
  renderScreen(<ChooseRepository project={p} onChosen={() => {}} />);
  const text = screen.getByTestId("choose-repository").textContent;
  expect(text).toContain("Choose one repository for Site.");
  expect(text).toContain("It names 2: site, docs.");
});

test("a project with no repository is told it has none yet", () => {
  renderScreen(<ChooseRepository project={project()} onChosen={() => {}} />);
  const text = screen.getByTestId("choose-repository").textContent;
  expect(text).toContain("Choose a repository for Site.");
  expect(text).toContain("This project has none yet.");
});

test("a project with one repository is not told it has none", () => {
  renderScreen(<ChooseRepository project={project({ repos: ["acme/site"] })} onChosen={() => {}} />);
  expect(screen.getByTestId("choose-repository").textContent).not.toContain("none yet");
});

test("the sheet preselects the project's own free repository and offers no new one", async () => {
  const user = userEvent.setup();
  const p = project({ repos: ["acme/taken", "acme/docs"] });
  renderScreen(<ChooseRepository project={p} onChosen={() => {}} />, { client: reach() });
  await user.click(screen.getByTestId("choose-repository-open"));
  const sheet = await screen.findByRole("dialog", { name: "Choose a Repository" });
  const radios = await within(sheet).findAllByRole("radio");
  expect(radios.map((r) => [r.textContent, r.getAttribute("aria-checked")])).toEqual([
    ["takenUsed by another project", "false"],
    ["sitePrivate", "false"],
    ["docsPublic", "true"],
  ]);
  expect((radios[0] as HTMLButtonElement).disabled).toBe(true);
  expect(within(sheet).queryByTestId("make-repository")).toBeNull();
});

test("Choose is disabled until a repository is picked, then sends the whole project with it", async () => {
  const user = userEvent.setup();
  const onChosen = vi.fn();
  const p = project({ instructions: "Be kind", machines: ["m1"], env: "dev", icon: "box", avatar: "a3" });
  const c = renderScreen(<ChooseRepository project={p} onChosen={onChosen} />, { client: reach() });
  await user.click(screen.getByTestId("choose-repository-open"));
  await screen.findAllByRole("radio");
  const primary = screen.getByTestId<HTMLButtonElement>("sheet-primary");
  expect(primary.disabled).toBe(true);
  await user.click(screen.getByRole("radio", { name: /site/ }));
  expect(primary.disabled).toBe(false);
  await user.click(primary);
  await waitFor(() => expect(onChosen).toHaveBeenCalledOnce());
  expect(c.sentOf("projectUpdate")).toEqual([
    {
      id: "p1",
      name: "Site",
      instructions: "Be kind",
      repos: [],
      machines: ["m1"],
      env: "dev",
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
  await screen.findAllByRole("radio");
  await user.click(screen.getByTestId("sheet-primary"));
  await screen.findByText("Another project has acme/site");
  expect(onChosen).not.toHaveBeenCalled();
  expect(screen.getByRole("dialog")).toBeTruthy();
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(false);
});

test("Cancel and Escape close the sheet without sending", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<ChooseRepository project={project()} onChosen={() => {}} />, { client: reach() });
  await user.click(screen.getByTestId("choose-repository-open"));
  await user.click(await screen.findByRole("button", { name: "Cancel" }));
  expect(screen.queryByRole("dialog")).toBeNull();
  await user.click(screen.getByTestId("choose-repository-open"));
  await user.keyboard("{Escape}");
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(c.sentOf("projectUpdate")).toEqual([]);
});

test("a broker without a GitHub App says so in the sheet", async () => {
  const user = userEvent.setup();
  const client = new FakeClient().on("repositoryList", () => ({
    case: "repositories",
    value: { app: false },
  }));
  renderScreen(<ChooseRepository project={project()} onChosen={() => {}} />, { client });
  await user.click(screen.getByTestId("choose-repository-open"));
  expect((await screen.findByTestId("no-github-app")).textContent).toContain(
    "This broker has no GitHub App.",
  );
});
