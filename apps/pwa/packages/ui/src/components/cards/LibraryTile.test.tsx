import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { LibraryTile } from "./LibraryTile.tsx";

const face = () => screen.getByTestId("library-tile").querySelector(".face") as HTMLElement;

test.each([
  ["report.pdf", "file", "PDF"],
  ["archive.tar.gz", "file", "GZ"],
  ["page.jpeg2000", "file", "JPEG"],
  ["README", "file", "READ"],
  ["Fix login #7", "pr", "PR"],
  ["notes.pr", "pr", "PR"],
])("%s of kind %s is faced with %s", (name, kind, label) => {
  render(<LibraryTile name={name} kind={kind} thread="Fix login" />);
  expect(face().textContent).toBe(label);
});

test("a preview replaces the label with the picture", () => {
  render(<LibraryTile name="shot.png" kind="image" thread="t" preview="/v1/blob/1" />);
  expect(face().querySelector("img")?.getAttribute("src")).toBe("/v1/blob/1");
  expect(face().textContent).toBe("");
});

test("shows the name and the thread it came from, and opens on click", async () => {
  const onClick = vi.fn();
  render(<LibraryTile name="report.pdf" kind="file" thread="Quarterly numbers" onClick={onClick} />);
  const tile = screen.getByRole("button", { name: /report\.pdf/ });
  expect(tile.querySelector("small")?.textContent).toBe("Quarterly numbers");
  await userEvent.click(tile);
  expect(onClick).toHaveBeenCalledTimes(1);
});
