import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { GlassCapsule } from "./GlassCapsule.tsx";

test("draws one named button an item, in order, and each calls only its own handler", async () => {
  const share = vi.fn();
  const more = vi.fn();
  render(
    <GlassCapsule
      items={[
        { icon: "share", label: "Share", onClick: share },
        { icon: "more", label: "More", onClick: more },
      ]}
    />,
  );
  expect(screen.getAllByRole("button").map((b) => b.getAttribute("aria-label"))).toEqual(["Share", "More"]);
  await userEvent.click(screen.getByRole("button", { name: "More" }));
  expect(more).toHaveBeenCalledTimes(1);
  expect(share).not.toHaveBeenCalled();
});

test("no items draws an empty capsule", () => {
  render(<GlassCapsule items={[]} />);
  expect(screen.queryByRole("button")).toBeNull();
});
