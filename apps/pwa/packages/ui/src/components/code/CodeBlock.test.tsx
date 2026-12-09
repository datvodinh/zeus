import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { CodeBlock } from "./CodeBlock.tsx";

const lines = () => [...screen.getByTestId("code-block").querySelectorAll(".ln")] as HTMLElement[];

test("draws one row a line, added and removed ones marked", () => {
  render(
    <CodeBlock
      lines={[
        { text: "+ new", kind: "add" },
        { text: "- old", kind: "del" },
        { text: "same", kind: "plain" },
        { text: "bare" },
      ]}
    />,
  );
  expect(lines().map((l) => l.className)).toEqual(["ln add", "ln del", "ln", "ln"]);
  expect(lines().map((l) => l.textContent)).toEqual(["+ new", "- old", "same", "bare"]);
});

test("an empty line still takes a row's height", () => {
  render(<CodeBlock lines={[{ text: "" }]} />);
  expect(lines()[0]?.textContent).toBe(" ");
});

test("the header shows only when given", () => {
  const { rerender } = render(<CodeBlock lines={[]} />);
  expect(screen.getByTestId("code-block").querySelector(".hd")).toBeNull();
  rerender(<CodeBlock lines={[]} header="main.go" />);
  expect(screen.getByTestId("code-block").querySelector(".hd")?.textContent).toBe("main.go");
});

test("emphasis brightens only the lines that hold the word", () => {
  render(<CodeBlock lines={[{ text: "rm -rf build" }, { text: "ls" }]} emphasis="rm" />);
  expect(lines().map((l) => l.style.color)).toEqual(["var(--l1)", ""]);
});

test("no emphasis brightens nothing", () => {
  render(<CodeBlock lines={[{ text: "rm -rf build" }]} />);
  expect(lines()[0]?.getAttribute("style")).toBeNull();
});
