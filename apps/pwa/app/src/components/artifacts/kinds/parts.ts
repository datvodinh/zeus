import type { ReactNode } from "react";
import { useHold } from "../../menu/useHold.ts";

export interface At {
  anchor: string;
  label: string;
  from: HTMLElement | SVGElement;
}

export interface Parts {
  comment?: (at: At) => void;
  pin?: (anchor: string, label: string) => ReactNode;
}

export function usePart({ comment }: Parts, anchor: string, label: string) {
  const hold = useHold((from) =>
    comment && anchor
      ? {
          items: [
            { label: "Comment", onSelect: () => comment({ anchor, label, from }), testId: "hold-comment" },
          ],
        }
      : null,
  );
  return { ...hold, "data-anchor": anchor };
}
