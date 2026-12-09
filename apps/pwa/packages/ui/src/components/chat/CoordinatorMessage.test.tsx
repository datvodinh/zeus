import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { CoordinatorMessage } from "./CoordinatorMessage.tsx";

const msg = () => screen.getByTestId("coordinator-message");

test("is from the Coordinator by default, with the time, the text and what hangs under it", () => {
  render(
    <CoordinatorMessage time="9:41" text="Started two threads">
      <span data-testid="chip" />
    </CoordinatorMessage>,
  );
  expect(msg().querySelector(".who")?.textContent).toBe("Coordinator 9:41");
  expect(msg().querySelector(".ctext")?.textContent).toBe("Started two threads");
  expect(screen.getByTestId("chip")).toBeTruthy();
});

test("takes another sender's name", () => {
  render(<CoordinatorMessage time="9:41" text="hi" who="Fix login" />);
  expect(msg().querySelector(".who b")?.textContent).toBe("Fix login");
});

test("an empty text draws no text block", () => {
  render(<CoordinatorMessage time="9:41" text="" />);
  expect(msg().querySelector(".ctext")).toBeNull();
});
