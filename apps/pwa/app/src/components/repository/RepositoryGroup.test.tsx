import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ComponentProps } from "react";
import { describe, expect, test, vi } from "vitest";
import { RepoCell } from "./RepoCell.tsx";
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
const lines = () =>
  screen.getAllByTestId("repo").map((r) => [...r.querySelectorAll(".col > span")].map((s) => s.textContent));

describe("RepositoryGroup", () => {
  test("draws nothing until the list is loaded", () => {
    expect(show({ loaded: false }).container.firstChild).toBeNull();
  });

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

  test("each repository shows its short name, its visibility and where it is checked out", () => {
    show();
    expect(lines()).toEqual([
      ["acme/site", "Private · On Studio"],
      ["api", "Public"],
      ["other/site", "Used by another project"],
    ]);
  });

  test("a repository another project has cannot be chosen", async () => {
    const { onChoose } = show();
    const taken = screen.getAllByTestId<HTMLButtonElement>("repo")[2];
    expect(taken?.disabled).toBe(true);
    await userEvent.click(taken as HTMLElement);
    expect(onChoose).not.toHaveBeenCalled();
  });

  test("choosing a repository reports it; the chosen one is checked", async () => {
    const { onChoose } = show({ choice: { repo: "acme/api", make: false } });
    expect(screen.getAllByTestId("repo").map((r) => r.getAttribute("aria-checked"))).toEqual([
      "false",
      "true",
      "false",
    ]);
    await userEvent.click(screen.getAllByTestId("repo")[0] as HTMLElement);
    expect(onChoose).toHaveBeenCalledWith({ repo: "acme/site", make: false });
  });

  test("making a new one names what the App would make, and unchecks the rest", async () => {
    const { onChoose } = show({ choice: { repo: "acme/api", make: true } });
    const make = screen.getByTestId("make-repository");
    expect(make.textContent).toContain("acme/billing-web, made by the GitHub App");
    expect(make.getAttribute("aria-checked")).toBe("true");
    expect(screen.getAllByTestId("repo").every((r) => r.getAttribute("aria-checked") === "false")).toBe(true);
    await userEvent.click(make);
    expect(onChoose).toHaveBeenCalledWith({ repo: "", make: true });
  });

  test.each([
    ["no project name", { newName: "" }],
    ["no owner", { owner: "" }],
  ])("with %s the new repository asks for the name first", (_, over) => {
    show(over);
    expect(screen.getByTestId("make-repository").textContent).toContain("Name the project first");
  });

  test("with no organization the App is on, a new repository is not offered", () => {
    show({ reach: { ...reach, owners: [] } });
    expect(screen.queryByTestId("make-repository")).toBeNull();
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
});

describe("RepoCell", () => {
  test("is a radio that reports a press, under the test id given", async () => {
    const onClick = vi.fn();
    render(<RepoCell name="site" places="Private" on={false} onClick={onClick} testId="r" />);
    const cell = screen.getByRole("radio", { name: /site/ });
    expect(cell.getAttribute("data-testid")).toBe("r");
    await userEvent.click(cell);
    expect(onClick).toHaveBeenCalledTimes(1);
  });
});
