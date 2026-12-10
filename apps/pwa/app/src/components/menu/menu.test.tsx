import { act, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import { ContextMenuHost, place } from "./ContextMenu.tsx";
import { closeMenu, type MenuSpec } from "./menu.ts";
import { holdMs, useHold } from "./useHold.ts";

const rect = (left: number, top: number, width: number, height: number) =>
  ({ left, top, width, height, right: left + width, bottom: top + height }) as DOMRect;

const spec = (over: Partial<MenuSpec>): MenuSpec => ({
  x: 0,
  y: 0,
  anchor: rect(0, 0, 0, 0),
  touch: false,
  items: [],
  ...over,
});

describe("place", () => {
  test("a click opens it at the pointer, flipped to stay inside the window", () => {
    expect(place(spec({ x: 100, y: 100 }), 200, 150, 1000, 800)).toEqual({ left: 100, top: 100 });
    expect(place(spec({ x: 900, y: 700 }), 200, 150, 1000, 800)).toEqual({ left: 700, top: 550 });
  });

  test("a hold opens it under what was held, on that side, or over it when there is no room below", () => {
    const right = rect(200, 100, 170, 60);
    expect(place(spec({ touch: true, anchor: right }), 250, 300, 390, 844)).toEqual({ left: 120, top: 168 });
    const low = rect(20, 700, 200, 60);
    expect(place(spec({ touch: true, anchor: low }), 250, 300, 390, 844)).toEqual({ left: 20, top: 392 });
  });
});

function Row({ onPin }: { onPin: () => void }) {
  const hold = useHold(() => ({ items: [{ label: "Pin", icon: "pin", onSelect: onPin, testId: "pin" }] }));
  return (
    <button type="button" {...hold} onClick={() => onPin()}>
      Site
    </button>
  );
}

afterEach(() => {
  act(() => closeMenu());
  vi.useRealTimers();
});

describe("the glass menu", () => {
  test("a right-click opens it with no dim; an item runs and closes it; a click outside closes it", async () => {
    const pin = vi.fn();
    render(
      <>
        <Row onPin={() => {}} />
        <ContextMenuHost />
      </>,
    );
    fireEvent.contextMenu(screen.getByText("Site"), { clientX: 30, clientY: 30 });
    expect(screen.getByTestId("context-menu")).toBeTruthy();
    expect(document.querySelector(".cmenu-hole")).toBeNull();
    // The outside listener starts a tick later, so the right-click that opened it does not close it.
    await act(() => new Promise((r) => setTimeout(r, 0)));
    fireEvent.pointerDown(document.body);
    expect(screen.queryByTestId("context-menu")).toBeNull();
    render(<Row onPin={pin} />);
    fireEvent.contextMenu(screen.getAllByText("Site")[1] as HTMLElement);
    await userEvent.click(screen.getByTestId("pin"));
    expect(pin).toHaveBeenCalledOnce();
    expect(screen.queryByTestId("context-menu")).toBeNull();
  });

  test("a finger held still opens it over a dim with a hole for what was held, and the lift is not a tap", () => {
    vi.useFakeTimers();
    const tap = vi.fn();
    render(
      <>
        <Row onPin={tap} />
        <ContextMenuHost />
      </>,
    );
    const row = screen.getByText("Site");
    fireEvent.pointerDown(row, { pointerType: "touch", clientX: 10, clientY: 10 });
    act(() => {
      vi.advanceTimersByTime(holdMs);
    });
    expect(screen.getByTestId("context-menu")).toBeTruthy();
    expect(document.querySelector(".cmenu-hole")).toBeTruthy();
    fireEvent.pointerUp(row);
    fireEvent.click(row);
    expect(tap).not.toHaveBeenCalled();
  });

  test("a tap on the menu right after a lift that made no click runs the item", () => {
    vi.useFakeTimers();
    const pin = vi.fn();
    render(
      <>
        <Row onPin={pin} />
        <ContextMenuHost />
      </>,
    );
    const row = screen.getByText("Site");
    fireEvent.pointerDown(row, { pointerType: "touch", clientX: 10, clientY: 10 });
    act(() => {
      vi.advanceTimersByTime(holdMs);
    });
    fireEvent.pointerUp(row);
    act(() => {
      vi.advanceTimersByTime(100);
    });
    fireEvent.click(screen.getByTestId("pin"));
    expect(pin).toHaveBeenCalledOnce();
    expect(screen.queryByTestId("context-menu")).toBeNull();
  });

  test("a finger that moves is a scroll, not a hold", () => {
    vi.useFakeTimers();
    render(
      <>
        <Row onPin={() => {}} />
        <ContextMenuHost />
      </>,
    );
    const row = screen.getByText("Site");
    fireEvent.pointerDown(row, { pointerType: "touch", clientX: 10, clientY: 10 });
    fireEvent.pointerMove(row, { pointerType: "touch", clientX: 10, clientY: 40 });
    act(() => {
      vi.advanceTimersByTime(holdMs);
    });
    expect(screen.queryByTestId("context-menu")).toBeNull();
  });
});
