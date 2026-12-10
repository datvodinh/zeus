import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ControlBar, ControlBarItem, ControlMore } from "./ControlBar.tsx";

test("an item shows its words where they fit, and only an item that is on is pressed", async () => {
  const onClick = vi.fn();
  render(
    <ControlBar>
      <ControlBarItem title="Full Screen" icon="expand" words onClick={onClick} testId="full" />
      <ControlBarItem title="Keyboard" icon="kbd" on onClick={() => {}} testId="keys" />
    </ControlBar>,
  );
  expect(screen.getByTestId("full").textContent).toBe("Full Screen");
  expect(screen.getByTestId("keys").textContent).toBe("");
  expect(screen.getByRole("button", { name: "Keyboard" }).getAttribute("aria-pressed")).toBe("true");
  expect(screen.getByTestId("full").getAttribute("aria-pressed")).toBe("false");
  await userEvent.click(screen.getByTestId("full"));
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("the rail stands beside the picture", () => {
  render(<ControlBar vertical>{null}</ControlBar>);
  expect(screen.getByRole("toolbar").className).toContain("vert");
});

test("More opens Paste and Right Click, and each closes it", async () => {
  const onPaste = vi.fn();
  const onRightClick = vi.fn();
  const user = userEvent.setup();
  render(<ControlMore onPaste={onPaste} onRightClick={onRightClick} />);
  expect(screen.queryByRole("menu")).toBeNull();
  await user.click(screen.getByTestId("control-more"));
  expect(screen.getAllByRole("menuitem").map((m) => m.textContent)).toEqual(["Paste", "Right Click"]);
  await user.click(screen.getByTestId("control-right-click"));
  expect(onRightClick).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("menu")).toBeNull();
  await user.click(screen.getByTestId("control-more"));
  await user.click(screen.getByTestId("control-paste"));
  expect(onPaste).toHaveBeenCalledTimes(1);
});
