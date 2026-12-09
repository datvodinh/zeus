import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { YouMessage } from "./YouMessage.tsx";

test("shows your text, with no quote block when nothing is quoted", () => {
  const { container } = render(<YouMessage text="Ship it" />);
  expect(screen.getByTestId("you-message").textContent).toBe("Ship it");
  expect(container.querySelector(".mequote")).toBeNull();
});

test("the quote sits before the message, outside it", () => {
  const { container } = render(<YouMessage text="Why this line?" quote="main.go 12" />);
  expect([...container.children].map((c) => c.className)).toEqual(["mequote", "me"]);
  expect(container.querySelector(".mequote")?.textContent).toBe("main.go 12");
  expect(screen.getByTestId("you-message").textContent).toBe("Why this line?");
});
