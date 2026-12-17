import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { Composer } from "./Composer.tsx";

const field = () => screen.getByRole<HTMLTextAreaElement>("textbox");
const bar = () => field().closest("form") as HTMLFormElement;
const writing = () => bar().classList.contains("writing");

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
