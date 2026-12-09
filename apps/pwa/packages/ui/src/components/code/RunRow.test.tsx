import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { RunRow } from "./RunRow.tsx";

test("shows when the run was and how it ended, and opens on click", async () => {
  const onClick = vi.fn();
  render(<RunRow time="Mon 9:00" result="Done" onClick={onClick} />);
  const row = screen.getByTestId("run-row");
  expect(row.textContent).toBe("Mon 9:00Done");
  expect(row.querySelector(".v")?.textContent).toBe("Done");
  await userEvent.click(row);
  expect(onClick).toHaveBeenCalledTimes(1);
});
