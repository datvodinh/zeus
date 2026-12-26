import type { MouseEvent } from "react";
import { useDesk } from "../../lib/useDesk.ts";
import { IconButton } from "./IconButton.tsx";

const icons = {
  close: { icon: "x", label: "Close", size: 18, desk: 15, weight: 2.2 },
  tuck: { icon: "chevD", label: "Write a Message", size: 13, desk: 13, weight: 2.6 },
} as const;

/** The button in the corner of a card, for putting the card away. The card's words keep clear of it. */
export function Corner({
  does,
  onClick,
  testId,
}: {
  does: keyof typeof icons;
  onClick: (e: MouseEvent<HTMLButtonElement>) => void;
  testId?: string;
}) {
  const { icon, label, size, desk, weight } = icons[does];
  return (
    <IconButton
      icon={icon}
      label={label}
      size={useDesk() ? desk : size}
      weight={weight}
      className="corner"
      onClick={onClick}
      testId={testId}
    />
  );
}
