import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { MachineCard } from "./MachineCard.tsx";

const card = () => screen.getByTestId("machine-card");

test.each([
  ["work", "Idle", "face", "dot"],
  ["idle", "Idle", "face", undefined],
  ["off", "Asleep", "face off", "dot off"],
] as const)("state %s with no screen says %s, with face %j and mark %j", (state, word, face, mark) => {
  render(<MachineCard name="Studio" state={state} subtitle="macOS" />);
  expect(card().querySelector(".face")?.textContent).toBe(word);
  expect(card().querySelector(".face")?.className).toBe(face);
  expect(card().querySelector(".t > span")?.className).toBe(mark);
  expect(card().querySelector(".t > b")?.textContent).toBe("Studio");
});

test("with no screen, the art of its id fills the face, dimmed while asleep", () => {
  render(<MachineCard name="Studio" state="off" subtitle="Asleep" art="m1" />);
  expect(card().querySelector(".face")?.textContent).toBe("");
  expect(card().querySelector(".face.off [data-testid=cover-art]")).toBeTruthy();
});

test("a screen replaces the words on the face", () => {
  render(<MachineCard name="Studio" state="work" subtitle="macOS" screen={<img alt="screen" />} />);
  expect(screen.getByAltText("screen")).toBeTruthy();
  expect(card().querySelector(".face")?.textContent).toBe("");
});

test("shows name and subtitle, marks selection and opens on click", async () => {
  const onClick = vi.fn();
  const { rerender } = render(
    <MachineCard name="Studio" state="idle" subtitle="2 threads" onClick={onClick} />,
  );
  expect(card().querySelector("b")?.textContent).toBe("Studio");
  expect(card().querySelector("small")?.textContent).toBe("2 threads");
  expect(card().className).toBe("mcard");
  rerender(<MachineCard name="Studio" state="idle" subtitle="2 threads" onClick={onClick} selected />);
  expect(card().className).toBe("mcard sel");
  await userEvent.click(card());
  expect(onClick).toHaveBeenCalledTimes(1);
});
