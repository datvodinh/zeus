import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { avatarOf } from "./Avatar.tsx";
import { Mochi } from "./Mochi.tsx";

test.each(["", "classic", "classic-9", "nope-1", "-1", "classic-"])(
  "an avatar of %j is not a key, so the id decides",
  (avatar) => {
    expect(avatarOf("p1", avatar)).toEqual(avatarOf("p1"));
  },
);

test("Mochi is decoration at the size asked, a different picture for each state", () => {
  const { getByTestId, rerender } = render(<Mochi state="hello" size={120} />);
  const hello = getByTestId("mochi");
  expect(hello.style.width).toBe("120px");
  expect(hello.getAttribute("aria-hidden") ?? hello.getAttribute("alt")).not.toBeNull();
  const src = hello.getAttribute("poster") ?? hello.getAttribute("src");
  rerender(<Mochi state="idle" size={120} />);
  const idle = getByTestId("mochi");
  expect(idle.getAttribute("poster") ?? idle.getAttribute("src")).not.toBe(src);
});
