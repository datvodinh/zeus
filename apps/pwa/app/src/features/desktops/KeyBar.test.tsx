import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, expect, test, vi } from "vitest";
import type { Input } from "./control.ts";
import { KeyBar, type Mods } from "./KeyBar.tsx";

afterEach(() => vi.unstubAllGlobals());

function Bar({ send }: { send: (e: Input) => void }) {
  const [mods, setMods] = useState<Mods>({ held: new Set(), locked: new Set() });
  return (
    <>
      <KeyBar mods={mods} onMods={setMods} send={send} />
      <output data-testid="mods">{`${[...mods.held].join(",")}|${[...mods.locked].join(",")}`}</output>
    </>
  );
}

function show() {
  const send = vi.fn();
  render(<Bar send={send} />);
  return { send, user: userEvent.setup(), mods: () => screen.getByTestId("mods").textContent };
}

test.each([
  ["esc", "esc"],
  ["tab", "tab"],
  ["left", "left"],
  ["up", "up"],
  ["down", "down"],
  ["right", "right"],
])("the %s key sends %j", async (id, text) => {
  const { send, user } = show();
  await user.click(screen.getByTestId(`key-${id}`));
  expect(send).toHaveBeenCalledWith({ action: "key", text });
});

test("a tap holds a modifier, another lets it go; a double tap locks it and a tap unlocks", async () => {
  const { user, mods } = show();
  await user.click(screen.getByTestId("key-cmd"));
  expect(mods()).toBe("cmd|");
  expect(screen.getByTestId("key-cmd").getAttribute("aria-pressed")).toBe("true");
  await user.click(screen.getByTestId("key-cmd"));
  expect(mods()).toBe("|");
  await user.dblClick(screen.getByTestId("key-option"));
  expect(mods()).toBe("|option");
  await user.click(screen.getByTestId("key-option"));
  expect(mods()).toBe("|");
});

test("the keyboard comes up at once, and typing, Delete and Return reach the desktop", async () => {
  const { send, user } = show();
  const field = screen.getByTestId("screen-keys");
  expect(document.activeElement).toBe(field);
  await user.type(field, "hi");
  expect(send.mock.calls.map((c) => c[0])).toEqual([
    { action: "type", text: "h" },
    { action: "type", text: "i" },
  ]);
  await user.type(field, "{Backspace}{Enter}{Backspace}");
  expect(send.mock.calls.slice(2).map((c) => c[0])).toEqual([
    { action: "key", text: "backspace" },
    { action: "key", text: "enter" },
    { action: "key", text: "backspace" },
  ]);
});

test("words dropped into the field at once go as one typed run", () => {
  const { send } = show();
  fireEvent.change(screen.getByTestId("screen-keys"), { target: { value: "hello" } });
  expect(send).toHaveBeenCalledWith({ action: "type", text: "hello" });
});

test("a letter the keyboard changes afterwards, as an accent does, is taken back first", () => {
  const { send } = show();
  const field = screen.getByTestId("screen-keys");
  fireEvent.change(field, { target: { value: "viet" } });
  fireEvent.change(field, { target: { value: "việt" } });
  expect(send.mock.calls.slice(1).map((c) => c[0])).toEqual([
    { action: "key", text: "backspace" },
    { action: "key", text: "backspace" },
    { action: "type", text: "ệt" },
  ]);
});

test("Paste sends the clipboard, and nothing when it is empty or refused", async () => {
  const readText = vi
    .fn()
    .mockResolvedValueOnce("secret words")
    .mockResolvedValueOnce("")
    .mockRejectedValueOnce(new Error("no"));
  const { send, user } = show();
  Object.defineProperty(navigator, "clipboard", { value: { readText }, configurable: true });
  const paste = screen.getByTestId("key-paste");
  await user.click(paste);
  await user.click(paste);
  await user.click(paste);
  await Promise.resolve();
  expect(send.mock.calls.map((c) => c[0])).toEqual([{ action: "paste", text: "secret words" }]);
});
