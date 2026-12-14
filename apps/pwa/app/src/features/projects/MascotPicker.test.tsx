import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { renderScreen } from "../../test/render.tsx";
import { MascotPicker } from "./MascotPicker.tsx";

test("twelve busts with their names and three fills; the chosen ones are pressed", () => {
  renderScreen(<MascotPicker look="chef" tone="2" onLook={() => {}} onTone={() => {}} />);
  const looks = screen.getAllByRole("button").filter((b) => !b.dataset.testid?.startsWith("mascot-fill"));
  expect(looks).toHaveLength(12);
  expect(looks[0]?.textContent).toBe("Classic");
  expect(screen.getByTestId("mascot-chef").getAttribute("aria-pressed")).toBe("true");
  expect(screen.getByTestId("mascot-cap").getAttribute("aria-pressed")).toBe("false");
  expect(screen.getByTestId("mascot-fill-2").getAttribute("aria-pressed")).toBe("true");
  expect(screen.getByTestId("mascot-fill-2").querySelector(".avatar.tone-2")).toBeTruthy();
});

test("a bust picks its look and a circle its fill", async () => {
  const onLook = vi.fn();
  const onTone = vi.fn();
  renderScreen(<MascotPicker look="classic" tone="1" onLook={onLook} onTone={onTone} />);
  await userEvent.click(screen.getByRole("button", { name: "Party hat" }));
  await userEvent.click(screen.getByRole("button", { name: "Fill 3" }));
  expect(onLook).toHaveBeenCalledWith("party-hat");
  expect(onTone).toHaveBeenCalledWith("3");
});

test("each ring is a box of its own, so a fill's ring is a circle and not two brackets", () => {
  renderScreen(<MascotPicker look="classic" tone="2" onLook={() => {}} onTone={() => {}} />);
  const fill = screen.getByTestId("mascot-fill-2").firstElementChild as HTMLElement;
  expect(fill.style.display).toBe("inline-flex");
  const bust = screen.getByTestId("mascot-classic").firstElementChild as HTMLElement;
  expect(bust.style.display).toBe("inline-flex");
});
