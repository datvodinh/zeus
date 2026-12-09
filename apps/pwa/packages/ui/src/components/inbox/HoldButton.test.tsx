import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { HoldButton } from "./HoldButton.tsx";

beforeEach(() => {
  vi.useFakeTimers({
    toFake: [
      "requestAnimationFrame",
      "cancelAnimationFrame",
      "performance",
      "setTimeout",
      "clearTimeout",
      "Date",
    ],
  });
});

afterEach(() => {
  vi.useRealTimers();
});

const button = () => screen.getByTestId<HTMLButtonElement>("hold-to-approve");
const fill = () => (button().querySelector(".f") as HTMLElement).style.width;
function pass(ms: number): void {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
}

test("at rest it shows its label with an empty fill", () => {
  render(<HoldButton onConfirm={() => {}} />);
  expect(button().textContent).toBe("Hold to Approve");
  expect(fill()).toBe("0%");
});

test("holding for the whole time confirms once and fills the bar", () => {
  const onConfirm = vi.fn();
  render(<HoldButton onConfirm={onConfirm} ms={900} />);
  fireEvent.pointerDown(button());
  pass(450);
  expect(button().textContent).toBe("Keep Holding");
  expect(Number.parseFloat(fill())).toBeGreaterThan(30);
  expect(Number.parseFloat(fill())).toBeLessThan(70);
  expect(onConfirm).not.toHaveBeenCalled();
  pass(500);
  expect(onConfirm).toHaveBeenCalledTimes(1);
  expect(fill()).toBe("100%");
  expect(button().textContent).toBe("Hold to Approve");
  pass(2000);
  expect(onConfirm).toHaveBeenCalledTimes(1);
});

test("letting go early cancels: nothing is confirmed and the fill empties", () => {
  const onConfirm = vi.fn();
  render(<HoldButton onConfirm={onConfirm} ms={900} />);
  fireEvent.pointerDown(button());
  pass(600);
  fireEvent.pointerUp(button());
  expect(fill()).toBe("0%");
  expect(button().textContent).toBe("Hold to Approve");
  pass(2000);
  expect(onConfirm).not.toHaveBeenCalled();
});

test("sliding off the button cancels the hold", () => {
  const onConfirm = vi.fn();
  render(<HoldButton onConfirm={onConfirm} ms={900} />);
  fireEvent.pointerDown(button());
  pass(600);
  fireEvent.pointerLeave(button());
  pass(2000);
  expect(onConfirm).not.toHaveBeenCalled();
  expect(fill()).toBe("0%");
});

test("a second hold starts from zero, not from where the first stopped", () => {
  const onConfirm = vi.fn();
  render(<HoldButton onConfirm={onConfirm} ms={900} />);
  fireEvent.pointerDown(button());
  pass(800);
  fireEvent.pointerUp(button());
  fireEvent.pointerDown(button());
  pass(800);
  expect(onConfirm).not.toHaveBeenCalled();
  pass(200);
  expect(onConfirm).toHaveBeenCalledTimes(1);
});

test("the full bar stays for a moment after confirming, then empties", () => {
  render(<HoldButton onConfirm={() => {}} ms={100} />);
  fireEvent.pointerDown(button());
  pass(150);
  fireEvent.pointerUp(button());
  expect(fill()).toBe("100%");
  pass(1100);
  expect(fill()).toBe("100%");
  pass(200);
  expect(fill()).toBe("0%");
});

test.each(["Enter", " "])("holding the %j key confirms, and key repeat does not restart the hold", (key) => {
  const onConfirm = vi.fn();
  render(<HoldButton onConfirm={onConfirm} ms={900} />);
  fireEvent.keyDown(button(), { key });
  pass(500);
  fireEvent.keyDown(button(), { key, repeat: true });
  pass(450);
  expect(onConfirm).toHaveBeenCalledTimes(1);
});

test("releasing the key early cancels, and other keys never start a hold", () => {
  const onConfirm = vi.fn();
  render(<HoldButton onConfirm={onConfirm} ms={900} />);
  fireEvent.keyDown(button(), { key: "Enter" });
  pass(500);
  fireEvent.keyUp(button(), { key: "Enter" });
  pass(2000);
  fireEvent.keyDown(button(), { key: "a" });
  pass(2000);
  expect(onConfirm).not.toHaveBeenCalled();
});

test("disabled never starts a hold from the pointer", () => {
  const onConfirm = vi.fn();
  render(<HoldButton onConfirm={onConfirm} disabled />);
  expect(button().disabled).toBe(true);
  fireEvent.pointerDown(button());
  pass(3000);
  expect(onConfirm).not.toHaveBeenCalled();
  expect(fill()).toBe("0%");
});

test("unmounting mid-hold confirms nothing", () => {
  const onConfirm = vi.fn();
  const { unmount } = render(<HoldButton onConfirm={onConfirm} ms={900} />);
  fireEvent.pointerDown(button());
  pass(300);
  unmount();
  vi.advanceTimersByTime(3000);
  expect(onConfirm).not.toHaveBeenCalled();
});

test("takes its own label and hold time", () => {
  const onConfirm = vi.fn();
  render(<HoldButton label="Hold to Merge" ms={200} onConfirm={onConfirm} />);
  expect(button().textContent).toBe("Hold to Merge");
  fireEvent.pointerDown(button());
  pass(150);
  expect(onConfirm).not.toHaveBeenCalled();
  pass(100);
  expect(onConfirm).toHaveBeenCalledTimes(1);
});
