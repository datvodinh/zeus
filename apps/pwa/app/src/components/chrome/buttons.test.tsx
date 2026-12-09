import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ArtifactTabs } from "./ArtifactTabs.tsx";
import { Back } from "./Back.tsx";
import { Gb } from "./Gb.tsx";
import { Mg } from "./Mg.tsx";
import { PhoneTabs } from "./PhoneTabs.tsx";
import { SearchField } from "./SearchField.tsx";
import { Seg } from "./Seg.tsx";

test("Back to an address navigates there; to a function, calls it; its name is the label given", async () => {
  const fn = vi.fn();
  render(
    <>
      <Back to="/p/p1" label="Site" />
      <Back to={fn} />
    </>,
  );
  await userEvent.click(screen.getByRole("button", { name: "Site" }));
  expect(location.pathname).toBe("/p/p1");
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  expect(fn).toHaveBeenCalledTimes(1);
  expect(location.pathname).toBe("/p/p1");
});

test("Gb is an icon button named by its label", async () => {
  const onClick = vi.fn();
  render(<Gb icon="plus" label="New Project" onClick={onClick} testId="np" />);
  const b = screen.getByRole("button", { name: "New Project" });
  expect(b.getAttribute("title")).toBe("New Project");
  expect(b.getAttribute("data-testid")).toBe("np");
  await userEvent.click(b);
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("Mg shows an icon, or the label for text buttons, and says which are pressed", async () => {
  const onClick = vi.fn();
  render(
    <Mg
      items={[
        { icon: "more", label: "More", onClick },
        { icon: "more", label: "All", show: true, on: true },
        { label: "Mine", on: false },
      ]}
    />,
  );
  const [more, all, mine] = screen.getAllByRole("button");
  expect(more?.textContent).toBe("");
  expect(more?.querySelector("svg")).not.toBeNull();
  expect(more?.getAttribute("aria-pressed")).toBeNull();
  expect(all?.textContent).toBe("All");
  expect(all?.getAttribute("aria-pressed")).toBe("true");
  expect(mine?.textContent).toBe("Mine");
  expect(mine?.getAttribute("aria-pressed")).toBe("false");
  await userEvent.click(more as HTMLElement);
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("Seg is a tab list: the value is selected and a click reports the option", async () => {
  const onChange = vi.fn();
  render(<Seg options={["A", "B"] as const} value="B" onChange={onChange} testIds={(v) => `seg-${v}`} />);
  expect(screen.getAllByRole("tab").map((t) => t.getAttribute("aria-selected"))).toEqual(["false", "true"]);
  await userEvent.click(screen.getByTestId("seg-A"));
  expect(onChange).toHaveBeenCalledWith("A");
});

test("ArtifactTabs replaces the address with the project's files or assets page", async () => {
  history.replaceState(null, "", "/p/p1/artifacts/files");
  const before = history.length;
  render(<ArtifactTabs project="p1" on="Files" />);
  expect(screen.getByTestId("artifacts-files").getAttribute("aria-selected")).toBe("true");
  await userEvent.click(screen.getByTestId("artifacts-assets"));
  expect(location.pathname).toBe("/p/p1/artifacts/assets");
  expect(history.length).toBe(before);
});

test("PhoneTabs switches between a project's threads and schedules", async () => {
  render(<PhoneTabs project="p1" on="Threads" />);
  await userEvent.click(screen.getByRole("tab", { name: "Schedules" }));
  expect(location.pathname).toBe("/p/p1/schedules");
});

test("SearchField reports what is typed and is named by its placeholder; it hides in narrow places unless told", async () => {
  const onChange = vi.fn();
  const { rerender } = render(<SearchField value="" onChange={onChange} placeholder="Find" />);
  await userEvent.type(screen.getByRole("textbox", { name: "Find" }), "a");
  expect(onChange).toHaveBeenCalledWith("a");
  expect(document.querySelector("label")?.className).toContain("wide-only");
  rerender(<SearchField value="" onChange={onChange} always />);
  expect(document.querySelector("label")?.className).not.toContain("wide-only");
  expect(screen.getByRole("textbox", { name: "Search" })).toBeTruthy();
});
