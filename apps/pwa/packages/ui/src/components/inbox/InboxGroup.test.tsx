import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { InboxGroup } from "./InboxGroup.tsx";

test.each([
  ["Needs You", "inbox-group-needs-you"],
  ["Sign Ins  Waiting", "inbox-group-sign-ins--waiting"],
  ["Decided", "inbox-group-decided"],
])("the group titled %j is found as %s", (title, id) => {
  render(<InboxGroup title={title}>rows</InboxGroup>);
  expect(screen.getByTestId(id).querySelector(".igrp")?.textContent).toBe("rows");
  expect(screen.getByTestId(id).querySelector(".ihd")?.textContent).toBe(title);
});

test("Approve All shows only with a handler, and calls it", async () => {
  const onApproveAll = vi.fn();
  const { rerender } = render(<InboxGroup title="Needs You">rows</InboxGroup>);
  expect(screen.queryByRole("button")).toBeNull();
  rerender(
    <InboxGroup title="Needs You" onApproveAll={onApproveAll}>
      rows
    </InboxGroup>,
  );
  await userEvent.click(screen.getByRole("button", { name: "Approve All" }));
  expect(onApproveAll).toHaveBeenCalledTimes(1);
});
