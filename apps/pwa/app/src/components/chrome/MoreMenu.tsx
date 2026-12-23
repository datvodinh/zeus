import { type MenuItem, openMenu, toggles } from "../menu/menu.ts";
import { NavButton } from "./NavButton.tsx";

export type MoreItem = Omit<MenuItem, "onSelect"> & { onClick: (from?: HTMLElement) => void };

export function MoreMenu({ items, testId }: { items: MoreItem[]; testId?: string }) {
  return (
    <NavButton
      icon="more"
      label="More"
      testId={testId}
      onClick={(e) => {
        const from = e.currentTarget;
        if (!toggles(from)) return;
        openMenu({
          from,
          items: items.map(({ onClick, ...it }) => ({ ...it, onSelect: () => onClick(from) })),
          testId: "more-menu",
        });
      }}
    />
  );
}
