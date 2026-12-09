import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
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

test("with no picture it shows the placeholder", () => {
  render(<LiveScreen live={false} placeholder="Asleep" />);
  expect(img()).toBeNull();
  expect(scr().querySelector(".over")?.textContent).toBe("Asleep");
});

test("a frame is drawn as an undraggable image", () => {
  render(<LiveScreen live={false} src="data:image/jpeg;base64,AA" placeholder="Asleep" />);
  expect(img()?.getAttribute("src")).toBe("data:image/jpeg;base64,AA");
  expect(img()?.getAttribute("draggable")).toBe("false");
  expect(scr().querySelector(".over")).toBeNull();
});

test("the LIVE badge and the caption show only when set", () => {
  const { rerender } = render(<LiveScreen live={false} />);
  expect(scr().querySelector(".live")).toBeNull();
  expect(scr().querySelector(".cap")).toBeNull();
  rerender(<LiveScreen live caption="Agent is typing" />);
  expect(scr().querySelector(".live")?.textContent.trim()).toBe("LIVE");
  expect(scr().querySelector(".cap")?.textContent).toBe("Agent is typing");
});

test("driving and the caller's class join the screen's class", () => {
  render(<LiveScreen live={false} driving className="big" style={{ height: 10 }} />);
  expect(scr().className).toBe("scr drive big");
  expect(scr().style.height).toBe("10px");
});

test("video is shown instead of the image and carries the stream", () => {
  const s = stream("a");
  render(<LiveScreen live src="data:x" video={s} />);
  const v = screen.getByTestId<HTMLVideoElement>("live-video");
  expect(img()).toBeNull();
  expect(v.srcObject).toBe(s);
  expect(v.muted).toBe(true);
  expect(play).toHaveBeenCalled();
});

test("a new stream replaces the old one on the same video element", () => {
  const { rerender } = render(<LiveScreen live video={stream("a")} />);
  const b = stream("b");
  rerender(<LiveScreen live video={b} />);
  expect(screen.getByTestId<HTMLVideoElement>("live-video").srcObject).toBe(b);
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

test("a video that refuses to play does not break the screen", () => {
  play.mockImplementation(() => Promise.reject(new Error("NotAllowedError")));
  render(<LiveScreen live video={stream("a")} />);
  expect(screen.getByTestId("live-video")).toBeTruthy();
});

test("a frozen screen keeps its last picture when newer frames or none arrive", () => {
  const { rerender } = render(<LiveScreen live={false} src="data:one" />);
  rerender(<LiveScreen live={false} src="data:two" frozen />);
  expect(img()?.getAttribute("src")).toBe("data:one");
  rerender(<LiveScreen live={false} src={null} frozen />);
  expect(img()?.getAttribute("src")).toBe("data:one");
});

test("unfreezing shows the current frame again", () => {
  const { rerender } = render(<LiveScreen live={false} src="data:one" />);
  rerender(<LiveScreen live={false} src="data:two" frozen />);
  rerender(<LiveScreen live={false} src="data:three" />);
  expect(img()?.getAttribute("src")).toBe("data:three");
});

test("a screen frozen before any picture takes the first frame that comes, then holds it", () => {
  const { rerender } = render(<LiveScreen live={false} frozen placeholder="Asleep" />);
  expect(scr().querySelector(".over")?.textContent).toBe("Asleep");
  rerender(<LiveScreen live={false} frozen src="data:first" />);
  expect(img()?.getAttribute("src")).toBe("data:first");
  rerender(<LiveScreen live={false} frozen src="data:second" />);
  expect(img()?.getAttribute("src")).toBe("data:first");
});

test("when you are not driving, a click opens the screen and it takes no keyboard focus", async () => {
  const onClick = vi.fn();
  render(<LiveScreen live={false} src="data:x" onClick={onClick} />);
  expect(scr().hasAttribute("tabindex")).toBe(false);
  await userEvent.click(scr());
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("a click with neither handler does nothing", async () => {
  render(<LiveScreen live={false} />);
  await userEvent.click(scr());
  expect(scr()).toBeTruthy();
});
