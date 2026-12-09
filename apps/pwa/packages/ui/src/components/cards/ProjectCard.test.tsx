import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ProjectCard } from "./ProjectCard.tsx";

const card = () => screen.getByTestId("project-card");
const frames = () => [...card().querySelectorAll(".strip .scr")].map((f) => f.textContent);

test("shows the name and status, with a badge only when something needs you", () => {
  const { rerender } = render(<ProjectCard name="Site" status="2 working" needsYou={0} strip={[]} />);
  expect(card().querySelector("b")?.textContent).toBe("Site");
  expect(card().querySelector("small")?.textContent).toBe("2 working");
  expect(card().querySelector(".badge")).toBeNull();
  rerender(<ProjectCard name="Site" status="2 working" needsYou={3} strip={[]} />);
  expect(card().querySelector(".badge")?.textContent).toBe("3");
});

test("the strip always has three frames: the first three given, the rest empty", () => {
  const { rerender } = render(<ProjectCard name="Site" status="" needsYou={0} strip={["a"]} />);
  expect(frames()).toEqual(["a", "", ""]);
  rerender(<ProjectCard name="Site" status="" needsYou={0} strip={["a", "b", "c", "d"]} />);
  expect(frames()).toEqual(["a", "b", "c"]);
});

test("opens on click", async () => {
  const onClick = vi.fn();
  render(<ProjectCard name="Site" status="" needsYou={0} strip={[]} onClick={onClick} />);
  await userEvent.click(card());
  expect(onClick).toHaveBeenCalledTimes(1);
});
