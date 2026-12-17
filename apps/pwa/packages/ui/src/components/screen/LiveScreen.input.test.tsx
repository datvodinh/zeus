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

test("a right click while you drive right-clicks the screen there, not the page's menu", () => {
  const onInput = driven();
  layout(scr().querySelector("img") as Element, [100, 100], { left: 0, top: 0, width: 100, height: 100 });
  const menu = createEvent.contextMenu(scr(), { clientX: 30, clientY: 40 });
  fireEvent(scr(), menu);
  expect(menu.defaultPrevented).toBe(true);
  expect(onInput.mock.calls).toEqual([[{ action: "click", button: "right", x: 30, y: 40 }]]);
});
