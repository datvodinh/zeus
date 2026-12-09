import { projectAvatarKeys, projectAvatarLooks } from "@app/ui";
import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { avatarOf, MochiAvatar, MochiBust } from "./Avatar.tsx";
import { Mochi } from "./Mochi.tsx";

const looks = Object.keys(projectAvatarLooks);

test("a project that chose its Mochi wears it", () => {
  for (const key of projectAvatarKeys) {
    const a = avatarOf("any", key);
    expect(`${a.look}-${a.tone}`).toBe(key);
  }
  expect(avatarOf("p1", "hard-hat-2")).toEqual({ look: "hard-hat", tone: "2" });
});

test.each(["", "classic", "classic-9", "nope-1", "-1", "classic-"])(
  "an avatar of %j is not a key, so the id decides",
  (avatar) => {
    expect(avatarOf("p1", avatar)).toEqual(avatarOf("p1"));
  },
);

test("the id always hashes to the same real look and tone, and different ids spread out", () => {
  const seen = new Set<string>();
  for (let i = 0; i < 200; i++) {
    const a = avatarOf(`project-${i}`);
    expect(a).toEqual(avatarOf(`project-${i}`));
    expect(looks).toContain(a.look);
    expect(["1", "2", "3"]).toContain(a.tone);
    seen.add(`${a.look}-${a.tone}`);
  }
  expect(seen.size).toBeGreaterThan(looks.length);
});

test("ids with any characters hash without failing", () => {
  for (const id of ["", "é", "日本", "😀", "a".repeat(10000)]) expect(looks).toContain(avatarOf(id).look);
});

test("the bust is decoration at the size asked, on its tone, and an unknown look falls back to classic", () => {
  const { container, rerender } = render(<MochiBust look="chef" tone="3" size={47} />);
  const bust = container.querySelector<HTMLElement>(".avatar");
  expect(bust?.className).toBe("avatar tone-3");
  expect(bust?.getAttribute("aria-hidden")).toBe("true");
  expect(bust?.style.width).toBe("47px");
  expect(bust?.style.height).toBe("47px");
  const chef = container.querySelector("img")?.getAttribute("src");
  expect(container.querySelector("img")?.getAttribute("alt")).toBe("");
  rerender(<MochiBust look="classic" tone="1" size={47} />);
  const classic = container.querySelector("img")?.getAttribute("src");
  expect(classic).not.toBe(chef);
  rerender(<MochiBust look="nope" tone="1" size={47} />);
  expect(container.querySelector("img")?.getAttribute("src")).toBe(classic);
});

test("MochiAvatar draws the project's own Mochi", () => {
  const { container } = render(<MochiAvatar id="p1" avatar="scarf-2" size={30} />);
  expect(container.querySelector(".avatar")?.className).toBe("avatar tone-2");
});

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
