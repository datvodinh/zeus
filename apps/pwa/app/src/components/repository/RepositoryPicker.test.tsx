import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import { renderScreen } from "../../test/render.tsx";
import { type NewRepository, RepositoryPicker, type RepositoryPickerProps } from "./RepositoryPicker.tsx";

const data = {
  app: true,
  repositories: [
    { name: "acme/site", private: true, takenBy: "" },
    { name: "acme/api", private: false, takenBy: "" },
    { name: "acme/shop", private: true, takenBy: "p9" },
  ],
  owners: ["acme"],
};

function show(over: Partial<RepositoryPickerProps> = {}, wide = true) {
  const reload = vi.fn();
  const onRepo = vi.fn();
  const fresh: NewRepository = { owner: "acme", name: "", chosen: false, onMake: vi.fn() };
  renderScreen(
    <RepositoryPicker
      reach={{ data, error: "", reload }}
      repo=""
      onRepo={onRepo}
      fresh={fresh}
      usedBy={(id) => (id === "p9" ? "Storefront" : "")}
      {...over}
    />,
    { wide },
  );
  return { reload, onRepo, fresh };
}
const search = () => screen.getByTestId<HTMLInputElement>("repo-search");
const github = (status: object, code = 200) =>
  vi.stubGlobal("fetch", () => Promise.resolve(new Response(JSON.stringify(status), { status: code })));
const installed = {
  configured: true,
  install_url: "https://github.com/apps/x/installations/new",
  installations: 1,
};

afterEach(() => vi.unstubAllGlobals());

describe("on the desk", () => {
  test("the arrow keys and Return choose, a new one first, past what another project has", async () => {
    const { onRepo, fresh } = show();
    expect(document.activeElement).toBe(search());
    await userEvent.keyboard("{Enter}");
    expect(fresh.onMake).toHaveBeenLastCalledWith({ owner: "acme", name: "" });
    await userEvent.keyboard("{ArrowDown}{ArrowDown}{ArrowDown}{Enter}");
    expect(onRepo).toHaveBeenLastCalledWith("acme/api");
    await userEvent.keyboard("{ArrowDown}{Enter}");
    expect(onRepo).toHaveBeenLastCalledWith("acme/api");
  });

  test("with words, Return takes what they find, else makes a new one of that name", async () => {
    const { onRepo, fresh } = show();
    await userEvent.keyboard("sit{Enter}");
    expect(onRepo).toHaveBeenCalledWith("acme/site");
    expect(fresh.onMake).not.toHaveBeenCalled();
    await userEvent.clear(search());
    await userEvent.keyboard("sho{Enter}");
    expect(onRepo).toHaveBeenCalledTimes(1);
    expect(fresh.onMake).toHaveBeenCalledWith({ owner: "acme", name: "sho" });
  });

  test("another project's repository is named after it and cannot be chosen", async () => {
    const { onRepo } = show();
    const taken = screen.getAllByTestId<HTMLButtonElement>("repo")[2];
    expect(taken?.textContent).toContain("Storefront");
    expect(taken?.disabled).toBe(true);
    await userEvent.click(taken as HTMLElement);
    expect(onRepo).not.toHaveBeenCalled();
  });

  test("the owner of the broker goes to GitHub for one more, and the list is read again on the way back", async () => {
    github(installed);
    const { reload } = show();
    window.dispatchEvent(new Event("focus"));
    expect(reload).not.toHaveBeenCalled();
    const link = await screen.findByTestId("repo-access");
    expect(link.getAttribute("href")).toBe(installed.install_url);
    link.addEventListener("click", (e) => e.preventDefault());
    await userEvent.click(link);
    window.dispatchEvent(new Event("focus"));
    expect(reload).toHaveBeenCalledTimes(1);
  });

  test("where none can be made, no new one is offered", () => {
    show({ fresh: undefined });
    expect(screen.queryByTestId("make-repository")).toBeNull();
  });
});

test("on a phone the keyboard stays down and no row is marked until you search", async () => {
  const { onRepo } = show({}, false);
  expect(document.activeElement).toBe(document.body);
  await userEvent.click(screen.getAllByTestId("repo")[0] as HTMLElement);
  expect(onRepo).toHaveBeenCalledWith("acme/site");
});

describe("with nothing to search", () => {
  test("a broker with no App says so and how it is added", () => {
    show({ reach: { data: { ...data, app: false }, error: "", reload: vi.fn() } });
    expect(screen.getByTestId("no-github-app").textContent).toContain("This broker has no GitHub App");
    expect(screen.getByTestId("github-app-command").textContent).toContain("mise run configure --github-app");
    expect(screen.queryByTestId("repo-search")).toBeNull();
  });

  test("an App that reaches nothing gives the owner GitHub's install page", async () => {
    github({ ...installed, installations: 0 });
    show({ reach: { data: { ...data, repositories: [], owners: [] }, error: "", reload: vi.fn() } });
    expect(screen.getByTestId("no-repositories").textContent).toContain("Install the GitHub App");
    expect((await screen.findByTestId("install-github-app")).getAttribute("href")).toBe(
      installed.install_url,
    );
  });

  test("while it loads the panel waits; a failure is said, and can be tried again", async () => {
    show({ reach: { data: undefined, error: "", reload: vi.fn() } });
    expect(screen.getByTestId("repos-loading")).toBeTruthy();
    const reload = vi.fn();
    show({ reach: { data: undefined, error: "timeout", reload } });
    await userEvent.click(screen.getByRole("button", { name: "Try Again" }));
    await waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
  });
});
