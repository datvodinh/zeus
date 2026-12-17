import { render, screen } from "@testing-library/react";
import { beforeEach, expect, type Mock, test, vi } from "vitest";
import { LiveScreen } from "./LiveScreen.tsx";

const scr = () => screen.getByTestId("live-screen");
const img = () => scr().querySelector("img");
const stream = (id: string) => ({ id }) as unknown as MediaStream;

let play: Mock<() => Promise<void>>;
let pause: Mock<() => void>;

beforeEach(() => {
  play = vi.fn(() => Promise.resolve());
  pause = vi.fn();
  vi.spyOn(HTMLMediaElement.prototype, "play").mockImplementation(play);
  vi.spyOn(HTMLMediaElement.prototype, "pause").mockImplementation(pause);
  // jsdom's srcObject is not settable to a stand-in stream: a plain data property lets the test read it back.
  Object.defineProperty(HTMLMediaElement.prototype, "srcObject", {
    value: null,
    writable: true,
    configurable: true,
  });
});

test("freezing pauses the video and marks the screen; unfreezing plays again", () => {
  const s = stream("a");
  const { rerender } = render(<LiveScreen live video={s} />);
  expect(scr().hasAttribute("data-frozen")).toBe(false);
  play.mockClear();
  rerender(<LiveScreen live video={s} frozen />);
  expect(pause).toHaveBeenCalledTimes(1);
  expect(scr().getAttribute("data-frozen")).toBe("");
  rerender(<LiveScreen live video={s} />);
  expect(play).toHaveBeenCalledTimes(1);
});

test("unfreezing shows the current frame again", () => {
  const { rerender } = render(<LiveScreen live={false} src="data:one" />);
  rerender(<LiveScreen live={false} src="data:two" frozen />);
  rerender(<LiveScreen live={false} src="data:three" />);
  expect(img()?.getAttribute("src")).toBe("data:three");
});
