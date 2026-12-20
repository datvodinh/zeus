import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ComponentProps } from "react";
import { afterEach, describe, expect, test, vi } from "vitest";
import { type Reachable, RepositoryGroup, slugOf } from "./RepositoryGroup.tsx";

describe("slugOf", () => {
  test.each([
    ["Billing web", "billing-web"],
    ["  Pricing   Study!  ", "pricing-study"],
    ["v1.2_final-cut", "v1.2_final-cut"],
    ["Café Ünïcode", "caf-n-code"],
    ["日本語", ""],
    ["", ""],
    ["---", ""],
    ["a/b\\c", "a-b-c"],
    ["A".repeat(300), "a".repeat(300)],
  ])("%j becomes %j", (name, want) => {
    expect(slugOf(name)).toBe(want);
  });
});

const reach: Reachable = {
  app: true,
  repositories: [
    { name: "acme/site", private: true, takenBy: "" },
    { name: "acme/api", private: false, takenBy: "" },
    { name: "other/site", private: true, takenBy: "p9" },
  ],
  owners: ["acme"],
};

function show(over: Partial<ComponentProps<typeof RepositoryGroup>> = {}) {
  const props = {
    reach,
    loaded: true,
    choice: { repo: "", make: false },
    onChoose: vi.fn(),
    owner: "acme",
    onOwner: vi.fn(),
    newName: "billing-web",
    places: (r: string) => (r === "acme/site" ? "On Studio" : ""),
    ...over,
  };
  const view = render(<RepositoryGroup {...props} />);
  return { ...props, ...view };
}

describe("RepositoryGroup", () => {
  test.each([
    ["no answer", undefined],
    ["a broker with no App", { ...reach, app: false }],
  ])("with %s it says the broker has no GitHub App and how it is added, and offers no repository", (_, r) => {
    show({ reach: r });
    expect(screen.getByTestId("no-github-app").textContent).toContain("This broker has no GitHub App.");
    expect(screen.getByTestId("github-app-command").textContent).toContain("mise run configure --github-app");
    expect(screen.queryByTestId("repo")).toBeNull();
    expect(screen.queryByTestId("make-repository")).toBeNull();
  });

  test("a repository another project has cannot be chosen", async () => {
    const { onChoose } = show();
    const taken = screen.getAllByTestId<HTMLButtonElement>("repo")[2];
    expect(taken?.disabled).toBe(true);
    await userEvent.click(taken as HTMLElement);
    expect(onChoose).not.toHaveBeenCalled();
  });

  test.each([
    ["no project name", { newName: "" }],
    ["no owner", { owner: "" }],
  ])("with %s the new repository asks for the name first", (_, over) => {
    show(over);
    expect(screen.getByTestId("make-repository").textContent).toContain("Name the project first");
  });

  test("the owner is asked only when making one and there is more than one owner", async () => {
    const two = { ...reach, owners: ["acme", "labs"] };
    const closed = show({ reach: two });
    expect(screen.queryByLabelText("Owner")).toBeNull();
    closed.unmount();
    const one = show({ choice: { repo: "", make: true } });
    expect(screen.queryByLabelText("Owner")).toBeNull();
    one.unmount();
    const { onOwner } = show({ reach: two, choice: { repo: "", make: true } });
    await userEvent.selectOptions(screen.getByLabelText("Owner"), "labs");
    expect(onOwner).toHaveBeenCalledWith("labs");
  });

  test("an App that reaches nothing keeps its sentence and gives the owner GitHub's install page", async () => {
    vi.stubGlobal("fetch", () =>
      Promise.resolve(
        new Response(
          JSON.stringify({
            configured: true,
            install_url: "https://github.com/apps/x/installations/new",
            installations: 0,
          }),
        ),
      ),
    );
    show({ reach: { ...reach, repositories: [], owners: [] } });
    expect(screen.getByText(/give the App access to it on GitHub/)).toBeTruthy();
    expect((await screen.findByTestId("install-github-app")).getAttribute("href")).toBe(
      "https://github.com/apps/x/installations/new",
    );
  });

  test("with repositories there is no install link", async () => {
    vi.stubGlobal("fetch", () => Promise.resolve(new Response("{}")));
    show();
    await Promise.resolve();
    expect(screen.queryByTestId("install-github-app")).toBeNull();
  });
});

afterEach(() => vi.unstubAllGlobals());
