import { holdMs } from "@app/ui";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import * as fc from "fast-check";
import { afterEach, expect, test, vi } from "vitest";
import { ContextMenuHost } from "./ContextMenu.tsx";
import { closeMenu } from "./menu.ts";
import { useHold } from "./useHold.ts";

function Row({ onTap, onItem }: { onTap: () => void; onItem: (label: string) => void }) {
  const hold = useHold(() => ({
    items: ["Reply", "Copy", "Delete"].map((label) => ({
      label,
      onSelect: () => onItem(label),
      testId: label,
    })),
  }));
  return (
    <button type="button" {...hold} onClick={onTap}>
      Message
    </button>
  );
}

afterEach(() => {
  act(() => closeMenu());
  vi.useRealTimers();
});

// Bug: a tap on Reply within 600 ms of the menu opening was swallowed (actions.phone.spec.ts), and a lift more than
// 600 ms after it opened tapped what was held. Fix: only the lift's click is swallowed, timed from the lift, never the menu's.
test("after a hold, a tap on the menu runs its item and the lift never taps what was held", () => {
  // Property: whatever the wait before the lift and before the tap, and whether the lift clicks, the item runs once.
  fc.assert(
    fc.property(
      fc.integer({ min: 0, max: 1200 }),
      fc.integer({ min: 0, max: 1200 }),
      fc.boolean(),
      fc.constantFrom("Reply", "Copy", "Delete"),
      (lift, wait, clicks, item) => {
        vi.useFakeTimers();
        try {
          const onTap = vi.fn();
          const onItem = vi.fn();
          render(
            <>
              <Row onTap={onTap} onItem={onItem} />
              <ContextMenuHost />
            </>,
          );
          const row = screen.getByText("Message");
          fireEvent.pointerDown(row, { pointerType: "touch", clientX: 10, clientY: 10 });
          act(() => {
            vi.advanceTimersByTime(holdMs + lift);
          });
          fireEvent.pointerUp(row);
          if (clicks) fireEvent.click(row);
          act(() => {
            vi.advanceTimersByTime(wait);
          });
          fireEvent.click(screen.getByTestId(item));
          expect(onItem.mock.calls).toEqual([[item]]);
          expect(onTap).not.toHaveBeenCalled();
        } finally {
          act(() => closeMenu());
          cleanup();
          vi.useRealTimers();
        }
      },
    ),
    { numRuns: 60 },
  );
});
