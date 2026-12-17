import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { RunLog } from "./RunLog.tsx";

test("Run Again shows only with a handler, and calls it", async () => {
  const onRunAgain = vi.fn();
  const { rerender } = render(<RunLog title="t" status="s" lines={[]} />);
  expect(screen.queryByRole("button")).toBeNull();
  rerender(<RunLog title="t" status="s" lines={[]} onRunAgain={onRunAgain} />);
  await userEvent.click(screen.getByRole("button", { name: "Run Again" }));
  expect(onRunAgain).toHaveBeenCalledTimes(1);
});
