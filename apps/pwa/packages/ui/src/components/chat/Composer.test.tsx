import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { expect, test, vi } from "vitest";
import { Composer } from "./Composer.tsx";

const field = () => screen.getByRole<HTMLTextAreaElement>("textbox");
const send = () => screen.getByRole<HTMLButtonElement>("button", { name: "Send" });

test("the field is named by its placeholder, Message by default", () => {
  const { rerender } = render(<Composer onSend={() => {}} />);
  expect(screen.getByRole("textbox", { name: "Message" }).getAttribute("placeholder")).toBe("Message");
  rerender(<Composer onSend={() => {}} placeholder="Reply to Fix login" />);
  expect(screen.getByRole("textbox", { name: "Reply to Fix login" })).toBeTruthy();
});

test("Send is off until there is something other than spaces to send", async () => {
  render(<Composer onSend={() => {}} />);
  expect(send().disabled).toBe(true);
  await userEvent.type(field(), "   ");
  expect(send().disabled).toBe(true);
  await userEvent.type(field(), "hi");
  expect(send().disabled).toBe(false);
});

test("Enter sends the trimmed text and clears the field", async () => {
  const onSend = vi.fn();
  render(<Composer onSend={onSend} />);
  await userEvent.type(field(), "  ship it  {Enter}");
  expect(onSend.mock.calls).toEqual([["ship it"]]);
  await waitFor(() => expect(field().value).toBe(""));
});

test("a send that rejects keeps the words in the box", async () => {
  const onSend = vi.fn(() => Promise.reject(new Error("refused")));
  render(<Composer onSend={onSend} />);
  await userEvent.type(field(), "ship it{Enter}");
  await waitFor(() => expect(send().disabled).toBe(false));
  expect(onSend).toHaveBeenCalledTimes(1);
  expect(field().value).toBe("ship it");
});

test("Shift+Enter makes a new line and sends nothing", async () => {
  const onSend = vi.fn();
  render(<Composer onSend={onSend} />);
  await userEvent.type(field(), "one{Shift>}{Enter}{/Shift}two");
  expect(onSend).not.toHaveBeenCalled();
  expect(field().value).toBe("one\ntwo");
});

test("the Send button sends too", async () => {
  const onSend = vi.fn();
  render(<Composer onSend={onSend} />);
  await userEvent.type(field(), "hello");
  await userEvent.click(send());
  expect(onSend.mock.calls).toEqual([["hello"]]);
  await waitFor(() => expect(field().value).toBe(""));
});

test("Enter on an empty or blank field sends nothing", async () => {
  const onSend = vi.fn();
  render(<Composer onSend={onSend} />);
  await userEvent.type(field(), "{Enter}   {Enter}");
  expect(onSend).not.toHaveBeenCalled();
});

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

test("a disabled composer cannot be typed in", () => {
  render(<Composer onSend={() => {}} disabled />);
  expect(field().disabled).toBe(true);
  expect(send().disabled).toBe(true);
});

test("what the message is about sits above the text and makes the composer tall", () => {
  const { rerender, container } = render(<Composer onSend={() => {}} />);
  expect(container.querySelector("form")?.className).toBe("composer glass");
  expect(container.querySelector(".cabove")).toBeNull();
  rerender(<Composer onSend={() => {}} above={<span>main.go 12</span>} />);
  expect(container.querySelector("form")?.className).toBe("composer glass tall");
  expect(container.querySelector(".cabove")?.textContent).toBe("main.go 12");
});

test("the accessory sits between the field and Send", () => {
  const { container } = render(
    <Composer onSend={() => {}} accessory={<button type="button">Model</button>} />,
  );
  const order = [...(container.querySelector("form")?.children ?? [])].map(
    (c) => c.getAttribute("aria-label") ?? c.textContent,
  );
  expect(order.slice(-3)).toEqual(["Message", "Model", "Send"]);
});

test("with no speech recognition in the browser there is no mic", () => {
  render(<Composer onSend={() => {}} />);
  expect(screen.queryByTestId("dictate")).toBeNull();
});

test("the screen's plus takes the place of the drawn one, and the tray sits over the text", () => {
  const { container } = render(
    <Composer onSend={() => {}} plus={<button type="button">Add</button>} tray={<span>shot.png</span>} />,
  );
  expect(container.querySelector(".cplus")).toBeNull();
  expect(screen.getByRole("button", { name: "Add" })).toBeTruthy();
  expect(container.querySelector("form")?.className).toBe("composer glass tall");
  expect(container.querySelector(".ctray")?.textContent).toBe("shot.png");
});

test("files ready to go let Send work with no words", async () => {
  const onSend = vi.fn();
  const { rerender } = render(<Composer onSend={onSend} />);
  expect(send().disabled).toBe(true);
  rerender(<Composer onSend={onSend} ready />);
  expect(send().disabled).toBe(false);
  await userEvent.click(send());
  expect(onSend.mock.calls).toEqual([[""]]);
});
