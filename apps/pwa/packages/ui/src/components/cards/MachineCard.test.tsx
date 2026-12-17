import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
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
