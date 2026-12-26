import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { expect, test, vi } from "vitest";
import { Composer } from "./Composer.tsx";

const field = () => screen.getByRole<HTMLTextAreaElement>("textbox");
const send = () => screen.getByRole<HTMLButtonElement>("button", { name: "Send" });

test("while a send is in flight Send is off and a second Enter does not send again", async () => {
  const finish: (() => void)[] = [];
  const onSend = vi.fn(
    () =>
      new Promise<void>((r) => {
        finish.push(r);
      }),
  );
  render(<Composer onSend={onSend} />);
  await userEvent.type(field(), "once{Enter}");
  expect(send().disabled).toBe(true);
  expect(field().value).toBe("once");
  await userEvent.type(field(), "{Enter}");
  fireEvent.submit(field().form as HTMLFormElement);
  expect(onSend).toHaveBeenCalledTimes(1);
  finish[0]?.();
  await waitFor(() => expect(field().value).toBe(""));
});

test("words typed while a send is in flight stay in the box when it lands", async () => {
  const finish: (() => void)[] = [];
  const onSend = vi.fn(
    () =>
      new Promise<void>((r) => {
        finish.push(r);
      }),
  );
  function Box() {
    const [text, setText] = useState("");
    return <Composer onSend={onSend} text={text} onText={setText} />;
  }
  render(<Box />);
  await userEvent.type(field(), "Note 16{Enter}");
  await userEvent.clear(field());
  await userEvent.type(field(), "Note 17");
  finish[0]?.();
  await waitFor(() => expect(send().disabled).toBe(false));
  expect(field().value).toBe("Note 17");
});

test("on a phone the box takes a second row for the model while you write in it, and one row after", async () => {
  render(<Composer onSend={() => {}} grows accessory={<button type="button">Opus</button>} />);
  const line = field().parentElement as HTMLElement;
  expect(line.className).toBe("line bare grows");
  await userEvent.click(field());
  expect(line.classList.contains("tall")).toBe(true);
  expect(send().disabled).toBe(true);
  await userEvent.click(screen.getByRole("button", { name: "Opus" }));
  expect(document.activeElement).toBe(field());
  expect(line.classList.contains("tall")).toBe(true);
  field().blur();
  await waitFor(() => expect(line.classList.contains("tall")).toBe(false));
});

test("a box without a model stays one row", async () => {
  render(<Composer onSend={() => {}} grows />);
  await userEvent.click(field());
  expect(field().parentElement?.classList.contains("tall")).toBe(false);
});
