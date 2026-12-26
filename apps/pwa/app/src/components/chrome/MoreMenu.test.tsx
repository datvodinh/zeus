import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ContextMenuHost } from "../menu/ContextMenu.tsx";
import { MoreMenu } from "./MoreMenu.tsx";

test("the button opens its menu and closes it again; an item hears which button it came from", async () => {
  const rename = vi.fn();
  render(
    <>
      <MoreMenu testId="more" items={[{ label: "Rename", onClick: rename }]} />
      <ContextMenuHost />
    </>,
  );
  const button = screen.getByTestId("more");
  await userEvent.click(button);
  await userEvent.click(button);
  expect(screen.queryByRole("menu")).toBeNull();
  await userEvent.click(button);
  await userEvent.click(screen.getByRole("menuitem", { name: "Rename" }));
  expect(rename).toHaveBeenCalledWith(button);
  expect(screen.queryByRole("menu")).toBeNull();
});
