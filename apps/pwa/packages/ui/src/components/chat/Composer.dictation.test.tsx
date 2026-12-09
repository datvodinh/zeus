import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { Composer } from "./Composer.tsx";

type Result = { results: { transcript: string }[][]; resultIndex: number };

class FakeRecognition {
  static made: FakeRecognition[] = [];
  continuous = false;
  interimResults = true;
  onresult: ((e: Result) => void) | null = null;
  onend: (() => void) | null = null;
  start = vi.fn();
  stop = vi.fn(() => this.onend?.());
  constructor() {
    FakeRecognition.made.push(this);
  }
  hear(words: string[], resultIndex = 0) {
    this.onresult?.({ results: words.map((transcript) => [{ transcript }]), resultIndex });
  }
}

const last = () => FakeRecognition.made.at(-1) as FakeRecognition;
const field = () => screen.getByRole<HTMLTextAreaElement>("textbox");
const mic = () => screen.getByTestId("dictate");

beforeEach(() => {
  FakeRecognition.made = [];
  vi.stubGlobal("SpeechRecognition", FakeRecognition);
});

test("the mic starts continuous recognition of final results and shows as pressed", async () => {
  render(<Composer onSend={() => {}} />);
  expect(mic().getAttribute("aria-label")).toBe("Dictate");
  expect(mic().getAttribute("aria-pressed")).toBe("false");
  await userEvent.click(mic());
  expect(last().start).toHaveBeenCalledTimes(1);
  expect(last().continuous).toBe(true);
  expect(last().interimResults).toBe(false);
  expect(mic().getAttribute("aria-label")).toBe("Stop Dictation");
  expect(mic().getAttribute("aria-pressed")).toBe("true");
  expect(mic().className).toBe("cmic on");
});

test("heard words fill an empty field and join a draft with one space", async () => {
  render(<Composer onSend={() => {}} />);
  await userEvent.click(mic());
  act(() => last().hear(["  hello there "]));
  expect(field().value).toBe("hello there");
  act(() => last().hear(["hello there", "second part"], 1));
  expect(field().value).toBe("hello there second part");
});

test("words join a typed draft after its trailing spaces are dropped", async () => {
  render(<Composer onSend={() => {}} />);
  await userEvent.type(field(), "note:   ");
  await userEvent.click(mic());
  act(() => last().hear(["buy milk"]));
  expect(field().value).toBe("note: buy milk");
});

test("an empty or missing result changes nothing", async () => {
  render(<Composer onSend={() => {}} />);
  await userEvent.type(field(), "draft");
  await userEvent.click(mic());
  act(() => last().hear(["   "]));
  act(() => last().onresult?.({ results: [[]], resultIndex: 0 }));
  act(() => last().onresult?.({ results: [], resultIndex: 3 }));
  expect(field().value).toBe("draft");
});

test("a second press stops the recognition in progress instead of starting another", async () => {
  render(<Composer onSend={() => {}} />);
  await userEvent.click(mic());
  await userEvent.click(mic());
  expect(FakeRecognition.made).toHaveLength(1);
  expect(last().stop).toHaveBeenCalledTimes(1);
  expect(mic().getAttribute("aria-pressed")).toBe("false");
  expect(mic().getAttribute("aria-label")).toBe("Dictate");
});

test("when the browser ends recognition on its own the mic goes back, and the next press starts anew", async () => {
  render(<Composer onSend={() => {}} />);
  await userEvent.click(mic());
  act(() => last().onend?.());
  expect(mic().getAttribute("aria-pressed")).toBe("false");
  await userEvent.click(mic());
  expect(FakeRecognition.made).toHaveLength(2);
  expect(mic().getAttribute("aria-pressed")).toBe("true");
});

test("the prefixed webkit recognition is used where it is the only one", async () => {
  vi.stubGlobal("SpeechRecognition", undefined);
  vi.stubGlobal("webkitSpeechRecognition", FakeRecognition);
  render(<Composer onSend={() => {}} />);
  await userEvent.click(mic());
  expect(last().start).toHaveBeenCalledTimes(1);
});

test("dictated words are sent like typed ones", async () => {
  const onSend = vi.fn();
  render(<Composer onSend={onSend} />);
  await userEvent.click(mic());
  act(() => last().hear(["run the tests"]));
  await userEvent.click(screen.getByRole("button", { name: "Send" }));
  expect(onSend.mock.calls).toEqual([["run the tests"]]);
});
