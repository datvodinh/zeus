import type { KeyboardEvent, ReactNode } from "react";

/** What the viewer adds to a body's parts: comment mode's pick and each part's pin. A card's preview adds neither. */
export interface Parts {
  /** In comment mode, the part a person picked, by its anchor and what it is called. */
  pick?: ((anchor: string, label: string) => void) | undefined;
  /** The pins of the parts that have comments, by anchor. */
  pins?: ReadonlyMap<string, ReactNode> | undefined;
}

/** A part that takes a click and the keyboard in comment mode, and nothing otherwise. */
export function pickKeys(pick: Parts["pick"], anchor: string, label: string) {
  if (!pick) return {};
  return {
    role: "button",
    tabIndex: 0,
    "aria-label": `Comment on ${label}`,
    onClick: () => pick(anchor, label),
    onKeyDown: (e: KeyboardEvent) => {
      if (e.key !== "Enter" && e.key !== " ") return;
      e.preventDefault();
      pick(anchor, label);
    },
  };
}
