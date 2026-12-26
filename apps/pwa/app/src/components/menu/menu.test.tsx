import { holdMs } from "@app/ui";
import { act, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import { ContextMenuHost } from "./ContextMenu.tsx";
import { closeMenu, openMenu } from "./menu.ts";
import { useHold } from "./useHold.ts";

function Row({ onPin }: { onPin: () => void }) {
  const hold = useHold(() => ({ items: [{ label: "Pin", onSelect: onPin, testId: "pin" }] }));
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
    expect(document.querySelector(".hole")).toBeNull();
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
    expect(document.querySelector(".hole")).toBeTruthy();
    fireEvent.pointerUp(row);
    fireEvent.click(row);
    expect(tap).not.toHaveBeenCalled();
  });

  test("what the menu is about stays lit while it is open", () => {
    render(
      <>
        <Row onPin={() => {}} />
        <ContextMenuHost />
      </>,
    );
    const row = screen.getByText("Site");
    fireEvent.contextMenu(row, { clientX: 30, clientY: 30 });
    expect("lit" in row.dataset).toBe(true);
    act(() => closeMenu());
    expect("lit" in row.dataset).toBe(false);
  });

  test("the arrows go round, Escape closes it and the button that opened it has the focus again", async () => {
    const from = { current: null as HTMLButtonElement | null };
    render(
      <>
        <button type="button" ref={from}>
          More
        </button>
        <ContextMenuHost />
      </>,
    );
    const items = ["One", "Two"].map((label) => ({ label, onSelect: () => {} }));
    const anchor = (from.current as HTMLElement).getBoundingClientRect();
    act(() => openMenu({ x: 0, y: 0, anchor, touch: false, items, from: from.current as HTMLElement }));
    await userEvent.keyboard("{ArrowUp}");
    expect(document.activeElement?.textContent).toBe("Two");
    await userEvent.keyboard("{ArrowDown}");
    expect(document.activeElement?.textContent).toBe("One");
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByTestId("context-menu")).toBeNull();
    expect(document.activeElement).toBe(from.current);
  });
});
