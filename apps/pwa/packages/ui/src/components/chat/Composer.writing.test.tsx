import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { Composer } from "./Composer.tsx";

const field = () => screen.getByRole<HTMLTextAreaElement>("textbox");
const bar = () => field().closest("form") as HTMLFormElement;
const writing = () => bar().classList.contains("writing");

test("the bar is at rest until you write in it", async () => {
  render(<Composer onSend={() => {}} />);
  expect(writing()).toBe(false);
  await userEvent.click(field());
  expect(writing()).toBe(true);
});

test("a touch outside puts the bar at rest, drops the focus and keeps the draft", async () => {
  render(
    <>
      <p>a message</p>
      <Composer onSend={() => {}} />
    </>,
  );
  await userEvent.type(field(), "a draft");
  expect(document.activeElement).toBe(field());
  fireEvent.pointerDown(screen.getByText("a message"));
  expect(writing()).toBe(false);
  expect(document.activeElement).not.toBe(field());
  expect(field().value).toBe("a draft");
});

test("a touch inside the bar keeps you writing", async () => {
  render(<Composer onSend={() => {}} accessory={<button type="button">Model</button>} />);
  await userEvent.type(field(), "a draft");
  fireEvent.pointerDown(screen.getByRole("button", { name: "Model" }));
  fireEvent.pointerDown(screen.getByRole("button", { name: "Send" }));
  expect(writing()).toBe(true);
});

test("the shade behind the bar is drawn for no one to read", () => {
  const { container } = render(<Composer onSend={() => {}} />);
  const shade = container.querySelector(".cshade");
  expect(shade?.getAttribute("aria-hidden")).toBe("true");
  expect(shade?.nextElementSibling).toBe(bar());
});
