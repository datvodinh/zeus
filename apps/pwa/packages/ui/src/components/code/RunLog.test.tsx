import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { RunLog } from "./RunLog.tsx";

test("shows the title, the status and the lines joined as one log", () => {
  render(<RunLog title="Nightly" status="Failed after 2m" lines={["one", "two", ""]} />);
  const log = screen.getByTestId("run-log");
  expect(log.querySelector("b")?.textContent).toBe("Nightly");
  expect(log.querySelector("small")?.textContent).toBe("Failed after 2m");
  expect(log.querySelector("pre")?.textContent).toBe("one\ntwo\n");
});

test("Run Again shows only with a handler, and calls it", async () => {
  const onRunAgain = vi.fn();
  const { rerender } = render(<RunLog title="t" status="s" lines={[]} />);
  expect(screen.queryByRole("button")).toBeNull();
  rerender(<RunLog title="t" status="s" lines={[]} onRunAgain={onRunAgain} />);
  await userEvent.click(screen.getByRole("button", { name: "Run Again" }));
  expect(onRunAgain).toHaveBeenCalledTimes(1);
});
