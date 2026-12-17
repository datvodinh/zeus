import { fireEvent, render } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { Sheet } from "./Sheet.tsx";

test("once closed and unmounted, Escape no longer reaches it", () => {
  const onClose = vi.fn();
  const { unmount } = render(
    <Sheet title="t" onClose={onClose}>
      x
    </Sheet>,
  );
  unmount();
  fireEvent.keyDown(window, { key: "Escape" });
  expect(onClose).not.toHaveBeenCalled();
});
