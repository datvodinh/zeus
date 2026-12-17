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
