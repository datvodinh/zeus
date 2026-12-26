import { autoHats, glassColors, type Look } from "@app/ui";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { expect, test } from "vitest";
import { freshLook } from "./fresh.ts";
import { LookPicker } from "./LookPicker.tsx";

test("a new project takes the hat, the color and the item the fewest projects have", () => {
  const worn: { id: string; avatar: string }[] = [];
  for (let i = 0; i < autoHats.length; i++) {
    const l = freshLook(worn, i * 7);
    worn.push({ id: `p${i}`, avatar: `${l.hat}.${l.color}.${l.item}` });
  }
  expect(new Set(worn.map((w) => w.avatar.split(".")[0])).size).toBe(autoHats.length);
  const colors = Object.keys(glassColors);
  const count = (c: string) => worn.filter((w) => w.avatar.split(".")[1] === c).length;
  expect(Math.max(...colors.map(count)) - Math.min(...colors.map(count))).toBeLessThanOrEqual(1);
});

test("a press changes one part of the look and keeps the others", async () => {
  const seen: Look[] = [];
  function Trying() {
    const [look, setLook] = useState<Look>({ hat: "chef", color: "sky", item: "mug" });
    seen.push(look);
    return <LookPicker look={look} onLook={setLook} />;
  }
  render(<Trying />);
  expect(screen.getByRole("radio", { name: "No hat" }).getAttribute("aria-checked")).toBe("false");
  await userEvent.click(screen.getByTestId("look-classic"));
  await userEvent.click(screen.getByTestId("tint-mint"));
  await userEvent.click(screen.getByTestId("rack-item"));
  await userEvent.click(screen.getByTestId("look-none"));
  expect(seen.at(-1)).toEqual({ hat: "classic", color: "mint", item: "" });
  expect(screen.getByRole("radio", { name: "No hat" }).getAttribute("aria-checked")).toBe("true");
});
