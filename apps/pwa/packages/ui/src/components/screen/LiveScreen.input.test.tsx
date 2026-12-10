import { createEvent, fireEvent, render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { LiveScreen } from "./LiveScreen.tsx";

const scr = () => screen.getByTestId("live-screen");

/** Lays the picture out: its own pixel size and the box it is drawn in. */
function layout(
  el: Element,
  natural: [number, number],
  box: { left: number; top: number; width: number; height: number },
) {
  const [w, h] = natural;
  const names =
    el instanceof HTMLVideoElement ? ["videoWidth", "videoHeight"] : ["naturalWidth", "naturalHeight"];
  Object.defineProperty(el, names[0] as string, { value: w, configurable: true });
  Object.defineProperty(el, names[1] as string, { value: h, configurable: true });
  el.getBoundingClientRect = () =>
    ({ ...box, right: box.left + box.width, bottom: box.top + box.height }) as DOMRect;
}

function driven(onInput = vi.fn()) {
  render(<LiveScreen live src="data:x" onInput={onInput} onClick={() => expect.unreachable("driving")} />);
  return onInput;
}

test("while you drive the screen takes keyboard focus", () => {
  driven();
  expect(scr().getAttribute("tabindex")).toBe("0");
});

test.each([
  ["scaled down by half", [1280, 800], { left: 0, top: 0, width: 640, height: 400 }, [320, 200], [640, 400]],
  ["offset in the page", [1280, 800], { left: 100, top: 50, width: 640, height: 400 }, [100, 50], [0, 0]],
  [
    "letterboxed above and below",
    [1000, 500],
    { left: 0, top: 0, width: 500, height: 500 },
    [250, 250],
    [500, 250],
  ],
  [
    "pillarboxed left and right",
    [500, 1000],
    { left: 0, top: 0, width: 500, height: 500 },
    [250, 250],
    [250, 500],
  ],
  ["drawn at its own size", [800, 600], { left: 0, top: 0, width: 800, height: 600 }, [799, 599], [799, 599]],
] as const)("a click on a picture %s lands on the screen's own pixel", (_, natural, box, at, want) => {
  const onInput = driven();
  layout(scr().querySelector("img") as Element, [...natural], box);
  fireEvent.click(scr(), { clientX: at[0], clientY: at[1] });
  expect(onInput.mock.calls).toEqual([[{ action: "click", x: want[0], y: want[1] }]]);
});

test("a click in the letterbox maps outside the screen rather than being clamped", () => {
  const onInput = driven();
  layout(scr().querySelector("img") as Element, [1000, 500], { left: 0, top: 0, width: 500, height: 500 });
  fireEvent.click(scr(), { clientX: 0, clientY: 0 });
  expect(onInput).toHaveBeenCalledWith({ action: "click", x: 0, y: -250 });
});

test("a picture that has not loaded its size yet maps clicks one to one", () => {
  const onInput = driven();
  layout(scr().querySelector("img") as Element, [0, 0], { left: 10, top: 20, width: 0, height: 0 });
  fireEvent.click(scr(), { clientX: 15, clientY: 26 });
  expect(onInput).toHaveBeenCalledWith({ action: "click", x: 5, y: 6 });
});

test("with nothing drawn yet a click is sent at the origin", () => {
  const onInput = vi.fn();
  render(<LiveScreen live={false} onInput={onInput} />);
  fireEvent.click(scr(), { clientX: 40, clientY: 40 });
  expect(onInput).toHaveBeenCalledWith({ action: "click", x: 0, y: 0 });
});

test("clicks on video use the video's own size", () => {
  const onInput = vi.fn();
  vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
  Object.defineProperty(HTMLMediaElement.prototype, "srcObject", { value: null, writable: true });
  render(<LiveScreen live video={{} as MediaStream} onInput={onInput} />);
  layout(screen.getByTestId("live-video"), [1920, 1080], { left: 0, top: 0, width: 960, height: 540 });
  fireEvent.click(scr(), { clientX: 480, clientY: 270 });
  expect(onInput).toHaveBeenCalledWith({ action: "click", x: 960, y: 540 });
});

test.each([
  [120, 3],
  [1, 3],
  [-40, -3],
  [0, 0],
])("a wheel turn of %d scrolls three lines in its direction at the pointer", (deltaY, dy) => {
  const onInput = driven();
  layout(scr().querySelector("img") as Element, [100, 100], { left: 0, top: 0, width: 100, height: 100 });
  fireEvent.wheel(scr(), { clientX: 10, clientY: 20, deltaY });
  expect(onInput).toHaveBeenCalledWith({ action: "scroll", x: 10, y: 20, dy });
});

test("the wheel does nothing when you are not driving", () => {
  const onClick = vi.fn();
  render(<LiveScreen live src="data:x" onClick={onClick} />);
  fireEvent.wheel(scr(), { deltaY: 100 });
  expect(onClick).not.toHaveBeenCalled();
});

test.each([
  ["a", {}, { action: "type", text: "a" }],
  ["A", { shiftKey: true }, { action: "type", text: "A" }],
  [" ", {}, { action: "type", text: " " }],
  ["é", {}, { action: "type", text: "é" }],
  ["Enter", {}, { action: "key", text: "Enter" }],
  ["Backspace", {}, { action: "key", text: "Backspace" }],
  ["ArrowLeft", {}, { action: "key", text: "ArrowLeft" }],
  ["c", { metaKey: true }, { action: "key", text: "c" }],
  ["v", { ctrlKey: true }, { action: "key", text: "v" }],
  ["a", { altKey: true }, { action: "type", text: "a" }],
])("pressing %j with %j is sent as %j", (key, mods, want) => {
  const onInput = driven();
  fireEvent.keyDown(scr(), { key, ...mods });
  expect(onInput.mock.calls).toEqual([[want]]);
});

test("keys you drive with do not also act on the page; when not driving they are left alone", () => {
  driven();
  const taken = createEvent.keyDown(scr(), { key: "Tab" });
  fireEvent(scr(), taken);
  expect(taken.defaultPrevented).toBe(true);
});

test("when you are not driving a key press is left to the page", () => {
  render(<LiveScreen live src="data:x" />);
  const left = createEvent.keyDown(scr(), { key: "Tab" });
  fireEvent(scr(), left);
  expect(left.defaultPrevented).toBe(false);
});

test("a right click while you drive right-clicks the screen there, not the page's menu", () => {
  const onInput = driven();
  layout(scr().querySelector("img") as Element, [100, 100], { left: 0, top: 0, width: 100, height: 100 });
  const menu = createEvent.contextMenu(scr(), { clientX: 30, clientY: 40 });
  fireEvent(scr(), menu);
  expect(menu.defaultPrevented).toBe(true);
  expect(onInput.mock.calls).toEqual([[{ action: "click", button: "right", x: 30, y: 40 }]]);
});

test("when you are not driving a right click is the page's", () => {
  render(<LiveScreen live src="data:x" />);
  const menu = createEvent.contextMenu(scr());
  fireEvent(scr(), menu);
  expect(menu.defaultPrevented).toBe(false);
});
